"""Two explicit mechanical tails; business review and resource removal stay outside."""
import os
import json
from pathlib import Path

import events
from rpc import Rejected, snapshot


def archived(rpc, thread, cwd):
    connection = rpc.for_thread(thread)
    cursor = None
    while True:
        page = connection.call('thread/list', {'cwd': cwd, 'archived': True, 'limit': 100,
            'cursor': cursor, 'sourceKinds': ['appServer', 'cli', 'vscode', 'exec']})
        for item in page['data']:
            if item['id'] == thread:
                return {k: item[k] for k in ('id', 'cwd', 'path') if k in item}
        cursor = page.get('nextCursor')
        if not cursor:
            return None


def no_user_input(store, rpc, thread):
    ours = {r[0] for r in store.db.execute('SELECT id FROM notifications WHERE thread_id=?', (thread,))}
    if any(q['clientUserMessageId'] not in ours for q in events.queued(rpc, thread)):
        raise ValueError('Original thread has queued input; leave it for its owner')


def require_evidence(evidence):
    if not evidence or not evidence.strip():
        raise ValueError('Actual evidence is required before any successful closeout action')
    if not evidence.startswith(('https://', 'http://')):
        path = Path(evidence)
        if not path.is_file() or not path.read_text().strip():
            raise ValueError('Acceptance/handover evidence file is missing or empty: ' + evidence)


def require_delivery(store, record, rpc):
    info = snapshot(rpc, record['thread_id'])
    turn = info['turn'] or {}
    if (info['cwd'] != record['cwd'] or turn.get('status') not in ('completed', 'inProgress')
            or turn.get('error') is not None or info['runtime']['type'] not in ('idle', 'notLoaded', 'active')):
        raise ValueError('Delivery runtime changed or failed; inspect the original evidence')
    if store.db.execute("SELECT 1 FROM roles WHERE parent=? AND state!='accepted'", (record['id'],)).fetchone():
        raise ValueError('Accept the original child results before closing the whole goal')
    if not archived(rpc, record['thread_id'], info['cwd']):
        no_user_input(store, rpc, record['thread_id'])
    return info


def require_transfer(store, role, rpc):
    record = store.role(role)
    info = snapshot(rpc, record['thread_id'])
    if info['cwd'] != record['cwd']:
        raise ValueError('Predecessor worktree binding changed; inspect before handoff')
    turn = info['turn'] or {}
    if info['runtime']['type'] == 'active' or turn.get('status') == 'inProgress':
        handoff = json.loads(record['handoff']) if record['handoff'] else {}
        release = handoff.get('release', {})
        if (handoff.get('previous_thread_id') != info['thread_id']
                or release.get('turn_id') != turn.get('id') or not release.get('evidence')):
            raise ValueError('Predecessor execution duties not released for this turn; inspect writes and handover')
    if not archived(rpc, info['thread_id'], info['cwd']):
        no_user_input(store, rpc, info['thread_id'])
    return info


def request_archive(store, role, info):
    with store.db:
        store.db.execute('INSERT OR IGNORE INTO archive_tasks(thread_id,role,cwd) VALUES(?,?,?)',
                         (info['thread_id'], role, info['cwd']))


def archive(store, rpc, thread):
    """Only execute a previously requested tail; uncertain submissions are read back."""
    task = store.one('SELECT * FROM archive_tasks WHERE thread_id=?', (thread,))
    found = archived(rpc, thread, task['cwd'])
    if found:
        with store.db:
            store.db.execute("UPDATE archive_tasks SET state='complete',error=NULL WHERE thread_id=?", (thread,))
        return {'state': 'complete', **found}
    if task['state'] in ('unknown', 'complete'):
        return {'state': 'unknown', 'thread_id': thread, 'reason': 'Original archive result is not confirmed; no resubmission'}
    owner = task['role']
    while owner:
        record = store.role(owner)
        if record['paused']:
            return {'state': 'pending', 'thread_id': thread, 'reason': owner + ': explicitly paused'}
        owner = record['parent']
    binding = store.db.execute('SELECT id,state FROM roles WHERE thread_id=?', (thread,)).fetchone()
    if binding and (binding['id'] != task['role'] or binding['state'] != 'accepted'):
        return {'state': 'pending', 'thread_id': thread, 'reason': 'Original thread has an unfinished bound role'}
    info = snapshot(rpc, thread)
    turn = info['turn'] or {}
    if info['cwd'] != task['cwd']:
        raise ValueError('Archive cwd changed; inspect the original task')
    if (info['runtime']['type'] not in ('idle', 'notLoaded')
            or turn.get('status') not in ('completed', 'failed', 'interrupted')):
        return {'state': 'pending', 'thread_id': thread, 'reason': 'Original turn still running; archive only'}
    if events.queued(rpc, thread):
        return {'state': 'pending', 'thread_id': thread, 'reason': 'Original queued input remains; archive only'}
    latest = snapshot(rpc, thread)
    if latest != info:
        return {'state': 'pending', 'thread_id': thread, 'reason': 'Original runtime changed during archive check'}
    with store.db:
        store.db.execute("UPDATE archive_tasks SET state='unknown',error=NULL WHERE thread_id=?", (thread,))
    try:
        rpc.call('thread/archive', {'threadId': thread})
    except (OSError, RuntimeError) as error:
        with store.db:
            store.db.execute('UPDATE archive_tasks SET state=?,error=? WHERE thread_id=?',
                             ('pending' if isinstance(error, Rejected) else 'unknown', str(error), thread))
        raise
    found = archived(rpc, thread, task['cwd'])
    if not found:
        return {'state': 'unknown', 'thread_id': thread, 'reason': 'Archive readback not confirmed'}
    with store.db:
        store.db.execute("UPDATE archive_tasks SET state='complete',error=NULL WHERE thread_id=?", (thread,))
    return {'state': 'complete', **found}


def archive_result(store, rpc, thread):
    try:
        return archive(store, rpc, thread)
    except (ValueError, OSError, RuntimeError) as error:
        task = store.one('SELECT * FROM archive_tasks WHERE thread_id=?', (thread,))
        return {'state': task['state'], 'thread_id': thread, 'error': str(error)}


def close(store, manager, role, delivery, evidence, rpc):
    with store.lock():
        record = store.child(manager, role)
        require_evidence(evidence)
        info = snapshot(rpc, record['thread_id'])
        # Reuse explicit acceptance, including its original-evidence retry rules.
        store.accept(manager, role, delivery, evidence, rpc)
        request_archive(store, role, info)
        result = archive_result(store, rpc, record['thread_id'])
        return {'role': store.role(role), 'archive': result}


def finish_handoff(store, request, rpc, result_path=None):
    role = request['role']
    old, new = request.get('previous_thread_id'), request.get('thread_id')
    if not request.get('successor') or not old or not new or old == new:
        raise ValueError('Use the original successor creation result with distinct old/new thread IDs')
    current = os.environ.get('CODEX_THREAD_ID')
    if current and current != new:
        raise ValueError('Only the original successor or an authorized human terminal may finish handoff')
    with store.lock():
        record = store.role(role)
        if record['state'] == 'accepted' or record['thread_id'] not in (old, new):
            raise ValueError('Original role is closed or binding changed; do not replay this handoff')
        if result_path:
            store.remember_handoff(role, old, new, result_path)
            record = store.role(role)
        if record['handoff']:
            handoff = json.loads(record['handoff'])
            if (handoff['previous_thread_id'], handoff['thread_id']) != (old, new):
                raise ValueError('Finish the original pending handoff; do not replace its thread pair')
            if reason := events.local_gate(store, role):
                raise ValueError('Automatic pending handoff is held: ' + reason)
            handoff['archive_requested'] = True
            with store.db:
                store.db.execute('UPDATE roles SET handoff=? WHERE id=?', (json.dumps(handoff), role))
        if store.db.execute('SELECT 1 FROM roles WHERE thread_id=? AND id!=?', (old, role)).fetchone():
            raise ValueError('Predecessor now belongs to another role; inspect the original handoff')
        info = snapshot(rpc, old)
        if record['thread_id'] == old:
            store.takeover(role, new, rpc)
        # Never reconstruct "previous" from the current binding after partial success.
        request_archive(store, role, info)
        events.clear_handoff(store, role, rpc, old, new)
        result = archive_result(store, rpc, old)
        return {'role': store.role(role), 'previous': info, 'archive': result}

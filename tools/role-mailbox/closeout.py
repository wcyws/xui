"""Two explicit mechanical tails; business review and resource removal stay outside."""
import os
import json

import events
from rpc import require_inactive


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


def archive(store, rpc, thread, manager=None, role=None):
    info = require_inactive(rpc, thread, 'archive')
    found = archived(rpc, thread, info['cwd'])
    if found:
        return found  # A lost archive/readback reply does not authorize another submission.
    if role:
        events.pause(store, role, manager, 'thread/archive', rpc)
    require_inactive(rpc, thread, 'archive')
    if events.queued(rpc, thread):
        raise ValueError('Original thread still has queued input; no archive sent')
    rpc.call('thread/archive', {'threadId': thread})
    found = archived(rpc, thread, info['cwd'])
    if not found:
        raise RuntimeError('Archive readback not confirmed; retry the original operation to inspect its result')
    return found


def close(store, manager, role, delivery, evidence, rpc):
    with store.lock():
        record = store.child(manager, role)
        info = require_inactive(rpc, record['thread_id'], 'closeout')
        if info['cwd'] != record['cwd']:
            raise ValueError('Original worktree binding changed; inspect before closeout')
        turn = info['turn'] or {}
        if (turn.get('status') != 'completed' or turn.get('error') is not None
                or info['runtime']['type'] not in ('idle', 'notLoaded')):
            raise ValueError('Normal closeout requires natural completed/error=null')
        if store.db.execute("SELECT 1 FROM roles WHERE parent=? AND state!='accepted'", (role,)).fetchone():
            raise ValueError('Close the original child tasks before normal closeout')
        if not archived(rpc, record['thread_id'], info['cwd']):
            no_user_input(store, rpc, record['thread_id'])
        # Reuse explicit acceptance, including its original-evidence retry rules.
        store.accept(manager, role, delivery, evidence, rpc)
        result = archive(store, rpc, record['thread_id'], manager, role)
        return {'role': store.role(role), 'archive': result}


def finish_handoff(store, request, rpc):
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
        if record['handoff']:
            handoff = json.loads(record['handoff'])
            if (handoff['previous_thread_id'], handoff['thread_id']) != (old, new):
                raise ValueError('Finish the original pending handoff; do not replace its thread pair')
            if reason := events.local_gate(store, role):
                raise ValueError('Automatic pending handoff is held: ' + reason)
        if store.db.execute('SELECT 1 FROM roles WHERE thread_id=? AND id!=?', (old, role)).fetchone():
            raise ValueError('Predecessor now belongs to another role; inspect the original handoff')
        info = require_inactive(rpc, old, 'handoff')
        if record['thread_id'] == old and info['cwd'] != record['cwd']:
            raise ValueError('Predecessor worktree binding changed; inspect before handoff')
        if not archived(rpc, old, info['cwd']):
            no_user_input(store, rpc, old)
        if record['thread_id'] == old:
            store.takeover(role, new, rpc)
        # Never reconstruct "previous" from the current binding after partial success.
        result = archive(store, rpc, old)
        events.clear_handoff(store, role, rpc, old, new)
        return {'role': store.role(role), 'previous': info, 'archive': result}

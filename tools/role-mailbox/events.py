"""Thin durable reminder bridge to Codex's native queue, not a work scheduler."""
import json
import shlex
import uuid
from datetime import datetime, timezone

from rpc import RPC, RoutedRPC, Rejected, snapshot, require_unarchived

IMPORTANT = ('blocked', 'decision', 'delivered', 'checkpoint', 'runtime_error', 'runtime_settled')
HANDOFF_PREFIX = 'rm-handoff-'
MISSING_CONTINUATION = ('Supervisor ended while working without a recorded wait or handoff; '
                        'resolve continuation under the original authorization before final')

# Entry-point reminder; the decision criteria live only in DELIVERY.
CONTINUATION_REVIEW = (
    '先核本任工作区间。到界、准备扩段或上下文承压时，'
    '按 docs/core/DELIVERY.md#role-的防漂移与交接 留下具体续任依据及下一接续点；'
    '无充分依据则优先交接，不等实际出错，不以时长或压缩次数自动换任。'
    '持续授权的Supervisor到界按同页“本任工作区间”落实接续，再结束本turn。'
    '把用户最终要操作的流程与本任区间分别核对。局部受限时推进仍可做的直接工作；'
    '拟停整个项目时，核具体用户原话或外部事实，以及剩余交付为何都依赖它。'
)


def local_gate(store, role):
    while role:
        record = store.role(role)
        if record['paused'] or record['state'] == 'accepted':
            return role + ': paused or accepted'
        role = record['parent']
    return None


def native_gate(store, role, rpc):
    """Check the current binding and every ancestor before queue and resume."""
    reason = local_gate(store, role)
    if reason:
        return reason
    while role:
        record = store.role(role)
        info = snapshot(rpc, record['thread_id'])
        require_unarchived(rpc, record['thread_id'], record['cwd'])
        if info['cwd'] != record['cwd']:
            return role + ': cwd changed'
        turn = info['turn'] or {}
        if turn.get('status') == 'interrupted':
            with store.db:
                store.db.execute('UPDATE roles SET paused=1,pause_reason=? WHERE id=?',
                                 ('native interrupted turn ' + turn['id'], role))
            cancel_tree(store, role, rpc)
            return role + ': native turn interrupted; explicit unpause required'
        if info['runtime']['type'] == 'systemError' or turn.get('status') == 'failed':
            return role + ': native run failed; manager must resolve original task'
        role = record['parent']
    return None


def queued(rpc, thread):
    result, cursor = [], None
    while True:
        page = rpc.call('thread/queue/list', {'threadId': thread, 'cursor': cursor})
        result.extend(page['data'])
        cursor = page.get('nextCursor')
        if not cursor:
            return result


def marker(notification):
    return '[role-mailbox notification ' + notification['id'] + ']'


def find_input(rpc, notice):
    """Only reconcile this original request, stopping at its recorded baseline."""
    cursor = None
    while True:
        page = rpc.call('thread/turns/list', {'threadId': notice['thread_id'], 'limit': 20,
                       'sortDirection': 'desc', 'itemsView': 'notLoaded', 'cursor': cursor})
        for turn in page['data']:
            if turn['id'] == notice['baseline_turn']:
                return False
            item_cursor = None
            while True:
                items = rpc.call('thread/items/list', {'threadId': notice['thread_id'],
                    'turnId': turn['id'], 'limit': 50, 'cursor': item_cursor})
                for entry in items['data']:
                    item = entry['item']
                    if item['type'] == 'userMessage' and any(
                            c.get('text', '').startswith(marker(notice) + '\n') for c in item['content']):
                        return True
                item_cursor = items.get('nextCursor')
                if not item_cursor:
                    break
        cursor = page.get('nextCursor')
        if not cursor:
            return False  # Absence never authorizes another add.


def reconcile(store, notice, rpc):
    matches = [q for q in queued(rpc, notice['thread_id']) if q['clientUserMessageId'] == notice['id']]
    if matches:
        state, queue_id = 'queued', matches[0]['id']
    else:
        state, queue_id = ('consumed' if find_input(rpc, notice) else 'unknown'), notice['queue_id']
    with store.db:
        store.db.execute('UPDATE notifications SET state=?,queue_id=? WHERE id=?',
                         (state, queue_id, notice['id']))
    return store.one('SELECT * FROM notifications WHERE id=?', (notice['id'],))


def pending(store, role, unassigned=False):
    sql = "SELECT * FROM messages WHERE recipient=? AND handled_at IS NULL AND kind IN (?,?,?,?,?,?)"
    if unassigned:
        sql += ' AND notification_id IS NULL'
    messages = [dict(r) for r in store.db.execute(sql + ' ORDER BY id', (role, *IMPORTANT))]
    if unassigned:
        # The deciding Supervisor already owns this action. Queueing it back to
        # itself can start a new predecessor turn and invalidate its release.
        # Keep it visible to attention, including after the successor binds.
        messages = [m for m in messages if not (
            m['sender'] == role and m['kind'] == 'decision' and m['phase'] == 'handoff_requested')]
    return messages


def push(store, role, rpc):
    """Persist the batch before sending. Unknown outcomes are never replayed."""
    with store.lock():
        work = pending(store, role, unassigned=True)
        if not work:
            return {'state': 'quiet'}
        if reason := local_gate(store, role):
            return {'state': 'held', 'reason': reason}
        record = store.role(role)
        notice = None
        added = False
        try:
            if reason := native_gate(store, role, rpc):
                return {'state': 'held', 'reason': reason}
            # Only pending/uncertain native reminders coalesce. Consumed reminders do
            # not swallow a new event that arrived after the manager read its inbox.
            for row in store.db.execute(
                    "SELECT * FROM notifications WHERE recipient=? AND thread_id=? "
                    "AND id NOT LIKE 'rm-handoff-%' AND state IN ('queued','unknown','cancelling') "
                    "ORDER BY created_at", (role, record['thread_id'])).fetchall():
                if row['state'] == 'cancelling':
                    return {'state': 'held', 'reason': 'Original notification cleanup unresolved; inspect before any new submission'}
                candidate = reconcile(store, dict(row), rpc)
                if candidate['state'] in ('queued', 'unknown'):
                    notice = candidate
                    break
            if notice:
                with store.db:
                    store.db.executemany('UPDATE messages SET notification_id=? WHERE id=?',
                                         [(notice['id'], m['id']) for m in work])
                return notice
            info = snapshot(rpc, record['thread_id'])
            # Complete fallible eligibility reads before recording a queue attempt.
            if reason := native_gate(store, role, rpc):
                return {'state': 'held', 'reason': reason}
            key = 'rm-' + uuid.uuid4().hex
            with store.db:
                store.db.execute(
                    'INSERT INTO notifications(id,recipient,thread_id,state,baseline_turn,created_at) VALUES(?,?,?,?,?,?)',
                    (key, role, record['thread_id'], 'unknown', (info['turn'] or {}).get('id'),
                     datetime.now(timezone.utc).isoformat()))
                store.db.executemany('UPDATE messages SET notification_id=? WHERE id=?', [(key, m['id']) for m in work])
            notice = store.one('SELECT * FROM notifications WHERE id=?', (key,))
            command = store.command()
            text = (marker(notice) + '\n原Role有待处理事项。先执行 ' + command + ' attention --role ' + shlex.quote(role)
                    + '；若返回 held，结束本 turn；否则一次读取当前事项，沿原目标处理并逐条 handle。'
                    'checkpoint 是纠偏证据，不是新增审批。交付仍须独立验收后 accept。'
                    '按 docs/core/DELIVERY.md 的“空闲、等待与唤醒”按消息类型处理；'
                    '最终收尾可用 settle 静默短等一次，普通工作等待自然结束 turn。'
                    'attention 同时返回本任工作区间复核提示，依原依据有效性决定续任或交接。')
            result = rpc.call('thread/queue/add', {'threadId': record['thread_id'], 'clientUserMessageId': key,
                              'input': [{'type': 'text', 'text': text}]})
            added = True
            with store.db:
                store.db.execute("UPDATE notifications SET state='queued',queue_id=? WHERE id=?",
                                 (result['queuedSubmission']['id'], key))
            if info['runtime']['type'] == 'notLoaded':
                if reason := native_gate(store, role, rpc):
                    cancel_notifications(store, role, rpc)
                    return {'state': 'held', 'reason': reason}
                rpc.call('thread/resume', {'threadId': record['thread_id'], 'excludeTurns': True})
            return store.one('SELECT * FROM notifications WHERE id=?', (key,))
        except Exception as error:
            if notice:
                # Only an explicit add rejection proves there is no native input.
                # A lost reply or a failure after add must retain its assignment.
                with store.db:
                    if isinstance(error, Rejected) and not added:
                        store.db.execute("UPDATE notifications SET state='rejected' WHERE id=?", (notice['id'],))
                        store.db.execute('UPDATE messages SET notification_id=NULL WHERE notification_id=?', (notice['id'],))
                    store.db.execute('UPDATE notifications SET error=? WHERE id=?', (str(error), notice['id']))
                return store.one('SELECT * FROM notifications WHERE id=?', (notice['id'],))
            return {'state': 'held', 'reason': str(error)}


def cancel_notifications(store, role, rpc=None, old_thread=None, notice_id=None):
    if notice_id is not None:
        rows = [dict(r) for r in store.db.execute(
            "SELECT * FROM notifications WHERE recipient=? AND id=? "
            "AND state IN ('queued','unknown','cancelling','consumed')", (role, notice_id))]
    else:
        rows = [dict(r) for r in store.db.execute(
            "SELECT * FROM notifications WHERE recipient=? AND id NOT LIKE 'rm-handoff-%' "
            "AND (state IN ('queued','unknown','cancelling') "
            "OR (state='consumed' AND (? IS NOT NULL OR EXISTS "
            "(SELECT 1 FROM messages WHERE notification_id=notifications.id AND handled_at IS NULL))))",
            (role, old_thread))
            if old_thread is None or r['thread_id'] == old_thread]
    if not rows:
        return
    if rpc is None:
        with RoutedRPC(store.runtime_for, RPC) as connection:
            return cancel_notifications(store, role, connection, old_thread, notice_id)
    for notice in rows:
        with store.db:
            store.db.execute("UPDATE notifications SET state='cancelling' WHERE id=?", (notice['id'],))
        # Query by our durable request ID, never clear someone else's queued input.
        deleted = False
        for item in queued(rpc, notice['thread_id']):
            if item['clientUserMessageId'] == notice['id']:
                try:
                    result = rpc.call('thread/queue/delete', {'threadId': notice['thread_id'], 'queuedSubmissionId': item['id']})
                    deleted = result['deleted']
                except Rejected:
                    if any(q['id'] == item['id'] for q in queued(rpc, notice['thread_id'])):
                        raise
                    # Already consumed: do not interrupt work. attention gates effects.
        if not deleted and notice['state'] != 'consumed' and not find_input(rpc, notice):
            raise RuntimeError('Original notification outcome unresolved; cannot retire or replay it')
        with store.db:
            store.db.execute('UPDATE notifications SET state=?,error=? WHERE id=?',
                             ('cancelled' if deleted else 'retired',
                              None if deleted else 'No pending native item removed; an already consumed turn cannot be revoked', notice['id']))
            store.db.execute('UPDATE messages SET notification_id=NULL WHERE notification_id=? AND handled_at IS NULL', (notice['id'],))


def descendants(store, role):
    return [r[0] for r in store.db.execute('WITH RECURSIVE chain(id) AS (SELECT ? UNION ALL '
               'SELECT roles.id FROM roles JOIN chain ON roles.parent=chain.id) SELECT id FROM chain', (role,))]


def cancel_tree(store, role, rpc=None):
    for member in descendants(store, role):
        cancel_notifications(store, member, rpc)
        pending_handoff = store.role(member)['handoff']
        if pending_handoff and (notice_id := json.loads(pending_handoff)['notice_id']):
            cancel_notifications(store, member, rpc, notice_id=notice_id)


def pause(store, role, manager, reason, rpc):
    with store.lock():
        if role == manager:
            store.actor(role)
        else:
            store.child(manager, role)
        with store.db:
            store.db.execute('UPDATE roles SET paused=1,pause_reason=? WHERE id=?', (reason, role))
        cancel_tree(store, role, rpc)
        return store.role(role)


def unpause(store, role, manager):
    with store.lock():
        if role == manager:
            store.actor(role)
        else:
            store.child(manager, role)
        record = store.role(role)
        if record['state'] == 'accepted':
            raise ValueError('Accepted task cannot be unpaused')
        with store.db:
            store.db.execute('UPDATE roles SET paused=0,pause_reason=NULL WHERE id=?', (role,))
            if record['paused']:
                for member in descendants(store, role):
                    if pending := store.role(member)['handoff']:
                        handoff = json.loads(pending)
                        handoff['observed_turn'] = None
                        store.db.execute('UPDATE roles SET handoff=? WHERE id=?', (json.dumps(handoff), member))
        # No activation here. Explicit send handles stopped turns; check/push can
        # release reports when the native task is eligible again.
        return store.role(role)


def attention(store, role):
    with store.lock():
        store.actor(role)
        if reason := local_gate(store, role):
            return {'state': 'held', 'reason': reason, 'messages': []}
        result = {'state': 'ready', 'messages': pending(store, role),
                  'continuation_review': CONTINUATION_REVIEW}
        if handoff := store.role(role)['handoff']:
            result['handoff'] = json.loads(handoff)
        return result


def record_settled(store, role, info):
    """A report may wake its manager before the reporting turn has finished."""
    kind = 'delivered' if role['state'] == 'delivered' else 'decision'
    report = store.db.execute('SELECT id,handled_at FROM messages WHERE sender=? AND kind=? ORDER BY id DESC LIMIT 1',
                              (role['id'], kind)).fetchone()
    if not report or (kind == 'decision' and report['handled_at'] is not None):
        return
    previous = store.db.execute("SELECT evidence FROM messages WHERE sender=? AND kind='runtime_settled' "
                                "ORDER BY id DESC LIMIT 1", (role['id'],)).fetchone()
    if previous:
        observed = json.loads(previous['evidence'])[0]
        if (observed['thread_id'], observed['turn']['id']) == (info['thread_id'], info['turn']['id']):
            return
    with store.db:
        store.message(role['id'], role['parent'], 'runtime_settled',
                      'Reporting turn naturally completed; revisit message ' + str(report['id'])
                      + ' and fresh-check remaining lifecycle work; this is not acceptance or proof of child-chain completion',
                      [{**info, 'report_id': report['id']}])


def clear_handoff(store, role, rpc, old, new):
    pending_handoff = store.role(role)['handoff']
    if not pending_handoff:
        return
    handoff = json.loads(pending_handoff)
    if (handoff['previous_thread_id'], handoff['thread_id']) != (old, new):
        raise ValueError('Finish the original pending handoff; do not replace its thread pair')
    if handoff['notice_id']:
        cancel_notifications(store, role, rpc, notice_id=handoff['notice_id'])
    with store.db:
        store.db.execute('UPDATE roles SET handoff=NULL WHERE id=?', (role,))


def handoff_ready(store, role, handoff, rpc):
    if reason := local_gate(store, role):
        return {'state': 'held', 'reason': reason}
    record = store.role(role)
    old, new = handoff['previous_thread_id'], handoff['thread_id']
    if record['thread_id'] not in (old, new):
        raise ValueError('Pending handoff no longer matches its original binding')
    previous = snapshot(rpc, old)
    turn = previous['turn'] or {}
    if record['thread_id'] == old:
        from closeout import require_transfer
        try:
            require_transfer(store, role, rpc)
        except ValueError as error:
            return {'state': 'pending', 'reason': str(error)}
    if (turn.get('status') not in ('completed', 'inProgress') or turn.get('error') is not None
            or previous['runtime']['type'] not in ('idle', 'notLoaded', 'active')):
        return {'state': 'pending', 'reason': 'Inspect the original predecessor runtime/error'}
    successor = snapshot(rpc, new)
    require_unarchived(rpc, new, successor['cwd'])
    turn = successor['turn'] or {}
    if turn.get('status') == 'interrupted':
        with store.db:
            store.db.execute('UPDATE roles SET paused=1,pause_reason=? WHERE id=?',
                             ('native interrupted successor turn ' + turn['id'], role))
        cancel_tree(store, role, rpc)
        return {'state': 'held', 'reason': 'Successor was interrupted; explicit unpause required'}
    if (turn.get('status') not in ('completed', 'inProgress') or turn.get('error') is not None
            or successor['runtime']['type'] not in ('idle', 'notLoaded', 'active')
            or (successor['runtime']['type'] == 'active' and turn.get('status') != 'inProgress')):
        return {'state': 'held', 'reason': 'Original successor is not ready; inspect its native runtime and turn'}
    return {'state': 'ready', 'previous': previous, 'successor': successor}


def check_handoff(store, role, rpc):
    """Continue one recorded pair after duties are released or the old turn ends."""
    record = store.role(role)
    if not record['handoff']:
        return {'state': 'quiet'}
    handoff = json.loads(record['handoff'])
    old, new = handoff['previous_thread_id'], handoff['thread_id']
    if reason := local_gate(store, role):
        if handoff['notice_id']:
            cancel_notifications(store, role, rpc, notice_id=handoff['notice_id'])
        return {'state': 'held', 'reason': reason}
    if not new:
        return {'state': 'requested', 'message_id': handoff['request_message_id']}
    if record['thread_id'] == new:
        from closeout import request_archive
        previous = snapshot(rpc, old)
        if handoff.get('archive_requested'):
            request_archive(store, role, previous)
        clear_handoff(store, role, rpc, old, new)
        return {'state': 'complete'}
    readiness = handoff_ready(store, role, handoff, rpc)
    if readiness['state'] != 'ready':
        return readiness
    notice = None
    if handoff['notice_id']:
        notice = store.one('SELECT * FROM notifications WHERE id=? AND recipient=? AND thread_id=?',
                           (handoff['notice_id'], role, new))
        if notice['state'] == 'cancelling':
            cancel_notifications(store, role, rpc, notice_id=notice['id'])
            notice = store.one('SELECT * FROM notifications WHERE id=?', (notice['id'],))
        if notice['state'] in ('queued', 'unknown'):
            notice = reconcile(store, notice, rpc)
        if notice['state'] == 'unknown':
            return {'state': 'held', 'reason': 'Original handoff notification outcome unresolved; do not resubmit'}
        if (notice['state'] in ('consumed', 'retired')
                and handoff['observed_turn'] == readiness['previous']['turn']['id']):
            return {'state': 'quiet'}
    # Complete eligibility reads before recording any new queue attempt. The
    # same checks also protect a delayed resume of an already queued input.
    readiness = handoff_ready(store, role, handoff, rpc)
    if readiness['state'] != 'ready':
        return readiness
    handoff['observed_turn'] = readiness['previous']['turn']['id']
    if notice is None or notice['state'] != 'queued':
        key = HANDOFF_PREFIX + uuid.uuid4().hex
        handoff['notice_id'] = key
        with store.db:
            store.db.execute('INSERT INTO notifications(id,recipient,thread_id,state,baseline_turn,created_at) '
                             'VALUES(?,?,?,?,?,?)', (key, role, new, 'unknown',
                             readiness['successor']['turn']['id'], datetime.now(timezone.utc).isoformat()))
            store.db.execute('UPDATE roles SET handoff=? WHERE id=?', (json.dumps(handoff), role))
        text = (marker({'id': key}) + '\n这是原Role交接接续。只补原包变化，核来源、理解和执行权交回；'
                '条件满足后执行 ' + store.command() + ' finish-handoff --file ' + shlex.quote(handoff['result_path'])
                + '，该命令分别返回绑定和归档。归档 pending 不阻塞沿原授权继续；'
                '仅具体执行权、写入冲突、依赖或显式暂停使对应工作停止，保留原对象/原因/解除条件/下一步。'
                '存在未被 gating 的原目标工作就继续，已完成任务不重派。')
        try:
            result = rpc.call('thread/queue/add', {'threadId': new, 'clientUserMessageId': key,
                                                'input': [{'type': 'text', 'text': text}]})
        except Exception as error:
            with store.db:
                store.db.execute('UPDATE notifications SET state=?,error=? WHERE id=?',
                                 ('rejected' if isinstance(error, Rejected) else 'unknown', str(error), key))
            return store.one('SELECT * FROM notifications WHERE id=?', (key,))
        with store.db:
            store.db.execute("UPDATE notifications SET state='queued',queue_id=? WHERE id=?",
                             (result['queuedSubmission']['id'], key))
    else:
        with store.db:
            store.db.execute('UPDATE roles SET handoff=? WHERE id=?', (json.dumps(handoff), role))
    if readiness['successor']['runtime']['type'] == 'notLoaded':
        latest = handoff_ready(store, role, handoff, rpc)
        if latest['state'] != 'ready':
            return latest
        rpc.call('thread/resume', {'threadId': new, 'excludeTurns': True})
    return store.one('SELECT * FROM notifications WHERE id=?', (handoff['notice_id'],))


def children_settled(store, role, rpc, include_returned=False):
    """Only normal, unqueued child endings invalidate a working manager's wait."""
    children = store.db.execute("SELECT * FROM roles WHERE parent=? AND state!='accepted'", (role,)).fetchall()
    for child in children:
        if not include_returned and (child['paused'] or child['handoff']):
            return False
        threads = [child['thread_id']]
        handoff = json.loads(child['handoff']) if child['handoff'] else {}
        if include_returned and handoff.get('thread_id'):
            threads.append(handoff['thread_id'])
        for thread in threads:
            info = snapshot(rpc, thread)
            turn = info['turn'] or {}
            if (info['runtime']['type'] not in ('idle', 'notLoaded')
                    or turn.get('status') != 'completed' or turn.get('error') is not None
                    or queued(rpc, thread)):
                return False
        if include_returned and not children_settled(store, child['id'], rpc, include_returned=True):
            return False
    return True


def continuation_reminder_only(store, role, rpc, turn_id):
    """A checker wakeup is not a new cause to wake the same Supervisor again."""
    notices = store.db.execute(
        "SELECT DISTINCT n.id FROM notifications n JOIN messages m ON m.notification_id=n.id "
        "WHERE n.thread_id=? AND m.sender=? AND m.recipient=? "
        "AND m.kind='runtime_error' AND m.phase='continuation_missing' "
        "AND NOT EXISTS (SELECT 1 FROM messages other WHERE other.notification_id=n.id "
        "AND (other.sender!=? OR other.kind!='runtime_error' OR other.phase IS NOT 'continuation_missing'))",
        (role['thread_id'], role['id'], role['id'], role['id'])).fetchall()
    if not notices:
        return False
    markers = tuple(marker(dict(notice)) + '\n' for notice in notices)
    found, cursor = False, None
    while True:
        page = rpc.call('thread/items/list', {'threadId': role['thread_id'], 'turnId': turn_id,
                                             'limit': 50, 'cursor': cursor})
        for entry in page['data']:
            item = entry['item']
            if item['type'] == 'userMessage':
                for content in item['content']:
                    if content.get('type') != 'text' or not content.get('text', '').startswith(markers):
                        return False
                    found = True
        cursor = page.get('nextCursor')
        if not cursor:
            return found


def check(store, rpc):
    """One mechanical pass. No idle timers, model reviews, or automatic task repair."""
    problems = []
    with store.lock():
        roles = [dict(r) for r in store.db.execute('SELECT * FROM roles')]
        # Finish interrupted cleanup even for paused/accepted recipients.
        for row in store.db.execute("SELECT DISTINCT recipient FROM notifications WHERE state='cancelling' "
                                    "AND id NOT LIKE 'rm-handoff-%'").fetchall():
            try:
                cancel_notifications(store, row[0], rpc)
            except (Rejected, OSError, RuntimeError) as error:
                record_problem(store, row[0], str(error), problems)
        for role in roles:
            if local_gate(store, role['id']):
                try:
                    cancel_tree(store, role['id'], rpc)
                except (Rejected, OSError, RuntimeError) as error:
                    record_problem(store, role['id'], str(error), problems)
                continue
            try:
                info = snapshot(rpc, role['thread_id'])
                turn = info['turn'] or {}
                try:
                    require_unarchived(rpc, role['thread_id'], role['cwd'])
                except ValueError:
                    with store.db:
                        store.db.execute("UPDATE roles SET paused=1,pause_reason='native archived' WHERE id=?", (role['id'],))
                    cancel_tree(store, role['id'], rpc)
                    continue
                issue = None
                if info['runtime']['type'] == 'systemError' or turn.get('status') == 'failed':
                    issue = 'native run failed'
                elif turn.get('status') == 'interrupted':
                    with store.db:
                        store.db.execute("UPDATE roles SET paused=1,pause_reason='native interrupted' WHERE id=?", (role['id'],))
                    cancel_tree(store, role['id'], rpc)
                    issue = 'native turn interrupted; automatic activation paused'
                elif (turn.get('status') == 'completed' and turn.get('error') is None
                      and info['runtime']['type'] in ('idle', 'notLoaded')
                      and role['state'] == 'working' and not role['handoff']
                      and not queued(rpc, role['thread_id'])
                      and children_settled(store, role['id'], rpc, include_returned=not role['parent'])):
                    if role['parent']:
                        issue = 'turn ended without delivery, blocker or decision; inspect original task'
                    elif not continuation_reminder_only(store, role, rpc, turn['id']):
                        issue = MISSING_CONTINUATION
                if issue:
                    key = json.dumps([turn.get('id'), issue, turn.get('error')], sort_keys=True)
                    if key != role['anomaly_key']:
                        with store.db:
                            store.db.execute('UPDATE roles SET anomaly_key=? WHERE id=?', (key, role['id']))
                            if role['parent']:
                                store.message(role['id'], role['parent'], 'runtime_error', issue,
                                              [info])
                            elif issue == MISSING_CONTINUATION:
                                store.message(role['id'], role['id'], 'runtime_error', issue,
                                              [info], phase='continuation_missing')
                        problems.append({'role': role['id'], 'issue': issue, 'turn': turn})
                elif (turn.get('status') == 'completed' and turn.get('error') is None
                      and info['runtime']['type'] in ('idle', 'notLoaded') and role['parent']
                      and role['state'] in ('delivered', 'needs_decision')):
                    record_settled(store, role, info)
            except (ValueError, OSError, RuntimeError) as error:
                record_problem(store, role['id'], str(error), problems)
        for row in store.db.execute("SELECT * FROM notifications WHERE state IN ('queued','unknown') "
                                    "AND id NOT LIKE 'rm-handoff-%'").fetchall():
            notice = dict(row)
            if local_gate(store, notice['recipient']):
                continue
            try:
                original = reconcile(store, notice, rpc)
                if original['state'] == 'queued':
                    info = snapshot(rpc, original['thread_id'])
                    if info['runtime']['type'] == 'notLoaded' and not native_gate(store, original['recipient'], rpc):
                        rpc.call('thread/resume', {'threadId': original['thread_id'], 'excludeTurns': True})
                elif original['state'] == 'unknown':
                    error = 'Original notification outcome unresolved; inspect before any new submission'
                    if notice['error'] != error:
                        with store.db:
                            store.db.execute('UPDATE notifications SET error=? WHERE id=?', (error, notice['id']))
                        problems.append({'notification': notice['id'], 'issue': error})
            except (ValueError, OSError, RuntimeError) as error:
                record_problem(store, notice['recipient'], str(error), problems)
        for role in roles:
            result = push(store, role['id'], rpc)
            if result.get('state') == 'held' and not local_gate(store, role['id']):
                record_problem(store, role['id'], result['reason'], problems)
            elif result.get('error'):
                record_problem(store, role['id'], result['error'], problems)
        for row in store.db.execute('SELECT id FROM roles WHERE handoff IS NOT NULL').fetchall():
            try:
                result = check_handoff(store, row['id'], rpc)
                if result.get('state') == 'held' and not local_gate(store, row['id']):
                    record_problem(store, row['id'], result['reason'], problems)
                elif result.get('error'):
                    record_problem(store, row['id'], result['error'], problems)
            except (ValueError, OSError, RuntimeError) as error:
                record_problem(store, row['id'], str(error), problems)
        # These tails were explicitly authorized by close/finish-handoff. No
        # model or business acceptance runs here, including for accepted roles.
        from closeout import archive
        for task in store.db.execute("SELECT * FROM archive_tasks WHERE state!='complete'").fetchall():
            try:
                result = archive(store, rpc, task['thread_id'])
                if result['state'] == 'unknown':
                    record_problem(store, task['role'], result['reason'], problems)
            except (ValueError, OSError, RuntimeError) as error:
                record_problem(store, task['role'], str(error), problems)
    return {'problems': problems}


def record_problem(store, role, error, problems):
    if store.role(role)['check_error'] != error:
        with store.db:
            store.db.execute('UPDATE roles SET check_error=? WHERE id=?', (error, role))
        problems.append({'role': role, 'issue': error})

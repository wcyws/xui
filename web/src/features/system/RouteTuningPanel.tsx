import { useEffect, useMemo, useRef, useState } from 'react';
import type { ApiClient } from '../../api/ApiClient';
import type { ApiError, TaskRecord } from '../../api';
import { routeTuningKeys } from '../../api/types';
import type {
  NodeSummary, RouteTuningBuffer, RouteTuningInput, RouteTuningMode,
  RouteTuningFile, RouteTuningObservation, RouteTuningPlan, RouteTuningRestorePlan,
  RouteTuningResult, RouteTuningSettings, RouteTuningTarget, RouteTuningWindow,
} from '../../api/types';
import { ErrorBlock } from '../../components';
import { stateLabel } from '../../components/taskLabels';

const directionLabels = {
  client_to_server: '电脑 → 服务器',
  client_to_relay: '电脑 → 中转机',
  relay_to_server: '中转机 → 落地机',
  end_to_end: '电脑 → 落地机（全程）',
};
const bandwidthLabels = { client: '电脑下行', relay: '中转机端口', server: '服务器端口' };
const bufferLabels = { bdp: '2 × BDP + 2 MiB', memory: '节点内存的 1/32', maximum: '256 MiB 上限', minimum: '4 MiB 下限' };
const persistenceLabels: Record<string, string> = {
  not_attempted: '尚未写入', verified: '文件已回读核验', failed: '文件写入或核验失败', unknown: '文件结果未知',
};
const windowLabels = {
  small: '较小，可能限制单流，实际窗口未知。',
  large: '较大，实际窗口和单流上限未知。',
  unlimited: '管理员估计未受客户端接收窗限制，实际窗口未知。',
  unknown: '接收窗口未知，无法估算窗口上限。',
};

export interface RouteTuningControl {
  client: ApiClient;
  nodes: NodeSummary[];
  revision: number;
  pending: boolean;
  confirmationVersion: number;
  beginReview: () => boolean;
  beginRequest: () => (() => void) | null;
}

function NumberField({ name, label, min, integer = false }: { name: string; label: string; min?: number; integer?: boolean }) {
  return <p><label htmlFor={name}>{label}</label>{' '}
    <input id={name} name={name} type="number" required min={min} step={integer ? 1 : 'any'} max={name.endsWith('-loss') ? 100 : undefined} />
  </p>;
}

function NodeFields({ role, label, nodes, portOnly }: { role: 'relay' | 'server'; label: string; nodes: NodeSummary[]; portOnly: boolean }) {
  return <fieldset>
    <legend>{label}</legend>
    <p><label htmlFor={`route-${role}-node`}>选择{label}</label>{' '}
      <select id={`route-${role}-node`} name={`route-${role}-node`} required defaultValue="">
        <option value="">请选择已保存节点</option>
        {nodes.map(node => <option key={node.id} value={node.id}>{node.alias} ({node.id})</option>)}
      </select>
    </p>
    <NumberField name={`route-${role}-port`} label="端口带宽（Mbps）" min={0} />
    <NumberField name={`route-${role}-memory`} label="内存（MiB）" min={128} integer />
    <p><label htmlFor={`route-${role}-congestion`}>拥塞控制</label>{' '}
      <select id={`route-${role}-congestion`} name={`route-${role}-congestion`} defaultValue="" required>
        <option value="">请选择</option><option value="bbr">BBR</option><option value="cubic">CUBIC</option>
      </select>
    </p>
    {portOnly ? <p>DNAT 中转的带宽用于全程计算。此节点没有 TCP 端点可应用参数。</p> : null}
  </fieldset>;
}

function HopFields({ hop, direction }: { hop: 'first' | 'second'; direction: string }) {
  return <fieldset>
    <legend>{direction}</legend>
    <NumberField name={`route-${hop}-rtt`} label="实测往返时间（ms）" min={0} />
    <NumberField name={`route-${hop}-loss`} label="实测丢包率（%）" min={0} />
  </fieldset>;
}

function readRouteForm(form: FormData, mode: RouteTuningMode, window: RouteTuningWindow['kind']): RouteTuningInput {
  const number = (name: string) => Number(form.get(`route-${name}`));
  const hop = (name: string) => ({ rtt_ms: number(`${name}-rtt`), loss_percent: number(`${name}-loss`) });
  const node = (role: string) => ({
    node_id: String(form.get(`route-${role}-node`)),
    port_mbps: number(`${role}-port`),
    memory_mib: number(`${role}-memory`),
    congestion: form.get(`route-${role}-congestion`) as 'bbr' | 'cubic',
  });
  return {
    mode, client_mbps: number('client-mbps'),
    client_window: window === 'exact' ? { kind: window, bytes: number('window-bytes') } : { kind: window },
    first_hop: hop('first'),
    server: node('server'),
    ...(mode === 'direct' ? {} : { second_hop: hop('second'), relay: node('relay') }),
  };
}

function Settings({ values }: { values: RouteTuningSettings }) {
  return <pre>{routeTuningKeys.map(key => `${key} = ${values[key]}`).join('\n')}</pre>;
}

function Buffer({ label, buffer }: { label: string; buffer: RouteTuningBuffer }) {
  return <p>{label} · BDP 依据测量段 {directionLabels[buffer.link]} · BDP {buffer.bdp_bytes} 字节 · 上限 {buffer.max_bytes} 字节 · 依据 {bufferLabels[buffer.limit]}</p>;
}

function RoutePreview({ plan, pending, submitted, selected, onReview, onReject, onConfirm, onCancel }: {
  plan: RouteTuningPlan;
  pending: boolean;
  submitted: Set<string>;
  selected?: string;
  onReview: (target: RouteTuningTarget) => void;
  onReject: () => void;
  onConfirm: () => void;
  onCancel: () => void;
}) {
  return <section aria-label="TCP 线路预览结果">
    <h3>TCP 线路预览结果</h3>
    <p>带宽取相应端口与电脑下行中的最小值。缓冲使用 MIT tcpfit 的 BDP 和缓冲上限算式。丢包与客户端接收窗只用于解释单流限制，实际吞吐量需测量。</p>
    {plan.mode === 'proxy' ? <p>程序在中转机上分别建立两段 TCP。中转机向电脑发送，用第一跳计算。中转机从落地机接收，用第二跳计算。</p> : null}
    {plan.mode === 'dnat' ? <p>DNAT 中转只转发数据包。落地机按全程最小带宽、往返时间之和及合成丢包率 1−(1−p₁)(1−p₂) 计算。</p> : null}
    <ul>{plan.links.map(link => <li key={link.direction}>
      {directionLabels[link.direction]} · {link.mbps} Mbps（{link.bandwidth_limits.map(source => bandwidthLabels[source]).join('、')}） · RTT {link.rtt_ms} ms · 丢包 {Number(link.loss_percent.toPrecision(8))}% · BDP {link.bdp_bytes} 字节
    </li>)}</ul>
    <p>客户端接收窗口 · {plan.window_max_mbps === null
      ? (plan.client_window.kind === 'exact' ? '上限未知。' : windowLabels[plan.client_window.kind])
      : `所填窗口 ${plan.client_window.kind === 'exact' ? plan.client_window.bytes : ''} 字节，按客户端这一段 RTT 得到理论单流上限 ${Number(plan.window_max_mbps.toPrecision(8))} Mbps。`}</p>
    <p>执行条件 · 节点 Linux 内核需支持 FQ、所选拥塞算法及下列 sysctl，已保存的 SSH 账号需有修改运行值和持久文件的权限。</p>
    <p>影响 · FQ 设置后续默认队列，现用接口队列保持。拥塞控制影响新连接默认值，已有连接可能保留原值。持久输入写入 {plan.persistence_path}，系统后序配置或内核变化可能影响重启时加载。</p>
    {plan.targets.map(target => <section key={target.node_id} data-route-node={target.node_id}>
      <h4>{target.role === 'relay' ? '中转机' : plan.mode === 'direct' ? '服务器' : '落地机'} · {target.alias} ({target.node_id}) · {target.address}</h4>
      {target.send && target.receive && target.settings ? <>
        <Buffer label={target.role === 'relay' || plan.mode !== 'proxy' ? '发送给电脑' : '发送给中转机'} buffer={target.send} />
        <Buffer label={target.role === 'relay' ? '从落地机接收' : plan.mode === 'proxy' ? '从中转机接收' : '从电脑接收'} buffer={target.receive} />
        <Settings values={target.settings} />
        <button type="button" disabled={pending || submitted.has(target.node_id)} onClick={() => onReview(target)}>{submitted.has(target.node_id) ? '已提交，请查看任务' : '核对并应用此节点'}</button>
        {selected === target.node_id ? <div role="dialog" aria-label="确认应用线路参数">
          <p>仅对 {target.alias} ({target.node_id}) · {target.address} 提交。应用会先保存九项原值与专用文件原态，再执行运行设置及持久文件回读。</p>
          <Settings values={target.settings} />
          <button type="button" disabled={pending} onClick={onReject}>取消</button>
          <button type="button" disabled={pending} onClick={onConfirm}>确认应用此节点</button>
        </div> : null}
      </> : <p>此节点只执行 DNAT 转发，无线路参数可应用。</p>}
    </section>)}
    <button type="button" disabled={pending} onClick={onCancel}>取消线路预览</button>
  </section>;
}

function FileState({ file }: { file: RouteTuningFile | null }) {
  if (!file) return <span>未知</span>;
  if (file.state === 'absent') return <span>文件缺失</span>;
  if (file.state !== 'owned' || file.content_base64 === null) {
    const states: Record<string, string> = { symlink: '符号链接', nonregular: '非普通文件', unowned: '非本工具文件', unavailable: '无法读取' };
    return <span>{states[file.state] ?? file.state}</span>;
  }
  const bytes = Uint8Array.from(atob(file.content_base64), char => char.charCodeAt(0));
  const text = new TextDecoder('utf-8', { fatal: false }).decode(bytes);
  return <>
    <span>XUI 专用普通文件 · {bytes.length} 字节</span>
    <pre>{text}</pre>
    <details><summary>文件原字节（Base64）</summary><pre>{file.content_base64}</pre></details>
  </>;
}

function Values({ observation }: { observation: RouteTuningObservation | null }) {
  if (!observation) return <p>尚无回读</p>;
  return <>
    <p>{observation.observed_at} · Linux {observation.kernel_release ?? '未知'} · {observation.complete ? '九项齐全' : '观察不完整'}</p>
    <pre>{routeTuningKeys.map(key => `${key} = ${observation.values[key] ?? '未知'}`).join('\n')}</pre>
  </>;
}

function RouteTask({ task, onRead, reading }: { task: TaskRecord; onRead: () => void; reading: boolean }) {
  const result = task.payload as RouteTuningResult;
  const outcomes: Record<RouteTuningResult['outcome'], string> = {
    queued: '任务已接受，等待执行', applied: '已应用并回读', restored: '已恢复并回读', failed: '失败', partial: '部分完成', unknown: '执行结果未知',
  };
  const reasons: Record<string, string> = {
    'route.before_unconfirmed': '无法确认节点前态',
    'route.ssh_trust_changed': '节点 SSH 身份未确认或已变化，请到节点页面重新测试并确认。',
    'route.before_unavailable': '原运行值或专用文件前态不完整',
    'route.current_state_conflict': '现态与这次记录不符，请核对节点',
    'route.restore_history_changed': '较晚的调优或原记录变化阻止本次恢复',
    'route.congestion_unavailable': '节点内核未注册所选拥塞算法',
    'route.qdisc_unavailable': '未确认节点支持所选默认队列',
    'route.support_unconfirmed': '无法确认节点的执行条件',
    'route.runtime_failed': '运行设置或回读不匹配',
    'route.runtime_unconfirmed': '无法确认全部运行结果',
    'route.persistence_failed': '持久文件写入或字节回读不匹配',
    'route.persistence_unconfirmed': '无法确认持久文件结果',
    'route.process_interrupted': '中心中断，保留最后取得的观察',
    'route.feedback_failed': 'Task 反馈保存失败',
  };
  return <section aria-label="线路任务结果" data-route-task={task.id}>
    <h3>{outcomes[result.outcome] ?? '线路任务'}</h3>
    <p>节点 {result.alias} ({task.node_id}) · {result.address}</p>
    <p>任务 {task.id} · {stateLabel(task.kind)} · {stateLabel(task.status)}
      {task.phase ? <> · 阶段 {stateLabel(task.phase)}</> : null}
      {' · '}设置命令退出 {result.exit_code ?? '未知或尚未执行'}
    </p>
    {result.original_task_id ? <p>关联原应用 <a href={`/tasks?task_id=${encodeURIComponent(result.original_task_id)}`}>{result.original_task_id}</a></p> : null}
    {result.error_code ? <p>{reasons[result.error_code] ?? result.error_code}</p> : null}
    {result.error_code === 'route.ssh_trust_changed' ? <a href="/nodes">打开节点页面</a> : null}
    <a href={`/tasks?task_id=${encodeURIComponent(task.id)}`}>查看线路任务 {task.id}</a>{' '}
    <button type="button" disabled={reading} onClick={onRead}>读取线路任务结果</button>
    {result.outcome === 'queued' ? <p>以原任务的真实运行与持久回读为准。</p> : null}
    <details>
      <summary>九项运行值与文件观察</summary>
      <h4>运行前</h4><Values observation={result.before} />
      <h4>运行后</h4><Values observation={result.after} />
      <p>{result.persistence.path} · {persistenceLabels[result.persistence.status] ?? result.persistence.status}</p>
      <h4>文件原态</h4><FileState file={result.persistence.before} />
      <h4>文件现态</h4><FileState file={result.persistence.after} />
    </details>
  </section>;
}

export function RouteTuningPanel({ client, nodes, pending, revision, confirmationVersion, beginReview, beginRequest }: RouteTuningControl) {
  const [mode, setMode] = useState<RouteTuningMode>('direct');
  const [window, setWindow] = useState<RouteTuningWindow['kind'] | ''>('');
  const scope = useMemo(() => ({ client, nodes, revision }), [client, nodes, revision]);
  const activeScope = useRef<typeof scope | null>(scope);
  activeScope.current = scope;
  type PreviewState = { scope: typeof scope; plan?: RouteTuningPlan; input?: RouteTuningInput; error?: ApiError; reading?: boolean };
  type RestoreState = { scope: typeof scope; confirmationVersion: number; plan?: RouteTuningRestorePlan; error?: ApiError; reading?: boolean };
  const [state, setState] = useState<PreviewState | null>(null);
  const request = useRef<AbortController | null>(null);
  const [selection, setSelection] = useState<{ state: PreviewState; node: string; confirmationVersion: number } | null>(null);
  const [restore, setRestore] = useState<RestoreState | null>(null);
  const restoreRequest = useRef<AbortController | null>(null);
  const [submission, setSubmission] = useState<{ source: ApiClient; task: TaskRecord }[] | null>(null);
  const [submitted, setSubmitted] = useState<{ state: PreviewState; nodes: Set<string> } | null>(null);
  const [submitError, setSubmitError] = useState<{ scope: typeof scope; error: ApiError } | null>(null);
  const [readError, setReadError] = useState<{ scope: typeof scope; error: ApiError } | null>(null);
  const [readingTask, setReadingTask] = useState<string | null>(null);

  useEffect(() => {
    activeScope.current = scope;
    return () => {
      activeScope.current = null;
      request.current?.abort();
      restoreRequest.current?.abort();
    };
  }, [scope]);
  useEffect(() => () => restoreRequest.current?.abort(), [confirmationVersion]);

  const shown = state?.scope === scope ? state : null;
  const reviewed = selection && selection.state === shown && selection.confirmationVersion === confirmationVersion ? selection : null;
  const restoreReview = restore?.scope === scope && restore.confirmationVersion === confirmationVersion ? restore : null;
  const confirmation = useRef({ apply: reviewed, restore: restoreReview?.plan });
  confirmation.current = { apply: reviewed, restore: restoreReview?.plan };
  const submittedNodes = submitted && submitted.state === shown ? submitted.nodes : new Set<string>();
  const cancelApply = () => {
    confirmation.current.apply = null;
    setSelection(null);
  };
  const invalidate = () => {
    request.current?.abort();
    setState(null);
    cancelApply();
  };
  const invalidateRestore = () => {
    restoreRequest.current?.abort();
    confirmation.current.restore = undefined;
    setRestore(null);
  };
  const putTask = (task: TaskRecord) => {
    setSubmission(existing => [...(existing ?? []).filter(item => item.source === client && item.task.id !== task.id), { source: client, task }]);
  };
  const readTask = async (task: TaskRecord) => {
    setReadingTask(task.id);
    setReadError(null);
    const result = await client.getTaskRecord(task.id);
    setReadingTask(null);
    if (scope !== activeScope.current) return;
    if (result.ok) putTask(result.value);
    else setReadError({ scope, error: result.error });
  };
  const checkApply = (target: RouteTuningTarget) => {
    if (!shown?.plan || !target.settings || submittedNodes.has(target.node_id) || !beginReview()) return;
    invalidateRestore();
    setSelection({ state: shown, node: target.node_id, confirmationVersion });
    setSubmitError(null);
  };
  const submit = async (action: 'apply' | 'restore') => {
    const apply = action === 'apply' && confirmation.current.apply === reviewed && reviewed?.state.input && reviewed.state.plan
      ? { node: reviewed.node, state: reviewed.state, input: reviewed.state.input, plan: reviewed.state.plan }
      : null;
    const recovery = action === 'restore' && confirmation.current.restore === restoreReview?.plan ? restoreReview?.plan : undefined;
    if (!apply && !recovery) return;
    const release = beginRequest();
    if (!release) return;
    setSubmitError(null);
    cancelApply();
    invalidateRestore();
    if (apply) {
      setSubmitted({ state: apply.state, nodes: new Set([...submittedNodes, apply.node]) });
    }
    try {
      const result = recovery
        ? await client.restoreRouteTuning(recovery.node_id, recovery.original_task_id, recovery.preview_id)
        : await client.applyRouteTuning(apply!.node, apply!.input, apply!.plan.preview_id);
      if (scope !== activeScope.current) return;
      if (result.ok) {
        putTask(result.value);
      } else {
        if (apply && result.error.code && ['CONFLICT', 'INVALID_ARGUMENT', 'NOT_FOUND', 'UNAVAILABLE'].includes(result.error.code)) {
          setSubmitted({ state: apply.state, nodes: submittedNodes });
        }
        setSubmitError({ scope, error: result.error });
      }
    } finally {
      release();
    }
  };
  return <section className="panel network-tuning" aria-label="TCP 线路调优">
    <h2>TCP 线路调优</h2>
    <form onChange={invalidate} onSubmit={async event => {
      event.preventDefault();
      if (!window || pending) return;
      invalidate();
      invalidateRestore();
      const input = readRouteForm(new FormData(event.currentTarget), mode, window);
      const controller = new AbortController();
      request.current = controller;
      setState({ scope, reading: true });
      const result = await client.previewRouteTuning(input, controller.signal);
      if (controller.signal.aborted || scope !== activeScope.current) return;
      setState(result.ok ? { scope, input, plan: result.value } : { scope, input, error: result.error });
    }}>
      <fieldset disabled={pending}>
        <legend>线路输入</legend>
        <p><label htmlFor="route-topology">线路拓扑</label>{' '}
          <select id="route-topology" value={mode} onChange={event => setMode(event.target.value as RouteTuningMode)}>
            <option value="direct">直连</option>
            <option value="proxy">中转 · 程序转发</option>
            <option value="dnat">中转 · 内核 DNAT</option>
          </select>
        </p>
        <NumberField name="route-client-mbps" label="电脑下行带宽（Mbps）" min={0} />
        <p><label htmlFor="route-window">电脑接收窗口</label>{' '}
          <select id="route-window" value={window} onChange={event => setWindow(event.target.value as typeof window)} required>
            <option value="">请选择</option><option value="small">较小</option><option value="large">较大</option>
            <option value="unlimited">未受限</option><option value="unknown">未知</option><option value="exact">填写实值</option>
          </select>
        </p>
        {window === 'exact' ? <NumberField name="route-window-bytes" label="接收窗口（字节）" min={1} integer /> : null}
        <HopFields hop="first" direction={mode === 'direct' ? directionLabels.client_to_server : directionLabels.client_to_relay} />
        {mode === 'direct' ? null : <>
          <NodeFields role="relay" label="中转机" nodes={nodes} portOnly={mode === 'dnat'} />
          <HopFields hop="second" direction={directionLabels.relay_to_server} />
        </>}
        <NodeFields role="server" label={mode === 'direct' ? '服务器' : '落地机'} nodes={nodes} portOnly={false} />
        <button type="submit" disabled={shown?.reading}>{shown?.reading ? '正在预览…' : '预览线路九项参数'}</button>
      </fieldset>
    </form>
    {shown?.error ? <ErrorBlock error={shown.error} title={
      shown.error.code === 'INVALID_ARGUMENT' && shown.input?.relay && shown.input.relay.node_id === shown.input.server.node_id
        ? '中转机和落地机选中了同一节点，请为其中一端改选另一个已保存节点。'
        : '无法生成线路预览'
    } /> : null}
    {shown?.plan ? <RoutePreview plan={shown.plan} pending={pending} selected={reviewed?.node} submitted={submittedNodes}
      onReview={checkApply} onReject={cancelApply} onConfirm={() => void submit('apply')} onCancel={invalidate} /> : null}
    <form onChange={invalidateRestore} onSubmit={async event => {
      event.preventDefault();
      if (pending || !beginReview()) return;
      cancelApply();
      setSubmitError(null);
      invalidateRestore();
      const fields = new FormData(event.currentTarget);
      const nodeId = String(fields.get('route-restore-node'));
      const taskId = String(fields.get('route-original-task')).trim();
      if (!nodeId || !taskId) return;
      const controller = new AbortController();
      restoreRequest.current = controller;
      setRestore({ scope, confirmationVersion, reading: true });
      const result = await client.previewRouteRestore(nodeId, taskId, controller.signal);
      if (controller.signal.aborted || scope !== activeScope.current) return;
      setRestore(result.ok ? { scope, confirmationVersion, plan: result.value } : { scope, confirmationVersion, error: result.error });
    }}>
      <fieldset disabled={pending}>
        <legend>从原线路应用任务恢复</legend>
        <p><label htmlFor="route-restore-node">恢复目标节点</label>{' '}
          <select id="route-restore-node" name="route-restore-node" required defaultValue="">
            <option value="">请选择已保存节点</option>
            {nodes.map(node => <option key={node.id} value={node.id}>{node.alias} ({node.id})</option>)}
          </select>
        </p>
        <p><label htmlFor="route-original-task">原线路应用任务 ID</label>{' '}
          <input id="route-original-task" name="route-original-task" required /></p>
        <button type="submit" disabled={restoreReview?.reading}>核对原值与文件</button>
      </fieldset>
    </form>
    {restoreReview?.error ? <ErrorBlock error={restoreReview.error} title="无法核对恢复依据" /> : null}
    {restoreReview?.plan ? <section role="dialog" aria-label="确认恢复线路参数">
      <h3>恢复九项原值与专用文件</h3>
      <p>当前目标 {restoreReview.plan.alias} ({restoreReview.plan.node_id}) · {restoreReview.plan.address}</p>
      <p>原应用 <a href={`/tasks?task_id=${encodeURIComponent(restoreReview.plan.original_task_id)}`}>{restoreReview.plan.original_task_id}</a> · {restoreReview.plan.original_address}</p>
      <Settings values={restoreReview.plan.settings} />
      <p>{restoreReview.plan.persistence_path}</p>
      <FileState file={restoreReview.plan.original_file} />
      <p>执行时会核对节点现态。无法归因于该次应用的状态需要先人工核对。</p>
      <button type="button" disabled={pending} onClick={invalidateRestore}>取消</button>
      <button type="button" disabled={pending} onClick={() => void submit('restore')}>确认恢复此节点</button>
    </section> : null}
    {submitError?.scope === scope ? <><ErrorBlock error={submitError.error} title="线路任务提交未确认" /><p>请先查原任务列表，再决定是否重新提交。</p></> : null}
    {readError?.scope === scope ? <ErrorBlock error={readError.error} title="读取线路任务失败" /> : null}
    {submission?.filter(item => item.source === client).map(({ task }) => <RouteTask key={task.id} task={task}
      onRead={() => void readTask(task)} reading={readingTask !== null} />)}
  </section>;
}

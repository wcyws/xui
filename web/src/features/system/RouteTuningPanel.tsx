import { useEffect, useMemo, useRef, useState } from 'react';
import type { ApiClient } from '../../api/ApiClient';
import type { ApiError } from '../../api';
import { routeTuningKeys } from '../../api/types';
import type {
  NodeSummary, RouteTuningBuffer, RouteTuningInput, RouteTuningMode,
  RouteTuningPlan, RouteTuningSettings, RouteTuningWindow,
} from '../../api/types';
import { ErrorBlock } from '../../components';

const directionLabels = {
  client_to_server: '电脑 → 服务器',
  client_to_relay: '电脑 → 中转机',
  relay_to_server: '中转机 → 落地机',
  end_to_end: '电脑 → 落地机（全程）',
};
const bandwidthLabels = { client: '电脑下行', relay: '中转机端口', server: '服务器端口' };
const bufferLabels = { bdp: '2 × BDP + 2 MiB', memory: '节点内存的 1/32', maximum: '256 MiB 上限', minimum: '4 MiB 下限' };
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
  return <p>{label} · {directionLabels[buffer.link]} · BDP {buffer.bdp_bytes} 字节 · 上限 {buffer.max_bytes} 字节 · 依据 {bufferLabels[buffer.limit]}</p>;
}

function RoutePreview({ plan, onCancel }: { plan: RouteTuningPlan; onCancel: () => void }) {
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
        <Buffer label="发送" buffer={target.send} />
        <Buffer label="接收" buffer={target.receive} />
        <Settings values={target.settings} />
      </> : <p>此节点只执行 DNAT 转发，无线路参数可应用。</p>}
    </section>)}
    <button type="button" onClick={onCancel}>取消线路预览</button>
  </section>;
}

export function RouteTuningPanel({ client, nodes, pending, revision }: RouteTuningControl) {
  const [mode, setMode] = useState<RouteTuningMode>('direct');
  const [window, setWindow] = useState<RouteTuningWindow['kind'] | ''>('');
  const scope = useMemo(() => ({ client, nodes, revision }), [client, nodes, revision]);
  const activeScope = useRef(scope);
  activeScope.current = scope;
  type PreviewState = { scope: typeof scope; plan?: RouteTuningPlan; error?: ApiError; reading?: boolean };
  const [state, setState] = useState<PreviewState | null>(null);
  const request = useRef<AbortController | null>(null);
  useEffect(() => () => request.current?.abort(), [scope]);
  const shown = state?.scope === scope ? state : null;
  const invalidate = () => {
    request.current?.abort();
    setState(null);
  };
  return <section className="panel network-tuning" aria-label="TCP 线路调优">
    <h2>TCP 线路调优</h2>
    <form onChange={invalidate} onSubmit={async event => {
      event.preventDefault();
      if (!window || pending) return;
      invalidate();
      const input = readRouteForm(new FormData(event.currentTarget), mode, window);
      const controller = new AbortController();
      request.current = controller;
      setState({ scope, reading: true });
      const result = await client.previewRouteTuning(input, controller.signal);
      if (controller.signal.aborted || scope !== activeScope.current) return;
      setState(result.ok ? { scope, plan: result.value } : { scope, error: result.error });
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
    {shown?.error ? <ErrorBlock error={shown.error} title="无法生成线路预览" /> : null}
    {shown?.plan ? <RoutePreview plan={shown.plan} onCancel={invalidate} /> : null}
  </section>;
}

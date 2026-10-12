import type { ApiError, TaskRecord } from '../../api';
import type { KernelDefaultEntry, KernelDefaultState, NodeSummary } from '../../api/types';
import type { AsyncState } from '../../hooks/useAsync';
import { EmptyState, ErrorBlock, Spinner } from '../../components';

export interface KernelDefaultControl {
  pending: boolean;
  selection: KernelDefaultEntry | null;
  confirming: boolean;
  error: ApiError | null;
  task: TaskRecord | null;
  onSelect: (entry: KernelDefaultEntry) => void;
  onReview: () => void;
  onCancel: () => void;
  onConfirm: () => void;
}

export function KernelDefaultPanel({ node, state, control }: {
  node: NodeSummary | undefined;
  state: AsyncState<KernelDefaultState | null>;
  control: KernelDefaultControl;
}) {
  const data = state.data;
  const selectable = !!node && !state.loading && !state.error && data?.node_id === node.id && data.status === 'ready';
  return <>
    {node && state.loading ? <Spinner label="正在读取已安装内核和有效启动菜单…" /> : null}
    {node && state.error ? <ErrorBlock error={state.error} title="无法读取默认内核" /> : null}
    {node && data ? <section className="panel kernel-default">
      <h2>已安装内核与默认启动项</h2>
      <p>{node.alias} · {node.id} · {node.host}:{node.sshPort}</p>
      <p>观察时间：{data.observed_at}。设置影响以后 GRUB 的持久默认项；当前运行内核不因此切换。</p>
      {data.installed.length ? <table className="kernel-table"><thead><tr><th>已安装包</th><th>包版本</th><th>架构 / 状态</th><th>image release</th></tr></thead>
        <tbody>{data.installed.map(pkg => <tr key={`${pkg.name}-${pkg.version}-${pkg.architecture}`}><td className="mono">{pkg.name}</td><td>{pkg.version}</td><td>{pkg.architecture} · {pkg.status}</td><td className="mono">{pkg.release || '未确认 image'}</td></tr>)}</tbody>
      </table> : <EmptyState>没有可确认的已安装内核。</EmptyState>}
      <p>持久默认：{data.default ? <><span className="mono">{data.default.title}</span> · {data.default.release} · {data.default.mode === 'saved' ? 'saved_entry 记忆模式' : '固定模式'}<br /><span className="mono">selector: {data.default.selector} · ID: {data.default.entry_id}</span></> : '未解析'}</p>
      <p>下次启动：{data.next_entry ? <><span className="mono">{data.next_entry.title} · {data.next_entry.selector}</span>。next_entry 优先覆盖一次，设置固定默认不会清除它。</> : '没有 next_entry 一次覆盖；按持久默认项。'}</p>
      <p>prev_saved_entry：<span className="mono">{data.prev_saved_entry ?? '无'}</span>。存在时标准 GRUB 会恢复 saved_entry 历史；固定默认仍按固定 ID。</p>
      <p>保存选择：{data.save_default ? '启用 GRUB_SAVEDEFAULT / savedefault' : '未观察到 savedefault'}。固定默认覆盖记忆默认，不会清除或改写 grubenv。</p>
      {data.status === 'unsupported' ? <p role="status">此节点暂不可设置：{data.reason}。请修正节点实际配置后手动 Refresh；页面不会提交未知菜单。</p> : null}
      {selectable && data.entries.length ? <table className="kernel-table"><thead><tr><th>有效标准启动项</th><th>image release</th><th>包版本</th><th>选择</th></tr></thead>
        <tbody>{data.entries.map(entry => <tr key={entry.entry_id}><td><span>{entry.title}</span><br /><span className="mono">{entry.entry_id}</span></td><td className="mono">{entry.release}</td><td>{entry.package.name} · {entry.package.version} · {entry.package.architecture}</td><td><button type="button" disabled={control.pending} onClick={() => control.onSelect(entry)}>{control.selection === entry ? '已选择默认项' : '选择默认项'}</button></td></tr>)}</tbody>
      </table> : null}
      {selectable && control.selection ? <div>
        <p className="mono">选择：{control.selection.title} · {control.selection.entry_id}</p>
        <button type="button" disabled={control.pending} onClick={control.onReview}>核对默认启动影响</button>
        {control.confirming ? <div role="dialog" aria-label="确认默认内核">
          <p>目标节点：{node.id} · {node.host}:{node.sshPort}</p>
          <p className="mono">{control.selection.title}<br />{control.selection.entry_id}<br />{control.selection.package.name} · {control.selection.package.version} · {control.selection.package.architecture} · image {control.selection.release}</p>
          <p className="mono" data-default-observation="current">当前持久默认：{data.default ? <>{data.default.title} · image {data.default.release}<br />来源：{data.default.mode}（{data.default.mode === 'saved' ? 'saved_entry 记忆默认' : '固定默认'}）<br />selector: {data.default.selector} · ID: {data.default.entry_id}</> : '未解析'}</p>
          <p className="mono" data-default-observation="next">next_entry：{data.next_entry ? <>{data.next_entry.title} · image {data.next_entry.release}<br />selector: {data.next_entry.selector} · ID: {data.next_entry.entry_id}。仍优先覆盖一次。</> : '无；按持久默认项。'}</p>
          <p className="mono" data-default-observation="prev">prev_saved_entry：{data.prev_saved_entry ?? '无'}。保留原恢复安排。</p>
          <p>将写入固定 ID 默认配置，先检查标准 GRUB 预览，再执行 update-grub 并读取有效配置。菜单或输入已变化时拒绝此确认；失败可能留下部分配置，需先检查原任务并 Refresh。</p>
          <p>不重启节点，也不切换当前运行内核。next_entry 仍优先一次；prev_saved_entry 与 saved_entry、GRUB_SAVEDEFAULT 和其它菜单保留。固定默认覆盖 saved 记忆模式。</p>
          <button type="button" disabled={control.pending} onClick={control.onCancel}>取消</button>
          <button type="button" disabled={control.pending} onClick={control.onConfirm}>{control.pending ? '正在提交…' : '确认设置默认内核'}</button>
        </div> : null}
      </div> : null}
    </section> : null}
    {control.error ? <section className="panel"><ErrorBlock error={control.error} title="未确认默认内核任务接受" /><p>结果可能未知；先查看原 Tasks，页面不会自动重发。</p></section> : null}
    {control.task ? <section className="panel"><p>任务已接受：{control.task.node_id} · {control.task.kind}</p><a href={`/tasks?task_id=${encodeURIComponent(control.task.id)}`}>查看原默认内核任务 {control.task.id}</a><p>接受不等于设置完成；以任务中实际工具退出和有效配置回读为准，随后手动 Refresh 读取此节点真实默认项。</p></section> : null}
  </>;
}

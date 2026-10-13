import type { ApiError, TaskRecord } from '../../api';
import type { NetworkTuningPreset, NodeSummary } from '../../api/types';
import { ErrorBlock } from '../../components';

export interface NetworkTuningControl {
  preset: NetworkTuningPreset | '';
  pending: boolean;
  confirming: boolean;
  error: ApiError | null;
  task: TaskRecord | null;
  onPreset: (preset: NetworkTuningPreset | '') => void;
  onReview: () => void;
  onCancel: () => void;
  onConfirm: () => void;
}

export function NetworkTuningPanel({ node, control }: { node: NodeSummary | undefined; control: NetworkTuningControl }) {
  return <>
    {node ? <section className="panel network-tuning">
      <h2>网络调优</h2>
      <p>{node.alias} · {node.id} · {node.host}:{node.sshPort}</p>
      <label htmlFor="network-tuning-preset">选择网络调优 preset</label>
      <select id="network-tuning-preset" value={control.preset} disabled={control.pending} onChange={event => control.onPreset(event.target.value as NetworkTuningPreset | '')}>
        <option value="">请选择</option>
        <option value="bbr-fq-tfo">BBR / FQ / TCP Fast Open (3)</option>
      </select>
      <p>以已保存 SSH 账号的实际权限设置三个运行值，并写入本次自有持久文件。设置可能部分生效或因断连而未知。</p>
      <button type="button" disabled={control.pending || control.preset !== 'bbr-fq-tfo'} onClick={control.onReview}>核对网络调优与影响</button>
      {control.confirming ? <div role="dialog" aria-label="确认网络调优">
        <p>目标节点：{node.alias} · <span className="mono">{node.id} · {node.host}:{node.sshPort}</span></p>
        <p>preset：{control.preset}</p>
        <pre>{'net.core.default_qdisc = fq\nnet.ipv4.tcp_congestion_control = bbr\nnet.ipv4.tcp_fastopen = 3'}</pre>
        <p>FQ 只设置后续默认队列，不重写现有接口队列。BBR 改新连接默认，监听连接可继承原选择。TFO 3 启用客户端 0x1 与服务端 0x2，应用仍需相应 socket 调用。</p>
        <p>使用已保存 SSH 账号的实际权限；仅新建或替换有 XUI 标识的普通文件 /etc/sysctl.d/99-xui-network-tuning.conf。其他配置可能覆盖启动加载结果，写入文件不保证重启后生效。</p>
        <p>运行写入不是事务，失败可能部分生效，断连结果可能未知。不会自动回滚、重试或重启；不承诺加速、现有连接全部切换、所有应用启用 TFO 或 Core 就绪。</p>
        <button type="button" disabled={control.pending} onClick={control.onCancel}>取消</button>
        <button type="button" disabled={control.pending} onClick={control.onConfirm}>{control.pending ? '正在提交…' : '确认网络调优'}</button>
      </div> : null}
    </section> : null}
    {control.error ? <section className="panel"><ErrorBlock error={control.error} title="未确认网络调优任务接受" /><p>结果可能未知；先查看原 Tasks，页面不会自动重发。</p></section> : null}
    {control.task ? <section className="panel"><p>网络调优任务已接受：{control.task.node_id} · {control.task.kind}</p><a href={`/tasks?task_id=${encodeURIComponent(control.task.id)}`}>查看原网络调优任务 {control.task.id}</a><p>202 只表示接受。真实阶段、退出、前后运行观察和持久文件字节保存在原任务与日志；applied 仅证明本次运行值与持久输入，不保证重启或所有连接、应用生效。</p></section> : null}
  </>;
}

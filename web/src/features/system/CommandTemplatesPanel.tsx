import type { ApiError, TaskRecord } from '../../api';
import type { CommandTemplate, CommandTemplatePreview, NodeSummary } from '../../api/types';
import { ErrorBlock } from '../../components';

export interface CommandTemplatesControl {
  templates: CommandTemplate[] | null; loading: boolean; templateId: string;
  params: Record<string, string>; reading: boolean; pending: boolean;
  review: { target: NodeSummary; preview: CommandTemplatePreview } | null;
  error: ApiError | null; task: TaskRecord | null;
  onTemplate: (id: string) => void; onParam: (name: string, value: string) => void;
  onReview: () => void; onCancel: () => void; onConfirm: () => void;
}
export function CommandTemplatesPanel({ node, control: c }: { node?: NodeSummary; control: CommandTemplatesControl }) {
  const template = c.templates?.find(t => t.id === c.templateId);
  const { target, preview } = c.review ?? {};
  return <section className="panel" aria-label="受控命令模板">
    <h2>受控命令模板</h2>
    {c.loading ? <p>正在读取模板目录…</p> : null}
    <label htmlFor="command-template">选择模板</label>
    <select id="command-template" value={c.templateId} disabled={c.pending || c.loading} onChange={e => c.onTemplate(e.target.value)}>
      <option value="">Choose a template</option>
      {c.templates?.map(t => <option key={t.id} value={t.id}>{t.name} ({t.id} v{t.version})</option>)}
    </select>
    {template?.parameters.map(p => <div key={p.name}>
      <label htmlFor={`template-${p.name}`}>{p.label}</label>
      <input id={`template-${p.name}`} type={p.secret ? 'password' : 'text'} autoComplete="off" value={c.params[p.name] ?? ''} disabled={c.pending} onChange={e => c.onParam(p.name, e.target.value)} />
      <p>{p.help}</p>
    </div>)}
    <button type="button" disabled={!node || !template || c.pending || c.reading} onClick={c.onReview}>{c.reading ? '正在核对…' : '核对模板命令'}</button>
    {node && target && preview ? <div role="dialog" aria-label="确认模板命令">
      <p>目标：{target.alias} · {target.id} · {target.host}:{target.sshPort} </p>
      <p>SSH 登录账号（本次核对）：{preview.ssh_username}；命令由 root Agent 子进程执行。</p>
      {preview.template_id === 'https-basic-status' ? <p>HTTPS Basic 用户名：{preview.params.username}</p> : null}
      <p>{preview.template_id} · version {preview.template_version}</p>
      <pre>{preview.display_command}</pre><pre>{preview.display_stdin}</pre>
      <p>执行使用当前 Node 的凭据与信任配置；本次核对不冻结后续配置。</p>
      <p>{preview.effect}</p><p>{preview.output_policy}</p>
      <button type="button" disabled={c.pending} onClick={c.onCancel}>取消模板执行</button>
      <button type="button" disabled={c.pending} onClick={c.onConfirm}>{c.pending ? '正在提交…' : '确认执行模板'}</button>
    </div> : null}
    {c.error ? <ErrorBlock error={c.error} title="未确认模板结果" /> : null}
    {c.task ? <p>{c.error ? '先前任务已接受：' : '任务已接受：'}{c.task.node_id} · {c.task.kind} · <a href={`/tasks?task_id=${encodeURIComponent(c.task.id)}`}>查看原模板任务 {c.task.id}</a>。接受不等于执行完成；未知结果不自动重发。</p> : null}
  </section>;
}

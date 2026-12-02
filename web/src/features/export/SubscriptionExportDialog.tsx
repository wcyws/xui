import { ExportRowSummary } from './ExportRowSummary';
import { stringify } from 'lossless-json';
import { useEffect, useRef, useState } from 'react';
import { useApiClient } from '../../api';
import type { ApiError } from '../../api';
import type { StaticExportRequest, StaticExportResult, NodeClientBinding, DraftInbound, NodeSummary } from '../../api/types';
import { ErrorBlock, Spinner } from '../../components';

const connectionLabels = { host: '对外主机地址', port: '对外端口', sni: 'TLS 服务器名称', pin: '叶证书 SHA256 指纹（可选）', sid: 'REALITY 短 ID' };

function previewReasonMessage(code: string, message: string): string {
  switch (code) {
    case 'node_policy_missing': return '中心节点额度 A 策略未知';
    case 'server_name_required': return '需要填写明确 TLS / REALITY 服务器名称（SNI）';
    case 'unsupported_parameter': return '所选静态格式无法完整表示该配置参数';
    case 'no_applied_revision': return '此节点尚无已应用版本';
    default: return message;
  }
}

type Connection = { id: string; selected: boolean; endpointSource: 'manual' | 'hostname_binding'; host: string; port: string; sni: string; pin: string; sid: string; explicitSid: boolean };
export function SubscriptionExportDialog({ clientId, nodeId, clientName, node, binding, inbounds, identityVersion, disabled = false, onAddToZIP, onInvalidate }: {
  clientId: string; nodeId: string; binding: NodeClientBinding; inbounds: DraftInbound[]; identityVersion: string; disabled?: boolean;
  clientName?: string; node?: Pick<NodeSummary, 'alias' | 'host'>;
  onAddToZIP?: (input: StaticExportRequest) => void; onInvalidate?: () => void;
}) {
  const api = useApiClient();
  const [open, setOpen] = useState(false);
  const [source, setSource] = useState<'applied' | 'saved_draft'>('applied');
  const [format, setFormat] = useState<StaticExportRequest['format']>('raw');
  const [localSOCKSPort, setLocalSOCKSPort] = useState('');
  const [connections, setConnections] = useState<Connection[]>([]);
  const [result, setResult] = useState<StaticExportResult | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [pending, setPending] = useState(false);
  const request = useRef(0);
  const bindingVersion = JSON.stringify(binding);
  const inboundsVersion = stringify(inbounds);
  function invalidate() { request.current++; setResult(null); setError(null); setPending(false); onInvalidate?.(); }
  useEffect(() => {
    invalidate(); setOpen(false); setSource('applied'); setFormat('raw'); setLocalSOCKSPort('');
    setConnections(binding.inbound_ids.map(id => ({ id, selected: true, endpointSource: 'manual', host: '', port: '', sni: '', pin: '', sid: '', explicitSid: false })));
    return () => { request.current++; };
  }, [api, clientId, nodeId, bindingVersion, identityVersion, disabled, inboundsVersion]);
  function change(index: number, patch: Partial<Connection>) { invalidate(); setConnections(values => values.map((v, i) => i === index ? { ...v, ...patch } : v)); }
  function exportInput(): StaticExportRequest {
    return { client_id: clientId, source, format, ...(format === 'xray_json' ? { local_socks_port: Number(localSOCKSPort) } : {}), selection: connections.filter(c => c.selected).map(c => ({
      node_id: nodeId, inbound_id: c.id, ...(c.endpointSource === 'hostname_binding' ? { endpoint_source: c.endpointSource } : {}), advertised: { host: c.endpointSource === 'manual' ? c.host : '', port: Number(c.port) },
      tls: { server_name: c.endpointSource === 'manual' ? c.sni : '', ...(c.pin ? { pin_sha256: c.pin } : {}), ...(c.explicitSid ? { reality_short_id: c.sid } : {}) },
    })) };
  }
  async function preview() {
    const token = ++request.current;
    setPending(true); setError(null); setResult(null);
    const response = await api.exportStaticSubscription(exportInput());
    if (token !== request.current) return;
    if (response.ok) setResult(response.value); else setError(response.error);
    setPending(false);
  }
  function download() {
    if (!result?.artifact) return;
    const artifact = result.artifact;
    const url = URL.createObjectURL(new Blob([artifact.content], { type: artifact.media_type }));
    const a = document.createElement('a'); a.href = url; a.download = artifact.filename; a.click(); URL.revokeObjectURL(url);
  }
  const selected = connections.filter(c => c.selected);
  const cannotPreview = pending || selected.length === 0 || format === 'xray_json' && (selected.length !== 1 || !/^\d+$/.test(localSOCKSPort) || Number(localSOCKSPort) < 1 || Number(localSOCKSPort) > 65535) || selected.some(c => c.endpointSource === 'manual' && !c.host || !/^\d+$/.test(c.port) || Number(c.port) < 1 || Number(c.port) > 65535);
  return <>
    <button type="button" disabled={disabled || binding.inbound_ids.length === 0} onClick={() => { invalidate(); setOpen(true); }}>导出静态链接</button>
    {open ? <section className="panel subscription-export" role="dialog" aria-label="静态链接导出">
      <div className="client-workspace-heading">
        <h3>导出静态链接</h3>
        <button type="button" onClick={() => { invalidate(); setOpen(false); }}>关闭导出</button>
      </div>
      <dl className="kv client-binding-summary">
        <dt>用户</dt><dd>{clientName ? `${clientName} · ${clientId}` : clientId}</dd>
        <dt>节点</dt><dd>{node ? `${node.alias} · ${node.host} · ${nodeId}` : nodeId}</dd>
      </dl>
      <div className="subscription-export__fields">
        <label>配置来源 <select aria-label="导出来源" value={source} onChange={e => { invalidate(); setSource(e.target.value as typeof source); }}>
          <option value="applied">最近已应用版本</option><option value="saved_draft">已保存草稿（未应用）</option>
        </select></label>
        <label>导出格式 <select aria-label="导出格式" value={format} onChange={e => { invalidate(); setFormat(e.target.value as typeof format); }}>
          <option value="raw">原始链接</option><option value="base64">Base64 订阅文件</option><option value="xray_json">Xray 客户端 JSON</option>
        </select></label>
        {format === 'xray_json' ? <label>本地 SOCKS 端口 <input aria-label="本地 SOCKS 端口" inputMode="numeric" value={localSOCKSPort} onChange={e => { invalidate(); setLocalSOCKSPort(e.target.value); }} /></label> : null}
      </div>
      <details>
        <summary>格式与证书说明</summary>
        {format === 'xray_json' ? <p>GECKO、Sudoku 和 header-custom 连接没有标准分享 URI。请选择单个连接并使用此 JSON。Xray 将在 127.0.0.1 提供免认证 SOCKS 服务并启用 UDP。指定叶证书指纹时，Xray 匹配该指纹即可独立验证，不再要求 CA 和服务器名称均验证通过；未指定指纹时按 CA 和服务器名称验证。</p>
          : <p>官方 Hysteria URI 客户端仍按 CA 和服务器名称（SNI）验证；指定叶证书指纹时还必须匹配该指纹。其他 URI 的指纹验证取决于实际客户端支持。</p>}
        <p>Base64 编码整个链接文件。如需额外的私有 CA 证书信任，请在客户端另行明确配置；下载不会自动添加信任或证书指纹。</p>
      </details>
      {connections.map((c, i) => <fieldset className="subscription-export__connection" key={c.id}>
        <legend>{inbounds.find(v => v.id === c.id)?.tag ?? c.id} ({c.id})</legend>
        <label className="client-inbound"><input type="checkbox" aria-label={`导出入站 ${c.id}`} checked={c.selected} onChange={e => change(i, { selected: e.target.checked })} />包含此入站</label>
        <div className="subscription-export__fields">
          <label>地址模式<select aria-label={`导出地址模式 ${c.id}`} value={c.endpointSource} onChange={e => change(i, { endpointSource: e.target.value as Connection['endpointSource'] })}>
            <option value="manual">手动填写地址和 SNI</option><option value="hostname_binding">使用所选配置来源的主机名绑定</option>
          </select></label>
          {(['host', 'port', 'sni'] as const).filter(field => c.endpointSource === 'manual' || field === 'port').map(field => <label key={field}>
            {connectionLabels[field]}
            <input aria-label={`${connectionLabels[field]} · ${c.id}`} inputMode={field === 'port' ? 'numeric' : undefined} value={c[field]} onChange={e => change(i, { [field]: e.target.value })} />
          </label>)}
        </div>
        {c.endpointSource === 'hostname_binding' ? <p>预览从{source === 'applied' ? '已应用版本' : '已保存草稿'}读取地址和 SNI。请手动填写对外端口。</p> : null}
        <details>
          <summary>证书指纹与 REALITY</summary>
          <div className="subscription-export__fields">
            {(['pin', 'sid'] as const).map(field => <label key={field}>
              {connectionLabels[field]}
              <input aria-label={`${connectionLabels[field]} · ${c.id}`} value={c[field]} onChange={e => change(i, { [field]: e.target.value })} />
            </label>)}
          </div>
          <label className="client-inbound"><input type="checkbox" aria-label={`指定短 ID ${c.id}`} checked={c.explicitSid} onChange={e => change(i, { explicitSid: e.target.checked })} />指定 REALITY 短 ID（可留空）</label>
        </details>
      </fieldset>)}
      <div className="draft-actions">
        <button type="button" disabled={cannotPreview} onClick={preview}>预览静态链接</button>
        {onAddToZIP ? <button type="button" disabled={cannotPreview || disabled} onClick={() => { onAddToZIP(exportInput()); invalidate(); setOpen(false); }}>加入 ZIP</button> : null}
        <button type="button" className="button-primary" disabled={!result?.artifact || pending} onClick={download}>下载 {result?.artifact?.filename ?? (format === 'xray_json' ? 'xui-xray-client.json' : format === 'base64' ? 'xui-subscription-base64.txt' : 'xui-links.txt')}</button>
      </div>
      {pending ? <Spinner label="正在读取静态链接来源…" /> : null}
      {error ? <ErrorBlock error={error} title="静态导出失败" /> : null}
      {result ? <p role="status">{result.artifact ? `文件已就绪 · ${result.artifact.filename}` : '当前选择没有可下载文件，请核对下方结果。'}</p> : null}
      {format === 'xray_json' && result?.artifact ? <pre className="draft-json" aria-label="Xray 客户端 JSON 预览">{result.artifact.content}</pre> : null}
      {result?.rows.map(row => <article key={row.inbound_id}>
        <ExportRowSummary row={row} />
        <details><summary>来源与观测记录</summary><pre className="draft-json">{stringify({ source: row.source, endpoint: row.endpoint, identity: row.identity, binding: row.binding, center_b: row.center_b, center_a: row.center_a, runtime: row.runtime }, null, 2)}</pre></details>
        {row.reasons.map((reason, i) => <p key={i}>{reason.code}{reason.path ? ` · ${reason.path}` : ''}: {previewReasonMessage(reason.code, reason.message)}</p>)}
        {row.uri ? <pre className="draft-json" aria-label={`URI 预览 ${row.inbound_id}`}>{row.uri}</pre> : null}
      </article>)}
    </section> : null}
  </>;
}

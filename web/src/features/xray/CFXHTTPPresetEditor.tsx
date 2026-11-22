import { useEffect, useMemo, useRef, useState } from 'react';
import { Link } from 'react-router-dom';
import type { ApiClient, ApiError, CFXHTTPPreset, CFXHTTPPresetInput } from '../../api';
import type { CertificateHostname, CertificateProfile } from '../certificates/types';
import { readXHTTPInbounds } from './xhttpFields';
import { readProxyOutbounds } from './outboundProxyFields';
import { appendCFXHTTPPreset } from './cfxhttpPresetFields';

type PresetClient = Pick<ApiClient, 'listCertificateHostnames' | 'listCertificateProfiles' | 'buildCFXHTTPPreset' | 'generateRealityKeyPair'>;
type Fields = Omit<CFXHTTPPresetInput, 'port'> & { port: string };
const emptyFields = (): Fields => ({ hostname_id: '', profile_id: '', inbound_id: '', tag: '', listen: '', port: '',
  default_outbound_id: '', decryption: '', flow: '', path: '', mode: 'auto', alpn: ['h2', 'http/1.1'], min_version: '1.2', max_version: '1.3' });

export function CFXHTTPPresetEditor({ client, nodeId, inboundsText, outboundsText, disabled, onSubmit, onPending }: {
  client: PresetClient; nodeId: string; inboundsText: string; outboundsText: string; disabled: boolean;
  onSubmit: (text: string) => void; onPending: (busy: boolean) => void;
}) {
  const [opened, setOpened] = useState<{ client: PresetClient; nodeId: string; inbounds: string; outbounds: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { inbounds: readXHTTPInbounds(inboundsText), outbounds: readProxyOutbounds(outboundsText), error: null }; }
    catch (cause) { return { inbounds: [], outbounds: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [inboundsText, outboundsText]);
  useEffect(() => { setOpened(null); }, [client, nodeId, inboundsText, outboundsText, disabled]);
  const current = opened && !disabled && opened.client === client && opened.nodeId === nodeId &&
    opened.inbounds === inboundsText && opened.outbounds === outboundsText && !inputs.error;
  return <section className="inbound-xhttp" aria-label="Cloudflare XHTTP 预设编辑器">
    <h3>Cloudflare XHTTP 预设</h3>
    <p className="muted">选择已保存的主机名和对应证书配置，生成 VLESS Encryption + XHTTP + TLS 入站，再添加至本地草稿并保存。</p>
    <p className="muted">请先在证书页设置 Cloudflare 地址与代理，再签发并安装所选证书。保存入站后，在客户端页关联已有身份并保存绑定。返回此处编译，再到部署页手动下发，并单独核实 DNS 和 Cloudflare 连通性。</p>
    <Link className="link-button" to="/certificates">打开证书管理</Link>
    {inputs.error ? <p role="alert" className="draft-edit-error">无法添加预设： {inputs.error} 已保留原始 JSON。</p> : null}
    <button type="button" disabled={disabled || !!inputs.error || !!current}
      onClick={() => setOpened({ client, nodeId, inbounds: inboundsText, outbounds: outboundsText })}>准备 Cloudflare XHTTP 入站</button>
    {current ? <PresetForm client={client} nodeId={nodeId} ids={inputs.inbounds.map((row) => row.id)} outbounds={inputs.outbounds}
      onPending={onPending} onCancel={() => setOpened(null)} onSubmit={(preset) => {
        const text = appendCFXHTTPPreset(inboundsText, preset);
        setOpened(null); onSubmit(text);
      }} /> : null}
  </section>;
}

function PresetForm({ client, nodeId, ids, outbounds, onPending, onCancel, onSubmit }: {
  client: PresetClient; nodeId: string; ids: string[]; outbounds: Array<{ id: string; tag: string; protocol: string }>;
  onPending: (busy: boolean) => void; onCancel: () => void; onSubmit: (preset: CFXHTTPPreset) => void;
}) {
  const [fields, setFields] = useState(emptyFields);
  const [sources, setSources] = useState<{ hostnames: CertificateHostname[]; profiles: CertificateProfile[] } | null>(null);
  const [sourceError, setSourceError] = useState<ApiError | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [prepared, setPrepared] = useState<CFXHTTPPreset | null>(null);
  const [pending, setPending] = useState(false);
  const request = useRef<AbortController | null>(null);
  function invalidate() {
    const previous = request.current;
    request.current = null;
    previous?.abort();
    setPending(false); onPending(false); setPrepared(null); setError(null);
  }
  useEffect(() => {
    let active = true;
    Promise.all([client.listCertificateHostnames(nodeId), client.listCertificateProfiles(nodeId)]).then(([hostnames, profiles]) => {
      if (!active) return;
      if (!hostnames.ok) setSourceError(hostnames.error);
      else if (!profiles.ok) setSourceError(profiles.error);
      else setSources({ hostnames: hostnames.value.filter((h) => h.node_id === nodeId), profiles: profiles.value.filter((p) => p.node_id === nodeId) });
    });
    return () => {
      active = false;
      const previous = request.current;
      request.current = null;
      previous?.abort(); onPending(false);
    };
  }, [client, nodeId, onPending]);
  const hostname = sources?.hostnames.find((h) => h.id === fields.hostname_id);
  const profiles = sources?.profiles.filter((p) => p.hostname_id === hostname?.id) ?? [];
  const profile = profiles.find((p) => p.id === fields.profile_id);
  const duplicate = ids.includes(fields.inbound_id);
  const valid = !!hostname && !!profile && !duplicate &&
    [fields.inbound_id, fields.tag, fields.path, fields.decryption].every((v) => v.trim() !== '') && fields.decryption !== 'none' &&
    /^\d+$/.test(fields.port) && Number(fields.port) >= 1 && Number(fields.port) <= 65535;
  function change<K extends keyof Fields>(name: K, value: Fields[K]) {
    invalidate();
    setFields((current) => ({ ...current, [name]: value, ...(name === 'hostname_id' ? { profile_id: '' } : {}) }));
  }
  async function run(kind: 'build' | 'generate') {
    if (request.current || (kind === 'build' && !valid)) return;
    const controller = new AbortController();
    request.current = controller; setPrepared(null); setError(null); setPending(true); onPending(true);
    if (kind === 'generate') {
      const result = await client.generateRealityKeyPair(controller.signal);
      if (request.current !== controller) return;
      if (result.ok) {
        // Same provider and official X25519/native/600s profile as the original Basic editor.
        setFields((current) => ({ ...current, decryption: `mlkem768x25519plus.native.600s.${result.value.private_key}` }));
      } else setError(result.error);
    } else {
      const result = await client.buildCFXHTTPPreset(nodeId, { ...fields, port: Number(fields.port) }, controller.signal);
      if (request.current !== controller) return;
      if (result.ok) setPrepared(result.value);
      else setError(result.error);
    }
    request.current = null; setPending(false); onPending(false);
  }
  const showError = (e: ApiError) => <p role="alert" className="draft-edit-error">{e.message}{e.code ? ` · ${e.code}` : ''}
    {e.requestId ? ` · 请求 ID： ${e.requestId}` : ''}</p>;
  return <div role="dialog" aria-label="准备 Cloudflare XHTTP 入站" className="inbound-xhttp-form">
    {!sources && !sourceError ? <p role="status">正在读取已保存的主机名与证书配置…</p> : null}
    {sourceError ? showError(sourceError) : null}
    <label>已保存的主机名<select aria-label="Cloudflare XHTTP 主机名" value={fields.hostname_id} disabled={!sources}
      onChange={(e) => change('hostname_id', e.target.value)}>
      <option value="">请选择已保存的主机名</option>
      {sources?.hostnames.map((h) => <option key={h.id} value={h.id}>{h.fqdn} · {h.id}</option>)}
    </select></label>
    <label>证书配置<select aria-label="Cloudflare XHTTP 证书配置" value={fields.profile_id} disabled={!hostname}
      onChange={(e) => change('profile_id', e.target.value)}>
      <option value="">请选择匹配的证书配置</option>
      {profiles.map((p) => <option key={p.id} value={p.id}>{p.name} · {p.id}</option>)}
    </select></label>
    {hostname && profiles.length === 0 ? <p>暂无匹配配置，请先在证书页创建。</p> : null}
    {profile ? <dl className="kv"><dt>主机名</dt><dd>{hostname?.fqdn}</dd><dt>证书配置</dt><dd>{profile.name} · {profile.id}</dd>
      <dt>证书文件</dt><dd>{profile.certificate_path}</dd><dt>私钥文件</dt><dd>{profile.private_key_path}</dd></dl> : null}
    {(['inbound_id', 'tag', 'listen', 'port', 'decryption', 'flow', 'path', 'min_version', 'max_version'] as const).map((name) => <label key={name}>{name}
      <input aria-label={`Cloudflare XHTTP ${name}`} value={fields[name]} type={name === 'decryption' ? 'password' : 'text'}
        autoComplete="off" spellCheck={false} onChange={(e) => change(name, e.target.value)} /></label>)}
    <label>默认出站<select aria-label="Cloudflare XHTTP 默认出站" value={fields.default_outbound_id}
      onChange={(e) => change('default_outbound_id', e.target.value)}>
      <option value="">未指定默认映射</option>
      {outbounds.map((o, i) => <option key={i} value={o.id}>{o.id} · {o.tag} · {o.protocol}</option>)}
    </select></label>
    <label>模式<select aria-label="Cloudflare XHTTP 模式" value={fields.mode} onChange={(e) => change('mode', e.target.value as Fields['mode'])}>
      {['auto', 'packet-up', 'stream-up', 'stream-one'].map((mode) => <option key={mode} value={mode}>{mode}</option>)}
    </select></label>
    <label>ALPN（每行一项）<textarea aria-label="Cloudflare XHTTP ALPN" value={fields.alpn.join('\n')}
      onChange={(e) => change('alpn', e.target.value === '' ? [] : e.target.value.split('\n'))} /></label>
    <p className="muted">可调整建议的 ALPN h2/http/1.1 及 TLS 1.2/1.3。主机名取自已保存记录。证书路径仅复制一次，日后修改证书配置不会更新草稿。客户端对外地址和 SNI 需单独设置。</p>
    {duplicate ? <p role="alert">本地草稿中已有此入站 ID。</p> : null}
    <button type="button" disabled={pending} onClick={() => run('generate')}>为 Cloudflare XHTTP 生成 X25519 VLESS Encryption 密钥</button>
    <p className="muted">使用既有密钥生成服务，参数为 X25519、native、600 秒服务端会话和默认填充。添加前私密值仅在本次编辑中保留，不保存成对的公开值。</p>
    <button type="button" disabled={pending || !valid} onClick={() => run('build')}>生成 Cloudflare XHTTP 预设</button>
    {pending ? <p role="status">正在准备 Cloudflare XHTTP 预设…</p> : null}
    {error ? showError(error) : null}
    {prepared ? <section aria-label="Cloudflare XHTTP 预设预览">
      <p role="status">生成来源 {prepared.fqdn} · 证书配置 {prepared.profile_id}。可以添加到草稿，尚未保存或应用。</p>
      <dl className="kv"><dt>入站 ID</dt><dd>{fields.inbound_id}</dd><dt>标签</dt><dd>{fields.tag}</dd>
        <dt>监听地址 / 端口</dt><dd>{fields.listen || '内核默认值'} / {fields.port}</dd><dt>XHTTP 路径 / 模式</dt><dd>{fields.path} / {fields.mode}</dd>
        <dt>TLS ALPN / 版本</dt><dd>{fields.alpn.join(', ')} / {fields.min_version}–{fields.max_version}</dd></dl>
      <p className="muted">加密值已隐藏。生成预设不会测试证书安装或连通性。映射错误以编译器和内核报告为准。</p>
      <button type="button" onClick={() => { invalidate(); onSubmit(prepared); }}>将 Cloudflare XHTTP 加入本地草稿</button>
    </section> : null}
    <button type="button" onClick={() => { invalidate(); onCancel(); }}>取消准备 Cloudflare XHTTP 预设</button>
  </div>;
}

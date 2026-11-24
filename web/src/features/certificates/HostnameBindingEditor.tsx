import { useEffect, useRef, useState } from 'react';
import { stringify } from 'lossless-json';
import type { ApiClient, ApiError, DraftInbound, NodeDraft } from '../../api';
import { ErrorBlock, Spinner } from '../../components';
import type { CertificateHostname, CertificateProfile } from './types';

function legalTLS(inbound: DraftInbound) {
  const t = inbound.transport;
  return inbound.security.Kind === 'tls' && inbound.security.TLS !== null &&
    (inbound.protocol === 'vless' && ['raw', 'xhttp', 'ws', 'grpc'].includes(t.Kind) ||
      inbound.protocol === 'hysteria2' && t.Kind === 'hysteria' && Number(t.Hysteria?.Version) === 2);
}

export function HostnameBindingEditor({ client, nodeId, hostnames, profiles, requestPending, onRequestPending }: {
  client: ApiClient; nodeId: string; hostnames: CertificateHostname[]; profiles: CertificateProfile[];
  requestPending: boolean; onRequestPending: (pending: boolean) => void;
}) {
  const [draft, setDraft] = useState<NodeDraft | null>(null);
  const [inboundId, setInboundId] = useState('');
  const [hostnameId, setHostnameId] = useState('');
  const [profileId, setProfileId] = useState('');
  const [certificateIndex, setCertificateIndex] = useState('');
  const [confirm, setConfirm] = useState(false);
  const [reading, setReading] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const [notice, setNotice] = useState('');
  const generation = useRef(0);
  useEffect(() => {
    generation.current++; setDraft(null); setInboundId(''); setHostnameId(''); setProfileId(''); setCertificateIndex(''); setConfirm(false); setReading(false); setError(null); setNotice('');
    return () => { generation.current++; };
  }, [client, nodeId, hostnames, profiles]);
  function invalidate() { generation.current++; setConfirm(false); setNotice(''); setError(null); }
  async function read() {
    invalidate(); const token = generation.current; setReading(true); setDraft(null); setInboundId(''); setCertificateIndex('');
    const response = await client.getDraft(nodeId);
    if (token !== generation.current) return;
    if (response.ok) setDraft(response.value.draft); else setError(response.error);
    setReading(false);
  }
  const inbounds = draft?.document.inbounds ?? [];
  const inbound = inbounds.find(i => i.id === inboundId);
  const hostname = hostnames.find(h => h.id === hostnameId && h.node_id === nodeId);
  const profile = profiles.find(p => p.id === profileId && p.node_id === nodeId && p.hostname_id === hostnameId);
  const certificates = inbound?.security.TLS?.Certificates ?? [];
  const index = certificateIndex === '' ? -1 : Number(certificateIndex);
  const selected = certificates[index];
  const ready = inbound && legalTLS(inbound) && hostname && profile && index >= 0 && index <= certificates.length &&
    (!selected || !selected.usage || selected.usage === 'encipherment');
  async function save() {
    if (!ready || requestPending) return;
    const token = ++generation.current; onRequestPending(true); setError(null);
    try {
      const response = await client.bindHostnameToInbound(nodeId, inboundId, { hostname_id: hostnameId, profile_id: profileId, certificate_index: index });
      if (token !== generation.current) return;
      if (response.ok) { setDraft(response.value); setConfirm(false); setNotice('主机名绑定已保存到中心。请另行编译并下发。'); }
      else setError(response.error);
    } finally { onRequestPending(false); }
  }
  return <section className="panel" aria-label="主机名绑定">
    <h2>为已有 TLS 入站绑定主机名</h2>
    <p>选择已保存的主机名、匹配的证书配置及服务端证书位置。保存时使用配置中的文件路径，签发和应用配置需另行操作。</p>
    <fieldset disabled={requestPending || reading}>
      <button type="button" disabled={!nodeId} onClick={() => void read()}>读取已保存的 TLS 目标</button>
      <label>已有 TLS 入站<select aria-label="绑定入站" value={inboundId} onChange={e => { invalidate(); setInboundId(e.target.value); setCertificateIndex(''); }}>
        <option value="">请选择已有 TLS 入站</option>{inbounds.filter(legalTLS).map(i => <option key={i.id} value={i.id}>{i.tag || '（标签为空）'} ({i.id})</option>)}
      </select></label>
      <label>绑定主机名<select aria-label="绑定主机名" value={hostnameId} onChange={e => { invalidate(); setHostnameId(e.target.value); setProfileId(''); }}>
        <option value="">请选择已保存的主机名</option>{hostnames.filter(h => h.node_id === nodeId).map(h => <option key={h.id} value={h.id}>{h.fqdn}</option>)}
      </select></label>
      <label>绑定证书配置<select aria-label="绑定配置" value={profileId} onChange={e => { invalidate(); setProfileId(e.target.value); }}>
        <option value="">请选择匹配的已保存配置</option>{profiles.filter(p => p.node_id === nodeId && p.hostname_id === hostnameId).map(p => <option key={p.id} value={p.id}>{p.name}</option>)}
      </select></label>
      <label>服务端证书位置<select aria-label="绑定证书位置" value={certificateIndex} onChange={e => { invalidate(); setCertificateIndex(e.target.value); }}>
        <option value="">请选择证书位置</option>{certificates.map((c, i) => <option key={i} value={i} disabled={!!c.usage && c.usage !== 'encipherment'}>{i}: {c.certificateFile || '（无文件）'} · {c.usage || 'server'}</option>)}
        {inbound && <option value={certificates.length}>追加服务端证书</option>}
      </select></label>
      <button type="button" disabled={!ready} onClick={() => setConfirm(true)}>预览主机名绑定</button>
      {confirm && ready && <section role="dialog" aria-label="确认主机名绑定">
        <h3>确认主机名绑定</h3>
        <p>节点 {nodeId} · 入站 {inboundId} · 配置 {profile.name} · 证书 {selected ? index : 'append'}</p>
        <dl><dt>对外地址</dt><dd>{inbound.advertised_address || '(unset)'} → {hostname.fqdn}</dd>
          <dt>客户端 SNI</dt><dd>{inbound.security.TLS?.ServerName || '(unset)'} → {hostname.fqdn}</dd>
          <dt>证书文件</dt><dd>{selected?.certificateFile || '（新条目）'} → {profile.certificate_path}</dd>
          <dt>私钥文件</dt><dd>{selected?.keyFile || '（新条目）'} → {profile.private_key_path}</dd></dl>
        <button type="button" onClick={() => void save()}>保存主机名绑定</button>
        <button type="button" onClick={() => { invalidate(); }}>取消主机名绑定</button>
      </section>}
    </fieldset>
    {(reading || requestPending) && <Spinner label={reading ? '正在读取已保存的 TLS 目标' : '正在保存主机名绑定'} />}
    {error && <ErrorBlock error={error} title="主机名绑定失败" />}
    {notice && <p role="status">{notice}</p>}
    {inbound && <details><summary>已保存的入站配置</summary><pre aria-label="已绑定的入站">{stringify(inbound, null, 2)}</pre></details>}
  </section>;
}

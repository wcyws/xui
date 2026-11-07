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
      if (response.ok) { setDraft(response.value); setConfirm(false); setNotice('Hostname binding saved in the center. Compile and Push remain explicit actions.'); }
      else setError(response.error);
    } finally { onRequestPending(false); }
  }
  return <section className="panel" aria-label="Hostname binding">
    <h2>Bind hostname to existing TLS inbound</h2>
    <p>Select a saved hostname, its saved certificate profile and the server certificate position. Saving uses the profile file paths; issuance and applying the configuration are separate actions.</p>
    <fieldset disabled={requestPending || reading}>
      <button type="button" disabled={!nodeId} onClick={() => void read()}>Read saved TLS targets</button>
      <label>Existing TLS inbound<select aria-label="Binding inbound" value={inboundId} onChange={e => { invalidate(); setInboundId(e.target.value); setCertificateIndex(''); }}>
        <option value="">Choose an existing TLS inbound</option>{inbounds.filter(legalTLS).map(i => <option key={i.id} value={i.id}>{i.tag || '(empty tag)'} ({i.id})</option>)}
      </select></label>
      <label>Binding hostname<select aria-label="Binding hostname" value={hostnameId} onChange={e => { invalidate(); setHostnameId(e.target.value); setProfileId(''); }}>
        <option value="">Choose a saved hostname</option>{hostnames.filter(h => h.node_id === nodeId).map(h => <option key={h.id} value={h.id}>{h.fqdn}</option>)}
      </select></label>
      <label>Binding certificate profile<select aria-label="Binding profile" value={profileId} onChange={e => { invalidate(); setProfileId(e.target.value); }}>
        <option value="">Choose a matching saved profile</option>{profiles.filter(p => p.node_id === nodeId && p.hostname_id === hostnameId).map(p => <option key={p.id} value={p.id}>{p.name}</option>)}
      </select></label>
      <label>Server certificate position<select aria-label="Binding certificate position" value={certificateIndex} onChange={e => { invalidate(); setCertificateIndex(e.target.value); }}>
        <option value="">Choose a certificate position</option>{certificates.map((c, i) => <option key={i} value={i} disabled={!!c.usage && c.usage !== 'encipherment'}>{i}: {c.certificateFile || '(no file)'} · {c.usage || 'server'}</option>)}
        {inbound && <option value={certificates.length}>Append server certificate</option>}
      </select></label>
      <button type="button" disabled={!ready} onClick={() => setConfirm(true)}>Preview hostname binding</button>
      {confirm && ready && <section role="dialog" aria-label="Confirm hostname binding">
        <h3>Confirm hostname binding</h3>
        <p>Node {nodeId} · inbound {inboundId} · profile {profile.name} · certificate {selected ? index : 'append'}</p>
        <dl><dt>Public address</dt><dd>{inbound.advertised_address || '(unset)'} → {hostname.fqdn}</dd>
          <dt>Client SNI</dt><dd>{inbound.security.TLS?.ServerName || '(unset)'} → {hostname.fqdn}</dd>
          <dt>Certificate file</dt><dd>{selected?.certificateFile || '(new entry)'} → {profile.certificate_path}</dd>
          <dt>Private key file</dt><dd>{selected?.keyFile || '(new entry)'} → {profile.private_key_path}</dd></dl>
        <button type="button" onClick={() => void save()}>Save hostname binding</button>
        <button type="button" onClick={() => { invalidate(); }}>Cancel hostname binding</button>
      </section>}
    </fieldset>
    {(reading || requestPending) && <Spinner label={reading ? 'Reading saved TLS targets' : 'Saving hostname binding'} />}
    {error && <ErrorBlock error={error} title="Hostname binding failed" />}
    {notice && <p role="status">{notice}</p>}
    {inbound && <details><summary>Saved inbound configuration</summary><pre aria-label="Saved binding inbound">{stringify(inbound, null, 2)}</pre></details>}
  </section>;
}

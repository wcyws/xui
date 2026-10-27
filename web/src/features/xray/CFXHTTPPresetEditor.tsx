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
  return <section className="inbound-xhttp" aria-label="CF XHTTP preset editor">
    <h3>Cloudflare XHTTP preset</h3>
    <p className="muted">Select a saved hostname and explicitly choose its certificate Profile. Build a VLESS Encryption + XHTTP + TLS inbound, then Add locally and Save Draft.</p>
    <p className="muted">In Certificates, explicitly configure the Cloudflare address and proxy, then issue and install the selected Profile. After saving this inbound, associate an existing identity in Clients and save its Binding. Return here to Compile, use explicit Push in Deployments, and separately check DNS and Cloudflare connectivity.</p>
    <Link className="link-button" to="/certificates">Open Certificates</Link>
    {inputs.error ? <p role="alert" className="draft-edit-error">Cannot add preset: {inputs.error} Original JSON is kept.</p> : null}
    <button type="button" disabled={disabled || !!inputs.error || !!current}
      onClick={() => setOpened({ client, nodeId, inbounds: inboundsText, outbounds: outboundsText })}>Prepare CF XHTTP inbound</button>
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
    {e.requestId ? ` · request_id: ${e.requestId}` : ''}</p>;
  return <div role="dialog" aria-label="Prepare CF XHTTP inbound" className="inbound-xhttp-form">
    {!sources && !sourceError ? <p role="status">Reading saved hostname and Profile sources…</p> : null}
    {sourceError ? showError(sourceError) : null}
    <label>Saved hostname<select aria-label="CF XHTTP hostname" value={fields.hostname_id} disabled={!sources}
      onChange={(e) => change('hostname_id', e.target.value)}>
      <option value="">Select a saved hostname</option>
      {sources?.hostnames.map((h) => <option key={h.id} value={h.id}>{h.fqdn} · {h.id}</option>)}
    </select></label>
    <label>Certificate Profile<select aria-label="CF XHTTP Profile" value={fields.profile_id} disabled={!hostname}
      onChange={(e) => change('profile_id', e.target.value)}>
      <option value="">Explicitly select a matching Profile</option>
      {profiles.map((p) => <option key={p.id} value={p.id}>{p.name} · {p.id}</option>)}
    </select></label>
    {hostname && profiles.length === 0 ? <p>No saved matching Profile. Create one in Certificates.</p> : null}
    {profile ? <dl className="kv"><dt>Hostname</dt><dd>{hostname?.fqdn}</dd><dt>Profile</dt><dd>{profile.name} · {profile.id}</dd>
      <dt>Certificate file</dt><dd>{profile.certificate_path}</dd><dt>Private key file</dt><dd>{profile.private_key_path}</dd></dl> : null}
    {(['inbound_id', 'tag', 'listen', 'port', 'decryption', 'flow', 'path', 'min_version', 'max_version'] as const).map((name) => <label key={name}>{name}
      <input aria-label={`CF XHTTP ${name}`} value={fields[name]} type={name === 'decryption' ? 'password' : 'text'}
        autoComplete="off" spellCheck={false} onChange={(e) => change(name, e.target.value)} /></label>)}
    <label>Default outbound<select aria-label="CF XHTTP default outbound" value={fields.default_outbound_id}
      onChange={(e) => change('default_outbound_id', e.target.value)}>
      <option value="">No explicit default mapping</option>
      {outbounds.map((o, i) => <option key={i} value={o.id}>{o.id} · {o.tag} · {o.protocol}</option>)}
    </select></label>
    <label>Mode<select aria-label="CF XHTTP mode" value={fields.mode} onChange={(e) => change('mode', e.target.value as Fields['mode'])}>
      {['auto', 'packet-up', 'stream-up', 'stream-one'].map((mode) => <option key={mode} value={mode}>{mode}</option>)}
    </select></label>
    <label>ALPN (one entry per line)<textarea aria-label="CF XHTTP ALPN" value={fields.alpn.join('\n')}
      onChange={(e) => change('alpn', e.target.value === '' ? [] : e.target.value.split('\n'))} /></label>
    <p className="muted">ALPN h2/http/1.1 and TLS 1.2/1.3 are editable suggestions. Host comes from the saved hostname. Certificate paths are copied once; later Profile edits do not update the Draft. Client advertised address and SNI remain explicit client configuration.</p>
    {duplicate ? <p role="alert">Inbound ID already exists in the local Draft.</p> : null}
    <button type="button" disabled={pending} onClick={() => run('generate')}>Generate CF XHTTP X25519 VLESS Encryption</button>
    <p className="muted">Uses the original keypair provider: X25519, native, 600s server session parameter and default padding. The private value stays in this preparation until Add; no public twin is saved.</p>
    <button type="button" disabled={pending || !valid} onClick={() => run('build')}>Build CF XHTTP preset</button>
    {pending ? <p role="status">Preparing CF XHTTP preset…</p> : null}
    {error ? showError(error) : null}
    {prepared ? <section aria-label="CF XHTTP preset preview">
      <p role="status">Built from {prepared.fqdn} · Profile {prepared.profile_id}. Ready to Add; not saved or applied.</p>
      <dl className="kv"><dt>Inbound ID</dt><dd>{fields.inbound_id}</dd><dt>Tag</dt><dd>{fields.tag}</dd>
        <dt>Listen / port</dt><dd>{fields.listen || 'Core default'} / {fields.port}</dd><dt>XHTTP Path / Mode</dt><dd>{fields.path} / {fields.mode}</dd>
        <dt>TLS ALPN / versions</dt><dd>{fields.alpn.join(', ')} / {fields.min_version}–{fields.max_version}</dd></dl>
      <p className="muted">Encryption value is hidden. Build does not test certificate installation or connectivity. Compiler and Core report mapping errors separately.</p>
      <button type="button" onClick={() => { invalidate(); onSubmit(prepared); }}>Add CF XHTTP to local Draft</button>
    </section> : null}
    <button type="button" onClick={() => { invalidate(); onCancel(); }}>Cancel CF XHTTP preparation</button>
  </div>;
}

import { useEffect, useMemo, useState } from 'react';
import { readXHTTPInbounds } from './xhttpFields';
import { appendInbound, type InboundCreation, type VLESSSecurity, type VLESSTransport } from './inboundCreateFields';

function CreateForm({ onCancel, onSubmit }: { onCancel: () => void; onSubmit: (input: InboundCreation) => void }) {
  const [protocol, setProtocol] = useState<'vless' | 'hysteria2' | ''>('');
  const [tag, setTag] = useState('');
  const [port, setPort] = useState('');
  const [transport, setTransport] = useState<VLESSTransport | ''>('');
  const [security, setSecurity] = useState<VLESSSecurity | ''>('');
  const [decryption, setDecryption] = useState('');
  const [flow, setFlow] = useState('');
  const portValid = /^\d+$/.test(port) && Number(port) >= 1 && Number(port) <= 65535;
  const incompatible = transport === 'ws' && security === 'reality';
  const valid = protocol !== '' && tag !== '' && portValid &&
    (protocol === 'hysteria2' || (transport !== '' && security !== '' && decryption !== '' && !incompatible));
  return <div role="dialog" aria-label="Add inbound" className="inbound-xhttp-form">
    <label>Protocol<select aria-label="New inbound protocol" value={protocol}
      onChange={(event) => setProtocol(event.target.value as typeof protocol)}>
      <option value="">Select a protocol</option><option value="vless">VLESS</option><option value="hysteria2">Hysteria2</option>
    </select></label>
    <label>Tag<input aria-label="New inbound tag" value={tag} onChange={(event) => setTag(event.target.value)} /></label>
    <label>Port<input aria-label="New inbound port" inputMode="numeric" value={port} onChange={(event) => setPort(event.target.value)} /></label>
    {port !== '' && !portValid ? <p role="alert" className="draft-edit-error">Port must be an integer from 1 to 65535.</p> : null}
    {protocol === 'vless' ? <>
      <label>Transport<select aria-label="New inbound transport" value={transport}
        onChange={(event) => setTransport(event.target.value as typeof transport)}>
        <option value="">Select a transport</option><option value="raw">RAW</option><option value="xhttp">XHTTP</option>
        <option value="ws">WebSocket</option><option value="grpc">gRPC</option>
      </select></label>
      <label>Security<select aria-label="New inbound security" value={security}
        onChange={(event) => setSecurity(event.target.value as typeof security)}>
        <option value="">Select security</option><option value="none">None</option><option value="tls">TLS</option><option value="reality">REALITY</option>
      </select></label>
      {incompatible ? <p role="alert" className="draft-edit-error">WebSocket cannot use REALITY. Choose another transport or security.</p> : null}
      <label>VLESS decryption<input aria-label="New inbound decryption" value={decryption} onChange={(event) => setDecryption(event.target.value)} /></label>
      <p className="muted">Enter the protocol decryption value, for example none. This is separate from security and Client identity.</p>
      <label>VLESS flow (optional)<input aria-label="New inbound flow" value={flow} onChange={(event) => setFlow(event.target.value)} /></label>
      <p className="muted">Empty flow is omitted. The current Core supports xtls-rprx-vision; Compile does not establish network compatibility.</p>
    </> : protocol === 'hysteria2' ? <p>Hysteria2 version 2 · Hysteria transport version 2 · TLS security (fixed).</p> : null}
    <div className="draft-actions">
      <button type="button" disabled={!valid} onClick={() => {
        if (!valid) return;
        if (protocol === 'hysteria2') onSubmit({ protocol, tag, port: Number(port) });
        else if (transport !== '' && security !== '') onSubmit({ protocol, tag, port: Number(port), transport, security, decryption, flow });
      }}>Add inbound to local Draft</button>
      <button type="button" onClick={onCancel}>Cancel inbound creation</button>
    </div>
  </div>;
}

export function InboundCreateEditor({ inboundsText, disabled, onSubmit }: {
  inboundsText: string; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [opened, setOpened] = useState<string | null>(null);
  const error = useMemo(() => {
    try { readXHTTPInbounds(inboundsText); return null; }
    catch (cause) { return cause instanceof Error ? cause.message : String(cause); }
  }, [inboundsText]);
  useEffect(() => { setOpened(null); }, [inboundsText, disabled]);
  return <section className="inbound-xhttp" aria-label="Inbound creation">
    <h3>Add inbound</h3>
    <p className="muted">Add locally, unsaved. Complete the new inbound in the existing basic, transport, security and advanced forms, then Save Draft separately. Set listen and any default outbound in the basic form. After saving, associate an existing Global Client with this node and new inbound in Clients, save its Binding, then return here to Compile. Explicit Push applies saved state.</p>
    {error ? <p role="alert" className="draft-edit-error">Cannot add inbound: {error} Original JSON is kept.</p> : null}
    <button type="button" disabled={disabled || !!error} onClick={() => setOpened(inboundsText)}>Add inbound</button>
    {opened !== null && opened === inboundsText && !disabled && !error ? <CreateForm onCancel={() => setOpened(null)}
      onSubmit={(input) => { onSubmit(appendInbound(inboundsText, input)); setOpened(null); }} /> : null}
  </section>;
}

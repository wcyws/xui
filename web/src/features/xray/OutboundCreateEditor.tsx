import { useEffect, useMemo, useState } from 'react';
import { readProxyOutbounds } from './outboundProxyFields';
import { appendOutbound, outboundCreateProtocols, type OutboundCreateProtocol } from './outboundCreateFields';
import { outboundTransportArms, type OutboundCombination } from './outboundBasicFields';

function CreateForm({ onCancel, onSubmit }: {
  onCancel: () => void; onSubmit: (protocol: OutboundCreateProtocol, tag: string, combination?: OutboundCombination) => void;
}) {
  const [protocol, setProtocol] = useState<OutboundCreateProtocol | ''>('');
  const [tag, setTag] = useState('');
  const [transport, setTransport] = useState<OutboundCombination['transport'] | ''>('');
  const [security, setSecurity] = useState<OutboundCombination['security'] | ''>('');
  const vless = protocol === 'vless';
  const incompatible = vless && transport === 'ws' && security === 'reality';
  return <div role="dialog" aria-label="Add outbound" className="inbound-xhttp-form">
    <label>Protocol<select aria-label="New outbound protocol" value={protocol}
      onChange={(event) => setProtocol(event.target.value as OutboundCreateProtocol | '')}>
      <option value="">Select a protocol</option>
      {outboundCreateProtocols.map(({ value, label }) => <option key={value} value={value}>{label}</option>)}
    </select></label>
    <label>Tag<input aria-label="New outbound tag" value={tag} onChange={(event) => setTag(event.target.value)} /></label>
    {vless ? <>
      <label>Transport<select aria-label="New VLESS transport" value={transport}
        onChange={(event) => setTransport(event.target.value as typeof transport)}>
        <option value="">Select a transport</option>
        {Object.entries(outboundTransportArms).map(([value, label]) => <option key={value} value={value}>{label}</option>)}
      </select></label>
      <label>Security<select aria-label="New VLESS security" value={security}
        onChange={(event) => setSecurity(event.target.value as typeof security)}>
        <option value="">Select security</option>
        <option value="none">None</option><option value="tls">TLS</option><option value="reality">REALITY</option>
      </select></label>
      <p className="muted">Ordinary remote upstream, unsaved. Complete connection and matching parameters in the existing forms before Compile. Enter the remote authentication id yourself; it is separate from the local outbound ID, inbound client identity and internal relay credentials.</p>
      {incompatible ? <p role="alert" className="draft-edit-error">WebSocket + REALITY is incompatible. Explicitly change transport or security.</p> : null}
    </> : null}
    <div className="draft-actions">
      <button type="button" disabled={protocol === '' || tag === '' || (vless && (transport === '' || security === '' || incompatible))}
        onClick={() => { if (protocol !== '') onSubmit(protocol, tag,
          vless && transport !== '' && security !== '' ? { transport, security } : undefined); }}>Add outbound to local Draft</button>
      <button type="button" onClick={onCancel}>Cancel outbound creation</button>
    </div>
  </div>;
}

export function OutboundCreateEditor({ outboundsText, disabled, onSubmit }: {
  outboundsText: string; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [opened, setOpened] = useState<string | null>(null);
  const error = useMemo(() => {
    try { readProxyOutbounds(outboundsText); return null; }
    catch (cause) { return cause instanceof Error ? cause.message : String(cause); }
  }, [outboundsText]);
  useEffect(() => { setOpened(null); }, [outboundsText, disabled]);
  return <section className="inbound-xhttp" aria-label="Outbound creation">
    <h3>Add outbound</h3>
    <p className="muted">Add locally, unsaved. Select the new outbound in the existing forms to complete its protocol fields, then Save Draft. Adding does not change inbound routes. Compile previews saved values; explicit Push applies them.</p>
    {error ? <p role="alert" className="draft-edit-error">Cannot add outbound: {error} Original JSON is kept.</p> : null}
    <button type="button" disabled={disabled || !!error} onClick={() => setOpened(outboundsText)}>Add outbound</button>
    {opened !== null && opened === outboundsText && !disabled && !error ? <CreateForm onCancel={() => setOpened(null)}
      onSubmit={(protocol, tag, combination) => { onSubmit(appendOutbound(outboundsText, protocol, tag, combination)); setOpened(null); }} /> : null}
  </section>;
}

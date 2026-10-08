import { useEffect, useMemo, useState } from 'react';
import { readXHTTPInbounds, type XHTTPInbound } from './xhttpFields';
import { copyInbound, isInboundCopySource } from './inboundCopyFields';

function CopyForm({ rows, onCancel, onSubmit }: {
  rows: XHTTPInbound[]; onCancel: () => void; onSubmit: (index: number, tag: string, port: number) => void;
}) {
  const [selected, setSelected] = useState('');
  const [tag, setTag] = useState('');
  const [port, setPort] = useState('');
  const portValid = /^\d+$/.test(port) && Number(port) >= 1 && Number(port) <= 65535;
  return <div role="dialog" aria-label="Copy inbound" className="inbound-xhttp-form">
    <label>Source<select aria-label="Local inbound copy source" value={selected}
      onChange={(event) => setSelected(event.target.value)}>
      <option value="">Select an existing source</option>
      {rows.map((row, index) => isInboundCopySource(row)
        ? <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option> : null)}
    </select></label>
    <label>New tag<input aria-label="Copied inbound tag" value={tag} onChange={(event) => setTag(event.target.value)} /></label>
    <label>New port<input aria-label="Copied inbound port" inputMode="numeric" value={port} onChange={(event) => setPort(event.target.value)} /></label>
    {port !== '' && !portValid ? <p role="alert" className="draft-edit-error">Port must be an integer from 1 to 65535.</p> : null}
    <div className="draft-actions">
      <button type="button" disabled={selected === '' || tag === '' || !portValid}
        onClick={() => onSubmit(Number(selected), tag, Number(port))}>Copy inbound to local Draft</button>
      <button type="button" onClick={onCancel}>Cancel inbound copy</button>
    </div>
  </div>;
}

export function InboundCopyEditor({ inboundsText, disabled, onSubmit }: {
  inboundsText: string; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [opened, setOpened] = useState<string | null>(null);
  const result = useMemo(() => {
    try { return { rows: readXHTTPInbounds(inboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [inboundsText]);
  useEffect(() => { setOpened(null); }, [inboundsText, disabled]);
  return <section className="inbound-xhttp" aria-label="Inbound copy">
    <h3>Copy inbound</h3>
    <p className="muted">Current node configuration copy, unsaved; reuses source connection and security settings. Edit the independent copy in the existing forms, then Save Draft separately. In Clients, explicitly associate an existing Global Client with the saved inbound and save its Binding before returning to Compile. Copying does not copy users or change default routes. Explicit Push applies saved state.</p>
    {result.error ? <p role="alert" className="draft-edit-error">Cannot copy inbound: {result.error} Original JSON is kept.</p> : null}
    <button type="button" disabled={disabled || !!result.error || !result.rows.some(isInboundCopySource)}
      onClick={() => setOpened(inboundsText)}>Copy inbound</button>
    {opened !== null && opened === inboundsText && !disabled && !result.error
      ? <CopyForm rows={result.rows} onCancel={() => setOpened(null)}
        onSubmit={(index, tag, port) => { onSubmit(copyInbound(inboundsText, index, tag, port)); setOpened(null); }} /> : null}
  </section>;
}

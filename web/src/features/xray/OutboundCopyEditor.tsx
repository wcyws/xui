import { useEffect, useMemo, useState } from 'react';
import { readProxyOutbounds, type ProxyOutbound } from './outboundProxyFields';
import { copyOutbound, isCopyProtocol, readCopySource } from './outboundCopyFields';

function CopyForm({ rows, onCancel, onSubmit }: {
  rows: ProxyOutbound[]; onCancel: () => void; onSubmit: (index: number, tag: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [tag, setTag] = useState('');
  const source = selected === '' ? null : rows[Number(selected)];
  let error: string | null = null;
  if (source) {
    try { readCopySource(source); }
    catch (cause) { error = cause instanceof Error ? cause.message : String(cause); }
  }
  return <div role="dialog" aria-label="Copy outbound" className="inbound-xhttp-form">
    <label>Source<select aria-label="Local outbound copy source" value={selected}
      onChange={(event) => setSelected(event.target.value)}>
      <option value="">Select an existing source</option>
      {rows.map((row, index) => isCopyProtocol(row)
        ? <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option> : null)}
    </select></label>
    <label>New tag<input aria-label="Copied outbound tag" value={tag} onChange={(event) => setTag(event.target.value)} /></label>
    {error ? <p role="alert" className="draft-edit-error">Cannot copy outbound: {error} Original JSON is kept.</p> : null}
    <div className="draft-actions">
      <button type="button" disabled={!source || !!error || tag === ''}
        onClick={() => onSubmit(Number(selected), tag)}>Copy outbound to local Draft</button>
      <button type="button" onClick={onCancel}>Cancel outbound copy</button>
    </div>
  </div>;
}

export function OutboundCopyEditor({ outboundsText, disabled, onSubmit }: {
  outboundsText: string; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [opened, setOpened] = useState<string | null>(null);
  const result = useMemo(() => {
    try { return { rows: readProxyOutbounds(outboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [outboundsText]);
  useEffect(() => { setOpened(null); }, [outboundsText, disabled]);
  return <section className="inbound-xhttp" aria-label="Outbound copy">
    <h3>Copy outbound</h3>
    <p className="muted">Current node configuration copy, unsaved; reuses source connection and authentication settings. Edit the independent copy in the existing forms, then Save Draft. Copying does not change inbound routes. Compile previews saved values; explicit Push applies them.</p>
    {result.error ? <p role="alert" className="draft-edit-error">Cannot copy outbound: {result.error} Original JSON is kept.</p> : null}
    <button type="button" disabled={disabled || !!result.error || !result.rows.some(isCopyProtocol)}
      onClick={() => setOpened(outboundsText)}>Copy outbound</button>
    {opened !== null && opened === outboundsText && !disabled && !result.error
      ? <CopyForm rows={result.rows} onCancel={() => setOpened(null)}
        onSubmit={(index, tag) => { onSubmit(copyOutbound(outboundsText, index, tag)); setOpened(null); }} /> : null}
  </section>;
}

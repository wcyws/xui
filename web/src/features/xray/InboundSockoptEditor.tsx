import { useEffect, useMemo, useState } from 'react';
import { originalValue } from './xhttpFields';
import { readSockoptInbounds, readSockoptObject, submitSockoptFields } from './sockoptFields';
import { SockoptFields } from './SockoptFields';

export function InboundSockoptEditor({ inboundsText, disabled, onSubmit }: {
  inboundsText: string; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readSockoptInbounds(inboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [inboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [inboundsText, disabled]);
  const available = inputs.rows.map((row, index) => ({ row, index })).filter(({ row }) => ['vless', 'hysteria2'].includes(row.protocol));
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readSockoptObject(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === inboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="Inbound Sockopt editor">
    <h3>Inbound Sockopt fields</h3>
    <p className="muted">Select an existing VLESS/Hysteria2 inbound in this local Draft. Submit locally, then Save Draft centrally and use explicit Push to apply.</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">Cannot edit Sockopt fields: {inputs.error || shapeError} Original JSON is kept.</p> : null}
    {!inputs.error && available.length === 0 ? <p>No existing VLESS/Hysteria2 inbounds in the local Draft.</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>Existing local Sockopt inbound
        <select aria-label="Existing local Sockopt inbound" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">Select an existing VLESS/Hysteria2 inbound</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: inboundsText })}>Edit inbound Sockopt fields</button>
    </> : null}
    {current ? <SockoptFields source={inputs.rows[opened.index]} label="Edit inbound Sockopt fields" onCancel={() => setOpened(null)}
      onSubmit={(...edits) => { onSubmit(submitSockoptFields(inboundsText, opened.index, ...edits)); setOpened(null); }} >
      <dl className="kv"><dt>id (read-only)</dt><dd className="mono">{inputs.rows[opened.index].id}</dd><dt>tag (read-only)</dt><dd>{inputs.rows[opened.index].tag}</dd>
        <dt>protocol (read-only)</dt><dd>{inputs.rows[opened.index].protocol}</dd>
        <dt>transport (read-only)</dt><dd><code>{inputs.rows[opened.index].transport ? originalValue(inputs.rows[opened.index].transport!, 'Kind') : 'absent'}</code></dd>
        <dt>security (read-only)</dt><dd><code>{inputs.rows[opened.index].security ? originalValue(inputs.rows[opened.index].security!, 'Kind') : 'absent'}</code></dd></dl>
    </SockoptFields> : null}
  </section>;
}

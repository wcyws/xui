import { Fragment, useEffect, useMemo, useState } from 'react';
import { RawTransportFields } from './RawTransportFields';
import { isObject } from './outboundProxyFields';
import { originalValue } from './xhttpFields';
import { readRawInbounds, readInboundRawObjects, submitInboundRawFields } from './rawTransportFields';

export function InboundRawEditor({ inboundsText, disabled, onSubmit }: {
  inboundsText: string; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readRawInbounds(inboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [inboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [inboundsText, disabled]);
  const available = inputs.rows.map((row, index) => ({ row, index })).filter(({ row }) => row.protocol === 'vless' && isObject(row.transport) && row.transport.Kind === 'raw');
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readInboundRawObjects(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === inboundsText && !shapeError;
  const row = current ? inputs.rows[opened.index] : null;
  const objects = row ? readInboundRawObjects(row) : null;
  return <section className="inbound-xhttp" aria-label="Inbound RAW editor">
    <h3>Inbound RAW fields</h3>
    <p className="muted">Select an existing VLESS/RAW inbound in this local Draft. Submit locally, then use Save Draft to save centrally and explicit Push to apply.</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">Cannot edit RAW fields: {inputs.error || shapeError} Original JSON is kept.</p> : null}
    {!inputs.error && available.length === 0 ? <p>No existing VLESS/RAW inbounds in the local Draft.</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>Existing local RAW inbound
        <select aria-label="Existing local RAW inbound" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">Select an existing VLESS/RAW inbound</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · vless · raw</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: inboundsText })}>Edit inbound RAW fields</button>
    </> : null}
    {current && row && objects ? <div role="dialog" aria-label="Edit inbound RAW fields">
      <dl className="kv">{['id', 'tag', 'protocol'].map((name) => <Fragment key={name}>
        <dt>{name} (read-only)</dt><dd className="mono">{originalValue(row, name)}</dd></Fragment>)}
        <dt>transport.Kind (read-only)</dt><dd>{originalValue(objects.transport, 'Kind')}</dd>
        <dt>security.Kind (read-only)</dt><dd>{originalValue(objects.security, 'Kind')}</dd>
      </dl>
      <RawTransportFields raw={objects.raw} side="inbound" onCancel={() => setOpened(null)}
        onSubmit={(edit) => { onSubmit(submitInboundRawFields(inboundsText, opened.index, edit)); setOpened(null); }} />
    </div> : null}
  </section>;
}

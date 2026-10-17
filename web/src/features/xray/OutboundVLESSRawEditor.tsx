import { Fragment, useEffect, useMemo, useState } from 'react';
import { RawTransportFields } from './RawTransportFields';
import { isObject } from './outboundProxyFields';
import { originalValue } from './xhttpFields';
import { readRawOutbounds, readOutboundRawObjects, submitOutboundRawFields } from './rawTransportFields';

export function OutboundVLESSRawEditor({ outboundsText, disabled, onSubmit }: {
  outboundsText: string; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readRawOutbounds(outboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [outboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [outboundsText, disabled]);
  const available = inputs.rows.map((row, index) => ({ row, index })).filter(({ row }) => row.protocol === 'vless' && isObject(row.vless) && isObject(row.vless.transport) && row.vless.transport.Kind === 'raw');
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readOutboundRawObjects(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === outboundsText && !shapeError;
  const row = current ? inputs.rows[opened.index] : null;
  const objects = row ? readOutboundRawObjects(row) : null;
  return <section className="inbound-xhttp" aria-label="Outbound VLESS RAW editor">
    <h3>Outbound VLESS RAW fields</h3>
    <p className="muted">Select an existing ordinary VLESS/RAW outbound in this local Draft. Submit locally, then use Save Draft to save centrally and explicit Push to apply.</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">Cannot edit RAW fields: {inputs.error || shapeError} Original JSON is kept.</p> : null}
    {!inputs.error && available.length === 0 ? <p>No existing VLESS/RAW outbounds in the local Draft.</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>Existing local VLESS RAW outbound
        <select aria-label="Existing local VLESS RAW outbound" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">Select an existing VLESS/RAW outbound</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · vless · raw</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: outboundsText })}>Edit outbound VLESS RAW fields</button>
    </> : null}
    {current && row && objects ? <div role="dialog" aria-label="Edit outbound VLESS RAW fields">
      <dl className="kv">{['id', 'tag', 'protocol'].map((name) => <Fragment key={name}>
        <dt>{name} (read-only)</dt><dd className="mono">{originalValue(row, name)}</dd></Fragment>)}
        <dt>transport.Kind (read-only)</dt><dd>{originalValue(objects.transport, 'Kind')}</dd>
        <dt>security.Kind (read-only)</dt><dd>{originalValue(objects.security, 'Kind')}</dd>
      </dl>
      <RawTransportFields raw={objects.raw} side="outbound" onCancel={() => setOpened(null)}
        onSubmit={(edit) => { onSubmit(submitOutboundRawFields(outboundsText, opened.index, edit)); setOpened(null); }} />
    </div> : null}
  </section>;
}

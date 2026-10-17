import { OutboundVLESSXHTTPDownloadFields } from './OutboundVLESSXHTTPDownloadFields';
import { downloadEdit, downloadInvalid, type DownloadEdit } from './outboundVLESSXHTTPDownloadFields';
import { Fragment, useEffect, useMemo, useState } from 'react';
import { InboundXMUXFields, XHTTPField } from './InboundXMUXFields';
import { fieldEdits, fieldError, originalValue, xmuxFields, type FieldEdit, type FieldEdits } from './xhttpFields';
import { outboundXHTTPGroups, readVLESSXHTTPObjects, readVLESSXHTTPOutbounds, submitVLESSXHTTPFields } from './outboundVLESSXHTTPFields';
import { isObject, type ProxyOutbound } from './outboundProxyFields';

export function OutboundVLESSXHTTPEditor({ outboundsText, disabled, onSubmit }: {
  outboundsText: string;
  disabled: boolean;
  onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readVLESSXHTTPOutbounds(outboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [outboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [outboundsText, disabled]);
  const available = inputs.rows.map((row, index) => ({ row, index })).filter(({ row }) =>
    row.protocol === 'vless' && isObject(row.vless) && isObject(row.vless.transport) && row.vless.transport.Kind === 'xhttp');
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readVLESSXHTTPObjects(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === outboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="Outbound VLESS XHTTP editor">
    <h3>Outbound VLESS XHTTP fields</h3>
    <p className="muted">Select an existing ordinary VLESS/XHTTP outbound in this local Draft. Submit locally, then use Save Draft to save centrally and explicit Push to apply.</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">Cannot edit VLESS XHTTP fields: {inputs.error || shapeError} Original JSON is kept.</p> : null}
    {!inputs.error && available.length === 0 ? <p>No existing VLESS/XHTTP outbounds in the local Draft.</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>Existing local VLESS XHTTP outbound
        <select aria-label="Existing local VLESS XHTTP outbound" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">Select an existing VLESS/XHTTP outbound</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol} · xhttp</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: outboundsText })}>Edit outbound VLESS XHTTP fields</button>
    </> : null}
    {current ? <VLESSXHTTPForm outbound={inputs.rows[opened.index]} onCancel={() => setOpened(null)}
      onSubmit={(edits, xmux, download) => { onSubmit(submitVLESSXHTTPFields(outboundsText, opened.index, edits, xmux, download)); setOpened(null); }} /> : null}
  </section>;
}

function VLESSXHTTPForm({ outbound, onCancel, onSubmit }: {
  outbound: ProxyOutbound;
  onCancel: () => void;
  onSubmit: (edits: FieldEdits, xmux: FieldEdits, download: DownloadEdit) => void;
}) {
  const { transport, security, xhttp, xmux } = readVLESSXHTTPObjects(outbound);
  const [edits, setEdits] = useState(() => fieldEdits(xhttp, outboundXHTTPGroups.flatMap((group) => group.fields)));
  const [xmuxEdits, setXMUXEdits] = useState(() => fieldEdits(xmux, xmuxFields));
  const [download, setDownload] = useState(() => downloadEdit(outbound.vless as Record<string,unknown>));
  const invalid = downloadInvalid(download) || outboundXHTTPGroups.flatMap((group) => group.fields).some((definition) => fieldError(definition, edits[definition.name])) ||
    xmuxFields.some((definition) => fieldError(definition, xmuxEdits[definition.name]));
  const change = (name: string, edit: FieldEdit) => setEdits((current) => ({ ...current, [name]: edit }));
  const fields = (group: typeof outboundXHTTPGroups[number]) => <div className="xhttp-fields">{group.fields.map((definition) =>
    <XHTTPField key={definition.name} definition={definition} original={xhttp} edit={edits[definition.name]}
      onChange={(edit) => change(definition.name, edit)} />)}</div>;
  return <div role="dialog" aria-label="Edit outbound VLESS XHTTP fields" className="inbound-xhttp-form">
    <dl className="kv">{['id', 'tag', 'protocol'].map((name) => <Fragment key={name}>
      <dt>{name} (read-only)</dt><dd className="mono">{originalValue(outbound, name)}</dd></Fragment>)}
      <dt>transport.Kind (read-only)</dt><dd className="mono">{originalValue(transport, 'Kind')}</dd>
      <dt>security.Kind (read-only)</dt><dd className="mono">{originalValue(security, 'Kind')}</dd>
    </dl>
    <p className="muted">Keep original writes nothing. Set value writes exactly your value; Unset removes only that field. Backend checks combinations. Collapsing a group or changing Mode/obfs keeps all other values.</p>
    {fields(outboundXHTTPGroups[0])}
    <details className="xhttp-group"><summary>Advanced XHTTP fields</summary>
      {outboundXHTTPGroups.slice(1).map((group) => <details className="xhttp-group" key={group.title}>
        <summary>{group.title}</summary>{fields(group)}
      </details>)}
      <InboundXMUXFields side="outbound" original={xmux} edits={xmuxEdits}
        onChange={(name, edit) => setXMUXEdits((current) => ({ ...current, [name]: edit }))} />
    </details>
    <OutboundVLESSXHTTPDownloadFields endpoint={outbound.vless as Record<string,unknown>} edit={download} onChange={setDownload} />
    <div className="draft-actions">
      <button type="button" disabled={invalid} onClick={() => onSubmit(edits, xmuxEdits, download)}>Submit VLESS XHTTP to local Draft</button>
      <button type="button" onClick={onCancel}>Cancel VLESS XHTTP edit</button>
    </div>
  </div>;
}

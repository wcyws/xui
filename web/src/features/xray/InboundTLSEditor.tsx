import { useEffect, useMemo, useState } from 'react';
import { XHTTPField } from './InboundXMUXFields';
import { fieldEdits, fieldError, originalValue, type FieldEdit, type FieldEdits } from './xhttpFields';
import { certificateEdits, certificateFields, readTLSInbounds, readTLSObject, submitTLSFields, tlsFields, tlsGroups,
  type CertificateEdit, type CertificatesAction, type TLSInbound } from './tlsFields';

export function InboundTLSEditor({ inboundsText, disabled, onSubmit }: {
  inboundsText: string; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readTLSInbounds(inboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [inboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [inboundsText, disabled]);
  const available = inputs.rows.map((row, index) => ({ row, index })).filter(({ row }) =>
    ['vless', 'hysteria2'].includes(row.protocol) && (row.security as TLSInbound['security'])?.Kind === 'tls');
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readTLSObject(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === inboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="Inbound TLS editor">
    <h3>Inbound TLS fields</h3>
    <p className="muted">Select an existing VLESS/Hysteria2 TLS inbound in this local Draft. Submit locally, then Save Draft centrally and use explicit Push to apply.</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">Cannot edit TLS fields: {inputs.error || shapeError} Original JSON is kept.</p> : null}
    {!inputs.error && available.length === 0 ? <p>No existing VLESS/Hysteria2 TLS inbounds in the local Draft.</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>Existing local TLS inbound
        <select aria-label="Existing local TLS inbound" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">Select an existing VLESS/Hysteria2 TLS inbound</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol} · tls</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: inboundsText })}>Edit inbound TLS fields</button>
    </> : null}
    {current ? <TLSForm inbound={inputs.rows[opened.index]} onCancel={() => setOpened(null)}
      onSubmit={(edits, action, entries) => {
        onSubmit(submitTLSFields(inboundsText, opened.index, edits, action, entries)); setOpened(null);
      }} /> : null}
  </section>;
}

function TLSForm({ inbound, onCancel, onSubmit }: {
  inbound: TLSInbound; onCancel: () => void;
  onSubmit: (edits: FieldEdits, action: CertificatesAction, entries: CertificateEdit[]) => void;
}) {
  const tls = readTLSObject(inbound);
  const [edits, setEdits] = useState(() => fieldEdits(tls, tlsFields));
  const [action, setAction] = useState<CertificatesAction>('keep');
  const [entries, setEntries] = useState(() => certificateEdits(tls));
  const [nextKey, setNextKey] = useState(entries.length);
  const invalid = tlsFields.some((definition) => fieldError(definition, edits[definition.name])) ||
    (action === 'use' && entries.some((entry) => certificateFields.some((definition) => fieldError(definition, entry.edits[definition.name]))));
  const change = (name: string, edit: FieldEdit) => setEdits((current) => ({ ...current, [name]: edit }));
  const fields = (group: typeof tlsGroups[number]) => <div className="xhttp-fields">{group.fields.map((definition) =>
    <XHTTPField key={definition.name} definition={definition} original={tls} edit={edits[definition.name]}
      onChange={(edit) => change(definition.name, edit)} />)}</div>;
  return <div role="dialog" aria-label="Edit inbound TLS fields" className="inbound-xhttp-form">
    <dl className="kv"><dt>id (read-only)</dt><dd className="mono">{inbound.id}</dd>
      <dt>tag (read-only)</dt><dd>{inbound.tag}</dd><dt>protocol (read-only)</dt><dd>{inbound.protocol}</dd>
      <dt>transport (read-only)</dt><dd><code>{inbound.transport ? originalValue(inbound.transport, 'Kind') : 'absent'}</code></dd>
      <dt>security (read-only)</dt><dd>tls</dd></dl>
    <p className="muted">Keep original writes nothing; Set value writes your value; Unset removes only that field. Backend checks combinations. Collapsing groups keeps your edits.</p>
    {fields(tlsGroups[0])}
    {tlsGroups.slice(1).map((group) => <details className="xhttp-group" key={group.title}><summary>{group.title}</summary>{fields(group)}</details>)}
    <label>Certificates
      <select aria-label="Certificates action" value={action} onChange={(event) => setAction(event.target.value as CertificatesAction)}>
        <option value="keep">Keep original list</option><option value="use">Use list / edit entries</option><option value="unset">Unset certificates</option>
      </select>
    </label>
    <p className="muted">Original Certificates: <code>{originalValue(tls, 'Certificates')}</code></p>
    <p className="muted">Use list retains existing entries or creates an empty list for absent/null. Add appends an empty certificate; Remove only removes that entry. File paths refer to existing Node files. Saved typed values may normalize empty/false/zero members; local text keeps untouched values.</p>
    {action === 'use' ? <>
      {entries.map((entry, index) => <fieldset className="xhttp-group" key={entry.key} aria-label={`Certificate ${index + 1}`}>
        <legend>Certificate {index + 1}</legend>
        <div className="xhttp-fields">{certificateFields.map((definition) => <XHTTPField key={definition.name}
          definition={definition} original={entry.original} edit={entry.edits[definition.name]}
          onChange={(edit) => setEntries((current) => current.map((row) => row.key === entry.key ?
            { ...row, edits: { ...row.edits, [definition.name]: edit } } : row))} />)}</div>
        <button type="button" aria-label={`Remove certificate ${index + 1}`} onClick={() => setEntries((current) => current.filter((row) => row.key !== entry.key))}>Remove certificate</button>
      </fieldset>)}
      <button type="button" onClick={() => {
        setEntries((current) => [...current, { key: nextKey, original: {}, edits: fieldEdits({}, certificateFields) }]); setNextKey(nextKey + 1);
      }}>Add certificate</button>
    </> : null}
    <div className="draft-actions">
      <button type="button" disabled={invalid} onClick={() => onSubmit(edits, action, entries)}>Submit TLS to local Draft</button>
      <button type="button" onClick={onCancel}>Cancel TLS edit</button>
    </div>
  </div>;
}

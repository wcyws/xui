import { Fragment, useEffect, useMemo, useState } from 'react';
import { XHTTPField } from './InboundXMUXFields';
import { originalValue, type FieldDefinition, type FieldEdit, type FieldEdits } from './xhttpFields';
import type { PresenceAction, Row } from './finalMaskFields';
import { newWireGuardPeer, readWireGuardObject, readWireGuardOutbounds, reservedBytes, reservedError, submitWireGuardFields,
  wireGuardEdit, wireGuardFields, wireGuardInvalid, wireGuardPeerFields, type WireGuardEdit, type WireGuardOutbound } from './outboundWireGuardFields';

export function OutboundWireGuardEditor({ outboundsText, disabled, onSubmit }: {
  outboundsText: string; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readWireGuardOutbounds(outboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [outboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [outboundsText, disabled]);
  const available = inputs.rows.map((row, index) => ({ row, index })).filter(({ row }) => row.protocol === 'wireguard');
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readWireGuardObject(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === outboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="Outbound WireGuard editor">
    <h3>Outbound WireGuard fields</h3>
    <p className="muted">Select an existing WireGuard outbound in this local Draft. Submit locally, then Save Draft centrally. Compile previews saved values.</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">Cannot edit WireGuard fields: {inputs.error || shapeError} Original JSON is kept.</p> : null}
    {!inputs.error && available.length === 0 ? <p>No existing WireGuard outbounds in the local Draft.</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>Existing local WireGuard outbound
        <select aria-label="Existing local WireGuard outbound" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">Select an existing WireGuard outbound</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: outboundsText })}>Edit outbound WireGuard fields</button>
    </> : null}
    {current ? <WireGuardForm outbound={inputs.rows[opened.index]} onCancel={() => setOpened(null)}
      onSubmit={(edit) => { onSubmit(submitWireGuardFields(outboundsText, opened.index, edit)); setOpened(null); }} /> : null}
  </section>;
}
function WireGuardPresence({ name, original, action, onChange }: {
  name: string; original: Row; action: PresenceAction; onChange: (action: PresenceAction) => void;
}) {
  return <div className="xhttp-field"><label>{name}
    <select aria-label={`${name} action`} value={action} onChange={(event) => onChange(event.target.value as PresenceAction)}>
      <option value="keep">Keep original</option><option value="use">Use list</option><option value="unset">Unset</option>
    </select>
  </label><span className="muted xhttp-original">Original: <code>{name === 'peers' && original.peers != null
    ? `${(original.peers as Row[]).length} peer(s); secrets hidden` : originalValue(original, name)}</code></span></div>;
}
function WireGuardFields({ definitions, original, edits, onChange }: {
  definitions: FieldDefinition[]; original: Row; edits: FieldEdits; onChange: (name: string, edit: FieldEdit) => void;
}) {
  return <div className="xhttp-fields">{definitions.map((definition) => <XHTTPField key={definition.name}
    definition={definition} original={original} edit={edits[definition.name]} onChange={(edit) => onChange(definition.name, edit)} />)}</div>;
}
function WireGuardForm({ outbound, onCancel, onSubmit }: { outbound: WireGuardOutbound; onCancel: () => void; onSubmit: (edit: WireGuardEdit) => void }) {
  const value = readWireGuardObject(outbound);
  const [edit, setEdit] = useState(() => wireGuardEdit(value));
  const bytes = typeof value.reserved === 'string' ? reservedBytes(value.reserved) : null;
  return <div role="dialog" aria-label="Edit outbound WireGuard fields" className="inbound-xhttp-form">
    <dl className="kv">{['id', 'tag', 'protocol', 'send_through', 'dependency_outbound_id'].map((name) =>
      <Fragment key={name}><dt>{name} (read-only)</dt><dd className="mono">{originalValue(outbound, name)}</dd></Fragment>)}</dl>
    <p className="muted">Keep writes nothing; Use keeps the original list or creates an empty one for absent/null. Set writes your value; Unset removes only that key. Switching actions and collapsing groups keeps your input.</p>
    <h4>Private key</h4>
    <WireGuardFields definitions={[wireGuardFields[0]]} original={value} edits={edit.fields}
      onChange={(name, field) => setEdit((current) => ({ ...current, fields: { ...current.fields, [name]: field } }))} />
    <h4>Addresses</h4>
    <WireGuardPresence name="addresses" original={value} action={edit.addresses.action}
      onChange={(action) => setEdit((current) => ({ ...current, addresses: { ...current.addresses, action } }))} />
    {edit.addresses.action === 'use' ? <div className="xhttp-headers">
      {edit.addresses.rows.map((row, index) => <div className="xhttp-header-row" key={row.key}>
        <input aria-label={`addresses row ${index + 1}`} value={row.value} spellCheck={false}
          onChange={(event) => setEdit((current) => ({ ...current, addresses: { ...current.addresses,
            rows: current.addresses.rows.map((entry) => entry.key === row.key ? { ...entry, value: event.target.value } : entry),
          } }))} />
        <button type="button" aria-label={`Remove addresses row ${index + 1}`} onClick={() => setEdit((current) => ({ ...current, addresses: {
          ...current.addresses, rows: current.addresses.rows.filter((entry) => entry.key !== row.key),
        } }))}>Remove</button>
      </div>)}
      <button type="button" onClick={() => setEdit((current) => ({ ...current, addresses: { ...current.addresses,
        rows: [...current.addresses.rows, { key: current.addresses.nextKey, value: '' }], nextKey: current.addresses.nextKey + 1,
      } }))}>Add addresses row</button>
      <p className="muted">One string per row. Empty values, duplicates and order are kept; no rows writes [].</p>
    </div> : null}
    <details className="xhttp-group"><summary>Peers</summary>
    <WireGuardPresence name="peers" original={value} action={edit.peers.action}
      onChange={(action) => setEdit((current) => ({ ...current, peers: { ...current.peers, action } }))} />
    {edit.peers.action === 'use' ? <>
      {edit.peers.rows.map((row, index) => <fieldset key={row.key} aria-label={`Peer ${index + 1}`} className="outbound-wireguard-peer"><legend>Peer {index + 1}</legend>
        <button type="button" aria-label={`Remove peer ${index + 1}`} onClick={() => setEdit((current) => ({ ...current, peers: {
          ...current.peers, rows: current.peers.rows.filter((entry) => entry.key !== row.key),
        } }))}>Remove peer</button>
        <WireGuardFields definitions={wireGuardPeerFields} original={row.original} edits={row.fields}
          onChange={(name, field) => setEdit((current) => ({ ...current, peers: { ...current.peers, rows: current.peers.rows.map((entry) =>
            entry.key === row.key ? { ...entry, fields: { ...entry.fields, [name]: field } } : entry) } }))} />
      </fieldset>)}
      <button type="button" onClick={() => setEdit((current) => ({ ...current, peers: { ...current.peers,
        rows: [...current.peers.rows, newWireGuardPeer(current.peers.nextKey)], nextKey: current.peers.nextKey + 1,
      } }))}>Add peer</button>
    </> : null}
    </details>
    <details className="xhttp-group"><summary>Reserved bytes and MTU</summary>
      <div className="xhttp-field"><label>reserved
        <select aria-label="reserved action" value={edit.reserved.action}
          onChange={(event) => setEdit((current) => ({ ...current, reserved: { ...current.reserved, action: event.target.value as FieldEdit['action'] } }))}>
          <option value="keep">Keep original</option><option value="set">Set value</option><option value="unset">Unset</option>
        </select>
      </label><span className="muted xhttp-original">Original Base64: <code>{originalValue(value, 'reserved')}</code></span>
        {bytes !== null ? <p className="muted">Decoded bytes: <code>{bytes.length ? bytes.join(',') : '(empty)'}</code>. Backend checks the byte count.</p> :
          typeof value.reserved === 'string' ? <p role="alert" className="draft-edit-error">Original reserved has an invalid Base64 representation; kept until explicitly Set or Unset.</p> : null}
        {edit.reserved.action === 'set' ? <label>Value<input aria-label="reserved value" value={edit.reserved.text} spellCheck={false}
          onChange={(event) => setEdit((current) => ({ ...current, reserved: { ...current.reserved, text: event.target.value } }))} /></label> : null}
        <p className="muted">Leave empty, or enter three comma-separated decimal bytes (0..255), for example 1,2,3. Saved as Base64.</p>
        {reservedError(edit.reserved) ? <p role="alert" className="draft-edit-error">{reservedError(edit.reserved)}</p> : null}
      </div>
      <WireGuardFields definitions={[wireGuardFields[1]]} original={value} edits={edit.fields}
        onChange={(name, field) => setEdit((current) => ({ ...current, fields: { ...current.fields, [name]: field } }))} />
    </details>
    <h4>Runtime fields</h4>
    <WireGuardFields definitions={wireGuardFields.slice(2)} original={value} edits={edit.fields}
      onChange={(name, field) => setEdit((current) => ({ ...current, fields: { ...current.fields, [name]: field } }))} />
    <p className="muted">interface and workers stay in the original JSON; the current renderer does not output them. Compile does not prove tunnel behavior.</p>
    <div className="draft-actions">
      <button type="button" disabled={wireGuardInvalid(edit)} onClick={() => onSubmit(edit)}>Submit WireGuard to local Draft</button>
      <button type="button" onClick={onCancel}>Cancel WireGuard edit</button>
    </div>
  </div>;
}

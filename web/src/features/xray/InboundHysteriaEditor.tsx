import { useEffect, useMemo, useState } from 'react';
import { XHTTPField } from './InboundXMUXFields';
import { fieldEdits, fieldError, originalValue, type FieldDefinition, type FieldEdit, type FieldEdits } from './xhttpFields';
import { masqueradeFields, masqueradeGroups, masqueradeType, readHysteriaInbounds, readHysteriaObjects,
  submitHysteriaFields, timeoutField, type HysteriaInbound, type MasqueradeAction } from './hysteriaFields';

export function InboundHysteriaEditor({ inboundsText, disabled, onSubmit }: {
  inboundsText: string;
  disabled: boolean;
  onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readHysteriaInbounds(inboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [inboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [inboundsText, disabled]);
  const available = inputs.rows.map((row, index) => ({ row, index })).filter(({ row }) =>
    row.protocol === 'hysteria2' && row.transport?.Kind === 'hysteria');
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readHysteriaObjects(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === inboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="Inbound Hysteria editor">
    <h3>Inbound Hysteria fields</h3>
    <p className="muted">Select an existing Hysteria2/Hysteria inbound in this local Draft. Submit locally, then use Save Draft to save centrally and explicit Push to apply.</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">Cannot edit Hysteria fields: {inputs.error || shapeError} Original JSON is kept.</p> : null}
    {!inputs.error && available.length === 0 ? <p>No existing Hysteria2/Hysteria inbounds in the local Draft.</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>Existing local Hysteria inbound
        <select aria-label="Existing local Hysteria inbound" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">Select an existing Hysteria2/Hysteria inbound</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol} · hysteria</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: inboundsText })}>Edit inbound Hysteria fields</button>
    </> : null}
    {current ? <HysteriaForm inbound={inputs.rows[opened.index]} onCancel={() => setOpened(null)}
      onSubmit={(timeout, action, members) => {
        onSubmit(submitHysteriaFields(inboundsText, opened.index, timeout, action, members));
        setOpened(null);
      }} /> : null}
  </section>;
}

function HysteriaForm({ inbound, onCancel, onSubmit }: {
  inbound: HysteriaInbound;
  onCancel: () => void;
  onSubmit: (timeout: FieldEdits, action: MasqueradeAction, members: FieldEdits) => void;
}) {
  const { hysteria, masquerade } = readHysteriaObjects(inbound);
  const [timeout, setTimeout] = useState(() => fieldEdits(hysteria, [timeoutField]));
  const [action, setAction] = useState<MasqueradeAction>('keep');
  const [members, setMembers] = useState(() => fieldEdits(masquerade, masqueradeFields));
  const invalid = !!fieldError(timeoutField, timeout.UDPIdleTimeout) ||
    (action === 'use' && masqueradeFields.some((definition) => fieldError(definition, members[definition.name])));
  const change = (name: string, edit: FieldEdit) => setMembers((current) => ({ ...current, [name]: edit }));
  const fields = (definitions: FieldDefinition[]) => <div className="xhttp-fields">{definitions.map((definition) =>
    <XHTTPField key={definition.name} definition={definition} original={masquerade} edit={members[definition.name]}
      onChange={(edit) => change(definition.name, edit)} />)}</div>;
  return <div role="dialog" aria-label="Edit inbound Hysteria fields" className="inbound-xhttp-form inbound-hysteria-form">
    <dl className="kv"><dt>id (read-only)</dt><dd className="mono">{inbound.id}</dd>
      <dt>tag (read-only)</dt><dd>{inbound.tag}</dd><dt>protocol (read-only)</dt><dd>{inbound.protocol}</dd>
      <dt>transport (read-only)</dt><dd>{String(inbound.transport.Kind)}</dd>
      <dt>Version (read-only)</dt><dd><code>{originalValue(hysteria, 'Version')}</code></dd></dl>
    <p className="muted">Version is shown as stored, without repair. Keep original writes nothing; Set value writes your value; Unset removes only that field. Backend checks combinations.</p>
    <XHTTPField definition={timeoutField} original={hysteria} edit={timeout.UDPIdleTimeout}
      onChange={(edit) => setTimeout({ UDPIdleTimeout: edit })} />
    <label>Masquerade
      <select aria-label="Masquerade action" value={action} onChange={(event) => setAction(event.target.value as MasqueradeAction)}>
        <option value="keep">Keep original</option><option value="use">Use object / edit members</option><option value="unset">Unset masquerade</option>
      </select>
    </label>
    <p className="muted">Original Masquerade: <code>{originalValue(hysteria, 'Masquerade')}</code></p>
    <p className="muted">Keep preserves the entire original object, absent or null. Use object retains existing members or creates an empty object, without defaults. Unset removes this object configuration after local submission; application still requires Save and explicit Push.</p>
    {action === 'use' ? <>
      <p className="muted">Changing Type or collapsing a group keeps every other field. Expand any response group to edit all eight members.</p>
      {fields([masqueradeType])}
      {masqueradeGroups.map((group) => <details className="xhttp-group" key={group.title}>
        <summary>{group.title}</summary>{fields(group.fields)}
      </details>)}
    </> : null}
    <div className="draft-actions">
      <button type="button" disabled={invalid} onClick={() => onSubmit(timeout, action, members)}>Submit Hysteria to local Draft</button>
      <button type="button" onClick={onCancel}>Cancel Hysteria edit</button>
    </div>
  </div>;
}

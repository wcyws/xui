import { useEffect, useMemo, useRef, useState } from 'react';
import type { ApiClient, ApiError } from '../../api';
import { XHTTPField } from './InboundXMUXFields';
import { fieldEdits, fieldError, originalValue, type FieldEdit, type FieldEdits } from './xhttpFields';
import { readRealityInbounds, readRealityObject, submitRealityFields, realityFields, realityGroups, type RealityInbound } from './realityFields';

type RealityClient = Pick<ApiClient, 'generateRealityKeyPair' | 'generateRealityShortID'>;

export function InboundRealityEditor({ inboundsText, disabled, onSubmit, client }: {
  inboundsText: string; disabled: boolean; onSubmit: (text: string) => void; client: RealityClient;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string; client: RealityClient } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readRealityInbounds(inboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [inboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [inboundsText, disabled, client]);
  const available = inputs.rows.map((row, index) => ({ row, index })).filter(({ row }) =>
    row.protocol === 'vless' && (row.security as RealityInbound['security'])?.Kind === 'reality');
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readRealityObject(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === inboundsText && opened.client === client && !shapeError;
  return <section className="inbound-xhttp" aria-label="Inbound REALITY editor">
    <h3>Inbound REALITY fields</h3>
    <p className="muted">Select an existing VLESS REALITY inbound in this local Draft. Submit locally, then Save Draft centrally and use explicit Push to apply.</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">Cannot edit REALITY fields: {inputs.error || shapeError} Original JSON is kept.</p> : null}
    {!inputs.error && available.length === 0 ? <p>No existing VLESS REALITY inbounds in the local Draft.</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>Existing local REALITY inbound
        <select aria-label="Existing local REALITY inbound" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">Select an existing VLESS REALITY inbound</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol} · reality</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: inboundsText, client })}>Edit inbound REALITY fields</button>
    </> : null}
    {current ? <RealityForm client={client} inbound={inputs.rows[opened.index]} onCancel={() => setOpened(null)}
      onSubmit={(edits) => {
        onSubmit(submitRealityFields(inboundsText, opened.index, edits)); setOpened(null);
      }} /> : null}
  </section>;
}

function RealityForm({ inbound, onCancel, onSubmit, client }: {
  inbound: RealityInbound; onCancel: () => void; onSubmit: (edits: FieldEdits) => void; client: RealityClient;
}) {
  const reality = readRealityObject(inbound);
  const [edits, setEdits] = useState(() => fieldEdits(reality, realityFields));
  const request = useRef<AbortController | null>(null);
  const [generating, setGenerating] = useState(false);
  const [generationError, setGenerationError] = useState<ApiError | null>(null);
  function invalidate() {
    const previous = request.current;
    request.current = null;
    previous?.abort();
  }
  useEffect(() => () => invalidate(), []);
  const shortIDs = edits.ShortIDs.action === 'set' ? edits.ShortIDs.strings ?? [] :
    edits.ShortIDs.action === 'unset' || reality.ShortIDs == null ? [] :
    Array.isArray(reality.ShortIDs) && reality.ShortIDs.every((value) => typeof value === 'string') ? reality.ShortIDs as string[] : null;
  async function generate(kind: 'keypair' | 'short-id') {
    if (request.current) return;
    const pending = new AbortController();
    request.current = pending;
    setGenerating(true);
    setGenerationError(null);
    const result = await (kind === 'keypair' ? client.generateRealityKeyPair(pending.signal) : client.generateRealityShortID(pending.signal));
    if (request.current !== pending) return;
    request.current = null;
    setGenerating(false);
    if (result.ok) {
      if ('short_id' in result.value) {
        const shortID = result.value.short_id;
        setEdits((current) => ({ ...current, ShortIDs: { ...current.ShortIDs, action: 'set', strings: [...shortIDs!, shortID] } }));
      } else {
        const pair = result.value;
        setEdits((current) => ({ ...current,
          PrivateKey: { ...current.PrivateKey, action: 'set', text: pair.private_key },
          PublicKey: { ...current.PublicKey, action: 'set', text: pair.public_key },
        }));
      }
    } else setGenerationError(result.error);
  }
  const invalid = realityFields.some((definition) => fieldError(definition, edits[definition.name]));
  const change = (name: string, edit: FieldEdit) => {
    invalidate();
    setGenerating(false);
    setGenerationError(null);
    setEdits((current) => ({ ...current, [name]: edit }));
  };
  const fields = (group: typeof realityGroups[number]) => <div className="xhttp-fields">{group.fields.map((definition) =>
    <XHTTPField key={definition.name} definition={definition} original={reality} edit={edits[definition.name]}
      onChange={(edit) => change(definition.name, edit)} />)}</div>;
  return <div role="dialog" aria-label="Edit inbound REALITY fields" className="inbound-xhttp-form">
    <dl className="kv"><dt>id (read-only)</dt><dd className="mono">{inbound.id}</dd>
      <dt>tag (read-only)</dt><dd>{inbound.tag}</dd><dt>protocol (read-only)</dt><dd>{inbound.protocol}</dd>
      <dt>transport (read-only)</dt><dd><code>{inbound.transport ? originalValue(inbound.transport, 'Kind') : 'absent'}</code></dd>
      <dt>security (read-only)</dt><dd>reality</dd></dl>
    <p className="muted">Keep original writes nothing; Set value writes your value; Unset removes only that field. Backend checks combinations. Collapsing groups keeps your edits.</p>
    <button type="button" disabled={generating} onClick={() => generate('keypair')}>Generate REALITY key pair</button>
    <button type="button" disabled={generating || shortIDs === null} onClick={() => generate('short-id')}>Generate and add one server ShortID</button>
    <p className="muted">Adds one value to the server ShortIDs edits. Submit locally, then Save Draft and explicitly Push to apply.</p>
    {shortIDs === null ? <p className="muted">Original ShortIDs is not a string list. Choose Set value or Unset to replace it before generating.</p> : null}
    {generating ? <p role="status">Generating REALITY value…</p> : null}
    {generationError ? <p role="alert" className="draft-edit-error">{generationError.message}
      {generationError.code ? ` · ${generationError.code}` : ''}{generationError.requestId ? ` · request_id: ${generationError.requestId}` : ''}</p> : null}
    {fields(realityGroups[0])}
    <details className="xhttp-group"><summary>{realityGroups[1].title}</summary>{fields(realityGroups[1])}</details>
    <div className="draft-actions">
      <button type="button" disabled={invalid || generating} onClick={() => { invalidate(); onSubmit(edits); }}>Submit REALITY to local Draft</button>
      <button type="button" onClick={() => { invalidate(); onCancel(); }}>Cancel REALITY edit</button>
    </div>
  </div>;
}

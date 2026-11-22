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
  return <section className="inbound-xhttp" aria-label="入站REALITY编辑器">
    <h3>入站REALITY设置</h3>
    <p className="muted">选择已有VLESS REALITY 入站，提交到本地草稿后保存到中心。手动下发后应用。</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">无法编辑REALITY设置： {inputs.error || shapeError} 已保留原始 JSON。</p> : null}
    {!inputs.error && available.length === 0 ? <p>本地草稿中没有VLESS REALITY 入站。</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>已有本地REALITY 入站
        <select aria-label="已有本地REALITY 入站" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">选择已有VLESS REALITY 入站</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol} · reality</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: inboundsText, client })}>编辑入站 REALITY 设置</button>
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
  return <div role="dialog" aria-label="编辑入站 REALITY 设置" className="inbound-xhttp-form">
    <dl className="kv"><dt>ID（只读）</dt><dd className="mono">{inbound.id}</dd>
      <dt>标签（只读）</dt><dd>{inbound.tag}</dd><dt>协议（只读）</dt><dd>{inbound.protocol}</dd>
      <dt>传输方式（只读）</dt><dd><code>{inbound.transport ? originalValue(inbound.transport, 'Kind') : 'absent'}</code></dd>
      <dt>安全方式（只读）</dt><dd>reality</dd></dl>
    <p className="muted">保留原值不会写入，设置会写入输入值，取消设置仅移除此字段。后端校验组合，折叠分组会保留编辑内容。</p>
    <button type="button" disabled={generating} onClick={() => generate('keypair')}>生成 REALITY 密钥对</button>
    <button type="button" disabled={generating || shortIDs === null} onClick={() => generate('short-id')}>生成并添加一个服务端短 ID</button>
    <p className="muted">将一个值加入服务端短 ID 列表，再提交到草稿、保存并手动下发。</p>
    {shortIDs === null ? <p className="muted">原短 ID 不是字符串列表。请先选择设置新值或取消设置，再生成。</p> : null}
    {generating ? <p role="status">正在生成 REALITY 值…</p> : null}
    {generationError ? <p role="alert" className="draft-edit-error">{generationError.message}
      {generationError.code ? ` · ${generationError.code}` : ''}{generationError.requestId ? ` · 请求 ID： ${generationError.requestId}` : ''}</p> : null}
    {fields(realityGroups[0])}
    <details className="xhttp-group"><summary>{realityGroups[1].title}</summary>{fields(realityGroups[1])}</details>
    <div className="draft-actions">
      <button type="button" disabled={invalid || generating} onClick={() => { invalidate(); onSubmit(edits); }}>提交 REALITY 到本地草稿</button>
      <button type="button" onClick={() => { invalidate(); onCancel(); }}>取消编辑 REALITY</button>
    </div>
  </div>;
}

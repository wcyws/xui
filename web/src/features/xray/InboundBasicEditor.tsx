import { useEffect, useMemo, useRef, useState } from 'react';
import type { ApiClient, ApiError } from '../../api';
import { basicFields, basicKind, inboundCombination, readBasicInputs, submitBasicFields, transportArms, vlessFields, vlessProtocolConfig, type BasicFields, type BasicInbound, type BasicOutbound, type InboundCombination } from './inboundBasicFields';
import { XHTTPField } from './InboundXMUXFields';
import { fieldEdits, type FieldEdits } from './xhttpFields';

type BasicClient = Pick<ApiClient, 'generateRealityKeyPair'>;

export function InboundBasicEditor({ inboundsText, outboundsText, disabled, onSubmit, client }: {
  inboundsText: string;
  outboundsText: string;
  disabled: boolean;
  onSubmit: (inboundsText: string) => void;
  client: BasicClient;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; inbounds: string; outbounds: string; client: BasicClient } | null>(null);
  const inputs = useMemo(() => {
    try { return { ...readBasicInputs(inboundsText, outboundsText), error: null }; }
    catch (cause) { return { inbounds: [], outbounds: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [inboundsText, outboundsText]);
  useEffect(() => {
    setOpened(null);
    setSelected('');
  }, [inboundsText, outboundsText, disabled, client]);
  const current = opened && !disabled && opened.inbounds === inboundsText && opened.outbounds === outboundsText && opened.client === client;
  const available = inputs.inbounds.map((row, index) => ({ row, index }))
    .filter(({ row }) => row.protocol === 'vless' || row.protocol === 'hysteria2');
  return <section className="inbound-basic" aria-label="入站基础编辑器">
    <h3>入站基础设置</h3>
    <p className="muted">在本地草稿中编辑已有 VLESS 或 Hysteria2 入站，提交后保存到中心，再手动下发到节点。</p>
    {inputs.error ? <p role="alert" className="draft-edit-error">无法编辑基础设置： {inputs.error} 已保留原始 JSON。</p> : null}
    {!inputs.error && available.length === 0 ? <p>本地草稿中没有VLESS 或 Hysteria2 入站。</p> : null}
    {available.length > 0 || inputs.error ? <>
    <label>已有本地入站
      <select aria-label="已有本地入站" value={selected} disabled={disabled || !!inputs.error}
        onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
        <option value="">选择已有入站</option>
        {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
      </select>
    </label>
    <button type="button" disabled={disabled || !!inputs.error || selected === ''}
      onClick={() => setOpened({ index: Number(selected), inbounds: inboundsText, outbounds: outboundsText, client })}>编辑入站基础设置</button>
    </> : null}
    {current ? <BasicForm client={client} inbound={inputs.inbounds[opened.index]} outbounds={inputs.outbounds}
      onCancel={() => setOpened(null)} onSubmit={(original, fields, protocolEdits, combination) => {
        onSubmit(submitBasicFields(inboundsText, opened.index, original, fields, protocolEdits, combination));
        setOpened(null);
      }} /> : null}
  </section>;
}

function BasicForm({ inbound, outbounds, onCancel, onSubmit, client }: {
  client: BasicClient;
  inbound: BasicInbound;
  outbounds: BasicOutbound[];
  onCancel: () => void;
  onSubmit: (original: BasicFields, fields: BasicFields, protocolEdits: FieldEdits | null, combination: InboundCombination | null) => void;
}) {
  const [original] = useState(() => basicFields(inbound));
  const [fields, setFields] = useState(original);
  const protocol = vlessProtocolConfig(inbound);
  const [protocolEdits, setProtocolEdits] = useState(() => protocol ? fieldEdits(protocol, vlessFields) : null);
  const request = useRef<AbortController | null>(null);
  const [generating, setGenerating] = useState(false);
  const [generationError, setGenerationError] = useState<ApiError | null>(null);
  function invalidate() {
    const previous = request.current;
    request.current = null;
    previous?.abort();
  }
  useEffect(() => () => invalidate(), []);
  function manualEdit() {
    invalidate();
    setGenerating(false);
    setGenerationError(null);
  }
  async function generate() {
    if (request.current) return;
    const pending = new AbortController();
    request.current = pending;
    setGenerating(true);
    setGenerationError(null);
    const result = await client.generateRealityKeyPair(pending.signal);
    if (request.current !== pending) return;
    request.current = null;
    setGenerating(false);
    if (result.ok) {
      // Xray-core 5ca6f4b7 main/commands/all/vlessenc.go (MPL-2.0),
      // executeVLESSEnc X25519 profile. Reuse our provider, retain no public twin.
      setProtocolEdits((current) => ({ ...current!, decryption: {
        ...current!.decryption, action: 'set', text: `mlkem768x25519plus.native.600s.${result.value.private_key}`,
      } }));
    } else setGenerationError(result.error);
  }
  const [originalCombination] = useState(() => inboundCombination(inbound));
  const [combination, setCombination] = useState(originalCombination);
  const transportChanged = combination?.transport !== originalCombination?.transport;
  const securityChanged = combination?.security !== originalCombination?.security;
  const incompatible = (transportChanged || securityChanged) && combination?.transport === 'ws' && combination.security === 'reality';
  const portChanged = fields.port !== original.port;
  const portValid = !portChanged || (/^\d+$/.test(fields.port) && Number(fields.port) >= 1 && Number(fields.port) <= 65535);
  const outboundIndex = outbounds.findIndex((row) => row.id === fields.default_outbound_id);
  const missing = fields.default_outbound_id !== '' && outboundIndex < 0;
  const edit = (field: keyof BasicFields, value: string) => { manualEdit(); setFields((current) => ({ ...current, [field]: value })); };
  return <div role="dialog" aria-label="编辑入站基础设置" className="inbound-basic-form">
    <dl className="kv"><dt>ID（只读）</dt><dd className="mono">{inbound.id}</dd>
      <dt>协议（只读）</dt><dd>{inbound.protocol}</dd>
      <dt>传输类型（只读）</dt><dd>{basicKind(inbound, 'transport')}</dd>
      <dt>安全类型（只读）</dt><dd>{basicKind(inbound, 'security')}</dd></dl>
    <div className="inbound-basic-fields">
      <label>标签<input aria-label="入站标签" value={fields.tag} onChange={(event) => edit('tag', event.target.value)} /></label>
      <label>监听地址<input aria-label="入站监听地址" value={fields.listen} onChange={(event) => edit('listen', event.target.value)} /></label>
      <label>端口<input aria-label="入站端口" inputMode="numeric" value={fields.port} onChange={(event) => edit('port', event.target.value)} /></label>
      <label>默认出站 ID
        <select aria-label="入站默认出站" value={missing ? 'missing' : fields.default_outbound_id === '' ? '' : String(outboundIndex)}
          onChange={(event) => edit('default_outbound_id', event.target.value === '' ? '' : outbounds[Number(event.target.value)].id)}>
          <option value="">未指定默认映射</option>
          {missing ? <option value="missing" disabled>{fields.default_outbound_id} · 本地出站中缺失，保留原引用</option> : null}
          {outbounds.map((row, index) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
        </select>
      </label>
    </div>
    {missing ? <p className="muted">当前默认出站引用缺失。可改选其他映射，仍无法解析的引用由后端校验或编译报告。</p> : null}
    {!portValid ? <p role="alert" className="draft-edit-error">端口必须是 1 至 65535 的整数。</p> : null}
    <p className="muted">未编辑字段保留原有的缺失、null 或空值。主动清空监听地址或默认映射时，提交空字符串。</p>
    {inbound.protocol === 'vless' ? <section aria-label="VLESS 协议参数">
      <h4>VLESS 协议参数</h4>
      {protocol && protocolEdits ? <>
        <button type="button" disabled={generating} onClick={generate}>生成 X25519 VLESS Encryption</button>
        <p className="muted">使用 X25519、native 模式、600 秒服务端会话和默认填充。提交到本地草稿，再保存并手动下发。</p>
        {generating ? <p role="status">正在生成 VLESS Encryption…</p> : null}
        {generationError ? <p role="alert" className="draft-edit-error">{generationError.message}
          {generationError.code ? ` · ${generationError.code}` : ''}{generationError.requestId ? ` · 请求 ID： ${generationError.requestId}` : ''}</p> : null}
        <div className="xhttp-fields">{vlessFields.map((definition) => <XHTTPField key={definition.name}
        definition={definition} original={protocol} edit={protocolEdits[definition.name]}
        onChange={(edit) => { manualEdit(); setProtocolEdits((current) => ({ ...current!, [definition.name]: edit })); }} />)}</div></>
        : <p className="muted">protocol_config 必须是对象才能编辑协议参数。原始 JSON 已保留，基础字段仍可编辑。</p>}
    </section> : null}
    {inbound.protocol === 'vless' ? <section aria-label="VLESS 传输与安全">
      <h4>VLESS 传输与安全</h4>
      {combination && originalCombination ? <>
        <div className="inbound-basic-fields">
          <label>传输类型<select aria-label="入站传输" value={combination.transport}
            onChange={(event) => { manualEdit(); setCombination({ ...combination, transport: event.target.value as InboundCombination['transport'] }); }}>
            {Object.keys(transportArms).map((kind) => <option key={kind} value={kind}>{kind}</option>)}
          </select></label>
          <label>安全类型<select aria-label="入站安全" value={combination.security}
            onChange={(event) => { manualEdit(); setCombination({ ...combination, security: event.target.value as InboundCombination['security'] }); }}>
            {['none', 'tls', 'reality'].map((kind) => <option key={kind} value={kind}>{kind}</option>)}
          </select></label>
        </div>
        {transportChanged || securityChanged ? <p role="status">
          {transportChanged ? `Transport: ${originalCombination.transport} → ${combination.transport}. ` : ''}
          {securityChanged ? `Security: ${originalCombination.security} → ${combination.security}. ` : ''}
          提交会清除已更换类别的原有参数。请在对应表单中补全，然后保存。
        </p> : null}
        {incompatible ? <p role="alert" className="draft-edit-error">REALITY 不兼容 WebSocket。请先选择兼容的传输或安全方式，再提交。</p> : null}
      </> : <p className="muted">传输与安全必须是包含受支持 VLESS Kind 的对象。原始 JSON 已保留，基础字段与协议参数仍可编辑。</p>}
    </section> : null}
    <div className="draft-actions">
      <button type="button" disabled={!portValid || incompatible || generating} onClick={() => { invalidate(); onSubmit(original, fields, protocolEdits, combination); }}>提交到本地草稿</button>
      <button type="button" onClick={() => { invalidate(); onCancel(); }}>取消基础设置修改</button>
    </div>
  </div>;
}

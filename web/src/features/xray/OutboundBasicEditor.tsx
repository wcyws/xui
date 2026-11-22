import { useEffect, useMemo, useState } from 'react';
import { XHTTPField } from './InboundXMUXFields';
import { readProxyOutbounds, type ProxyOutbound } from './outboundProxyFields';
import { basicProtocols, outboundBasicFields, outboundCombination, outboundTransportArms, readBasicOutbound, submitOutboundBasicFields, type OutboundCombination } from './outboundBasicFields';
import { fieldEdits, originalValue } from './xhttpFields';

function BasicFields({ source, onCancel, onSubmit }: {
  source: ProxyOutbound; onCancel: () => void; onSubmit: (edits: ReturnType<typeof fieldEdits>, combination: OutboundCombination | null) => void;
}) {
  const [edits, setEdits] = useState(() => fieldEdits(source, outboundBasicFields));
  const [originalCombination] = useState(() => outboundCombination(source));
  const [combination, setCombination] = useState(originalCombination);
  const transportChanged = combination?.transport !== originalCombination?.transport;
  const securityChanged = combination?.security !== originalCombination?.security;
  const incompatible = (transportChanged || securityChanged) && combination?.transport === 'ws' && combination.security === 'reality';
  return <div role="dialog" aria-label="编辑出站基础设置">
    <dl className="kv">{['id', 'protocol', 'dependency_outbound_id'].map((name) => <div key={name}><dt>{name} （只读）</dt><dd><code>{originalValue(source, name)}</code></dd></div>)}</dl>
    <div className="xhttp-fields">{outboundBasicFields.map((definition) => <XHTTPField key={definition.name} definition={definition}
      original={source} edit={edits[definition.name]} allowUnset={definition.name !== 'tag'}
      onChange={(edit) => setEdits((current) => ({ ...current, [definition.name]: edit }))} />)}</div>
    {source.protocol === 'vless' ? <section aria-label="出站 VLESS 传输与安全">
      <h4>VLESS 传输与安全</h4>
      {combination && originalCombination ? <>
        <div className="inbound-basic-fields">
          <label>传输类型<select aria-label="出站传输" value={combination.transport}
            onChange={(event) => setCombination({ ...combination, transport: event.target.value as OutboundCombination['transport'] })}>
            {Object.keys(outboundTransportArms).map((kind) => <option key={kind} value={kind}>{kind}</option>)}
          </select></label>
          <label>安全类型<select aria-label="出站安全" value={combination.security}
            onChange={(event) => setCombination({ ...combination, security: event.target.value as OutboundCombination['security'] })}>
            {['none', 'tls', 'reality'].map((kind) => <option key={kind} value={kind}>{kind}</option>)}
          </select></label>
        </div>
        {transportChanged || securityChanged ? <p role="status">
          {transportChanged ? `Transport: ${originalCombination.transport} → ${combination.transport}. ` : ''}
          {securityChanged ? `Security: ${originalCombination.security} → ${combination.security}. ` : ''}
          提交会清除已更换类别的原有参数。请在对应表单中补全，然后保存。
        </p> : null}
        {incompatible ? <p role="alert" className="draft-edit-error">REALITY 不兼容 WebSocket。请先选择兼容的传输或安全方式，再提交。</p> : null}
        <p className="muted">切换时保留 DownloadSettings。已有独立下载要求父传输为 XHTTP，模式不能为 stream-one。如需移除，请回到 XHTTP 表单手动取消 DownloadSettings，再切换传输；也可编辑原始 JSON。保存会保留配置，编译报告不兼容项。</p>
      </> : <p className="muted">组合无法编辑：普通 VLESS、传输和安全配置均须为对象，且 Kind 必须受支持。原始 JSON 已保留，基础字段仍可编辑。</p>}
    </section> : null}
    <div className="draft-actions"><button type="button" disabled={incompatible} onClick={() => onSubmit(edits, combination)}>提交 出站基础设置 到本地草稿</button>
      <button type="button" onClick={onCancel}>取消编辑 出站基础设置</button></div>
  </div>;
}

export function OutboundBasicEditor({ outboundsText, disabled, onSubmit }: {
  outboundsText: string; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [opened, setOpened] = useState<{ index: number; text: string } | null>(null);
  const inputs = useMemo(() => {
    try { return { rows: readProxyOutbounds(outboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [outboundsText]);
  useEffect(() => { setOpened(null); setSelected(''); }, [outboundsText, disabled]);
  const available = inputs.rows.map((row, index) => ({ row, index })).filter(({ row }) => basicProtocols.includes(row.protocol));
  let shapeError: string | null = null;
  if (selected !== '') {
    try { readBasicOutbound(inputs.rows[Number(selected)]); }
    catch (cause) { shapeError = cause instanceof Error ? cause.message : String(cause); }
  }
  const current = opened && !disabled && opened.text === outboundsText && !shapeError;
  return <section className="inbound-xhttp" aria-label="出站基础编辑器">
    <h3>出站基础设置</h3>
    <p className="muted">选择本地草稿中已有的 P0 出站，提交后保存。入站默认路由引用稳定的出站 ID，自定义补丁里的标签请保持一致。dependency_outbound_id 只描述依赖关系，需手动下发才能应用。</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">无法编辑出站基础设置设置： {inputs.error || shapeError} 已保留原始 JSON。</p> : null}
    {!inputs.error && available.length === 0 ? <p>本地草稿中没有P0 出站。</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>已有本地基础 出站
        <select aria-label="已有本地基础 出站" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">选择已有P0 出站</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: outboundsText })}>编辑出站基础设置</button>
    </> : null}
    {current ? <BasicFields source={inputs.rows[opened.index]} onCancel={() => setOpened(null)}
      onSubmit={(edits, combination) => { onSubmit(submitOutboundBasicFields(outboundsText, opened.index, edits, combination)); setOpened(null); }} /> : null}
  </section>;
}

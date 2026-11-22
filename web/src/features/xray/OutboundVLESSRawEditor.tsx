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
  return <section className="inbound-xhttp" aria-label="出站VLESS RAW编辑器">
    <h3>出站VLESS RAW设置</h3>
    <p className="muted">选择已有普通 VLESS/RAW 出站，提交到本地草稿后保存到中心。手动下发后应用。</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">无法编辑RAW设置： {inputs.error || shapeError} 已保留原始 JSON。</p> : null}
    {!inputs.error && available.length === 0 ? <p>本地草稿中没有VLESS/RAW 出站。</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>已有本地VLESS RAW 出站
        <select aria-label="已有本地VLESS RAW 出站" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">选择已有VLESS/RAW 出站</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · vless · raw</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: outboundsText })}>编辑出站 VLESS RAW 设置</button>
    </> : null}
    {current && row && objects ? <div role="dialog" aria-label="编辑出站 VLESS RAW 设置">
      <dl className="kv">{['id', 'tag', 'protocol'].map((name) => <Fragment key={name}>
        <dt>{name} （只读）</dt><dd className="mono">{originalValue(row, name)}</dd></Fragment>)}
        <dt>传输类型（只读）</dt><dd>{originalValue(objects.transport, 'Kind')}</dd>
        <dt>安全类型（只读）</dt><dd>{originalValue(objects.security, 'Kind')}</dd>
      </dl>
      <RawTransportFields raw={objects.raw} side="outbound" onCancel={() => setOpened(null)}
        onSubmit={(edit) => { onSubmit(submitOutboundRawFields(outboundsText, opened.index, edit)); setOpened(null); }} />
    </div> : null}
  </section>;
}

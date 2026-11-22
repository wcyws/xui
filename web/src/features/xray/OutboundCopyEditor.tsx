import { useEffect, useMemo, useState } from 'react';
import { readProxyOutbounds, type ProxyOutbound } from './outboundProxyFields';
import { copyOutbound, isCopyProtocol, readCopySource } from './outboundCopyFields';

function CopyForm({ rows, onCancel, onSubmit }: {
  rows: ProxyOutbound[]; onCancel: () => void; onSubmit: (index: number, tag: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [tag, setTag] = useState('');
  const source = selected === '' ? null : rows[Number(selected)];
  let error: string | null = null;
  if (source) {
    try { readCopySource(source); }
    catch (cause) { error = cause instanceof Error ? cause.message : String(cause); }
  }
  return <div role="dialog" aria-label="复制出站" className="inbound-xhttp-form">
    <label>来源<select aria-label="本地复制来源出站" value={selected}
      onChange={(event) => setSelected(event.target.value)}>
      <option value="">请选择已有来源</option>
      {rows.map((row, index) => isCopyProtocol(row)
        ? <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option> : null)}
    </select></label>
    <label>新标签<input aria-label="出站副本标签" value={tag} onChange={(event) => setTag(event.target.value)} /></label>
    {error ? <p role="alert" className="draft-edit-error">无法复制出站： {error} 已保留原始 JSON。</p> : null}
    <div className="draft-actions">
      <button type="button" disabled={!source || !!error || tag === ''}
        onClick={() => onSubmit(Number(selected), tag)}>复制出站到本地草稿</button>
      <button type="button" onClick={onCancel}>取消复制出站</button>
    </div>
  </div>;
}

export function OutboundCopyEditor({ outboundsText, disabled, onSubmit }: {
  outboundsText: string; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [opened, setOpened] = useState<string | null>(null);
  const result = useMemo(() => {
    try { return { rows: readProxyOutbounds(outboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [outboundsText]);
  useEffect(() => { setOpened(null); }, [outboundsText, disabled]);
  return <section className="inbound-xhttp" aria-label="复制出站">
    <h3>复制出站</h3>
    <p className="muted">在本地草稿中创建独立副本，复用源连接与认证设置。在表单中编辑并保存草稿。复制会保留已有入站路由，编译可预览已保存值，下发后才应用。</p>
    {result.error ? <p role="alert" className="draft-edit-error">无法复制出站： {result.error} 已保留原始 JSON。</p> : null}
    <button type="button" disabled={disabled || !!result.error || !result.rows.some(isCopyProtocol)}
      onClick={() => setOpened(outboundsText)}>复制出站</button>
    {opened !== null && opened === outboundsText && !disabled && !result.error
      ? <CopyForm rows={result.rows} onCancel={() => setOpened(null)}
        onSubmit={(index, tag) => { onSubmit(copyOutbound(outboundsText, index, tag)); setOpened(null); }} /> : null}
  </section>;
}

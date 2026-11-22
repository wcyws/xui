import { useEffect, useMemo, useState } from 'react';
import { readXHTTPInbounds, type XHTTPInbound } from './xhttpFields';
import { copyInbound, isInboundCopySource } from './inboundCopyFields';

function CopyForm({ rows, onCancel, onSubmit }: {
  rows: XHTTPInbound[]; onCancel: () => void; onSubmit: (index: number, tag: string, port: number) => void;
}) {
  const [selected, setSelected] = useState('');
  const [tag, setTag] = useState('');
  const [port, setPort] = useState('');
  const portValid = /^\d+$/.test(port) && Number(port) >= 1 && Number(port) <= 65535;
  return <div role="dialog" aria-label="复制入站" className="inbound-xhttp-form">
    <label>来源<select aria-label="本地复制来源入站" value={selected}
      onChange={(event) => setSelected(event.target.value)}>
      <option value="">请选择已有来源</option>
      {rows.map((row, index) => isInboundCopySource(row)
        ? <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option> : null)}
    </select></label>
    <label>新标签<input aria-label="副本入站标签" value={tag} onChange={(event) => setTag(event.target.value)} /></label>
    <label>新端口<input aria-label="副本入站端口" inputMode="numeric" value={port} onChange={(event) => setPort(event.target.value)} /></label>
    {port !== '' && !portValid ? <p role="alert" className="draft-edit-error">端口必须是 1 至 65535 的整数。</p> : null}
    <div className="draft-actions">
      <button type="button" disabled={selected === '' || tag === '' || !portValid}
        onClick={() => onSubmit(Number(selected), tag, Number(port))}>复制入站到本地草稿</button>
      <button type="button" onClick={onCancel}>取消复制入站</button>
    </div>
  </div>;
}

export function InboundCopyEditor({ inboundsText, disabled, onSubmit }: {
  inboundsText: string; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [opened, setOpened] = useState<string | null>(null);
  const result = useMemo(() => {
    try { return { rows: readXHTTPInbounds(inboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [inboundsText]);
  useEffect(() => { setOpened(null); }, [inboundsText, disabled]);
  return <section className="inbound-xhttp" aria-label="复制入站">
    <h3>复制入站</h3>
    <p className="muted">在本节点的本地草稿中创建独立副本，复用连接与安全设置。编辑副本后保存草稿，再在客户端页将已有身份绑定到该入站，返回编译。复制不会复制用户或更改默认路由，应用需另行下发。</p>
    {result.error ? <p role="alert" className="draft-edit-error">无法复制入站： {result.error} 已保留原始 JSON。</p> : null}
    <button type="button" disabled={disabled || !!result.error || !result.rows.some(isInboundCopySource)}
      onClick={() => setOpened(inboundsText)}>复制入站</button>
    {opened !== null && opened === inboundsText && !disabled && !result.error
      ? <CopyForm rows={result.rows} onCancel={() => setOpened(null)}
        onSubmit={(index, tag, port) => { onSubmit(copyInbound(inboundsText, index, tag, port)); setOpened(null); }} /> : null}
  </section>;
}

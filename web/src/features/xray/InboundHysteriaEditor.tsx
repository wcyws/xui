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
  return <section className="inbound-xhttp" aria-label="入站Hysteria编辑器">
    <h3>入站Hysteria设置</h3>
    <p className="muted">选择已有Hysteria2/Hysteria 入站，提交到本地草稿后保存到中心。手动下发后应用。</p>
    {inputs.error || shapeError ? <p role="alert" className="draft-edit-error">无法编辑Hysteria设置： {inputs.error || shapeError} 已保留原始 JSON。</p> : null}
    {!inputs.error && available.length === 0 ? <p>本地草稿中没有Hysteria2/Hysteria 入站。</p> : null}
    {available.length > 0 || inputs.error ? <>
      <label>已有本地Hysteria 入站
        <select aria-label="已有本地Hysteria 入站" value={selected} disabled={disabled || !!inputs.error}
          onChange={(event) => { setSelected(event.target.value); setOpened(null); }}>
          <option value="">选择已有Hysteria2/Hysteria 入站</option>
          {available.map(({ row, index }) => <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol} · hysteria</option>)}
        </select>
      </label>
      <button type="button" disabled={disabled || !!inputs.error || !!shapeError || selected === ''}
        onClick={() => setOpened({ index: Number(selected), text: inboundsText })}>编辑入站 Hysteria 设置</button>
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
  return <div role="dialog" aria-label="编辑入站 Hysteria 设置" className="inbound-xhttp-form inbound-hysteria-form">
    <dl className="kv"><dt>ID（只读）</dt><dd className="mono">{inbound.id}</dd>
      <dt>标签（只读）</dt><dd>{inbound.tag}</dd><dt>协议（只读）</dt><dd>{inbound.protocol}</dd>
      <dt>传输方式（只读）</dt><dd>{String(inbound.transport.Kind)}</dd>
      <dt>版本（只读）</dt><dd><code>{originalValue(hysteria, 'Version')}</code></dd></dl>
    <p className="muted">按保存值显示版本。可保留原值、设置新值或仅移除此字段，组合由后端检查。</p>
    <XHTTPField definition={timeoutField} original={hysteria} edit={timeout.UDPIdleTimeout}
      onChange={(edit) => setTimeout({ UDPIdleTimeout: edit })} />
    <label>伪装
      <select aria-label="伪装操作" value={action} onChange={(event) => setAction(event.target.value as MasqueradeAction)}>
        <option value="keep">保留原值</option><option value="use">使用对象并编辑成员</option><option value="unset">取消伪装设置</option>
      </select>
    </label>
    <p className="muted">原伪装配置： <code>{originalValue(hysteria, 'Masquerade')}</code></p>
    <p className="muted">保留会沿用完整对象、缺失或 null。使用会沿用现有成员或创建不含默认值的空对象。取消设置将在本地提交后移除此对象，再保存并手动下发才能生效。</p>
    {action === 'use' ? <>
      <p className="muted">更改类型或折叠分组会保留其他字段。展开响应组可编辑全部八项。</p>
      {fields([masqueradeType])}
      {masqueradeGroups.map((group) => <details className="xhttp-group" key={group.title}>
        <summary>{group.title}</summary>{fields(group.fields)}
      </details>)}
    </> : null}
    <div className="draft-actions">
      <button type="button" disabled={invalid} onClick={() => onSubmit(timeout, action, members)}>提交 Hysteria 到本地草稿</button>
      <button type="button" onClick={onCancel}>取消编辑 Hysteria</button>
    </div>
  </div>;
}

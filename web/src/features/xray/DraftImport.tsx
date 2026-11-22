import { useState } from 'react';
import type { DraftImportFormat } from '../../api';

// Reference: 3x-ui 2730e4d071ae7d05225d44930463fccfa89b630e,
// OutboundsTab.importOutbounds / XrayPage.onSaveAll (GNU GPL v3).
// Selection and explicit submission are separate; XUI sends the original File
// and replaces a complete central Document instead of appending parsed JSON.
export function DraftImport({ nodeId, disabled, hasLocalEdits, onConfirm }: {
  nodeId: string; disabled: boolean; hasLocalEdits: boolean; onConfirm: (file: File, format: DraftImportFormat) => void;
}) {
  const [file, setFile] = useState<File | null>(null);
  const [format, setFormat] = useState<DraftImportFormat>('json');
  const label = format === 'yaml' ? 'YAML' : 'JSON';
  return <section aria-label={`草稿 ${label} 导入`}>
    <label>文件格式<select aria-label="草稿导入格式" disabled={disabled} value={format} onChange={event => {
      setFormat(event.target.value as DraftImportFormat); setFile(null);
    }}><option value="json">JSON</option><option value="yaml">YAML</option></select></label>
    <label>草稿 {label} 文件<input aria-label={`草稿 ${label} 文件`} type="file" disabled={disabled}
      onChange={event => { setFile(event.target.files?.[0] ?? null); event.target.value = ''; }} /></label>
    {file ? <div role="dialog" aria-label={`确认草稿 ${label} 导入`}>
      <p>导入 {file.name} 至已保存节点 {nodeId}.</p>
      <p>此操作将完整文件保存到中心草稿，替换本地四组文本。现有客户端和绑定保留，需另行下发。</p>
      {hasLocalEdits ? <p>本地未保存的修改将被替换。</p> : null}
      <button type="button" disabled={disabled} onClick={() => { onConfirm(file, format); setFile(null); }}>导入并保存草稿</button>
      <button type="button" disabled={disabled} onClick={() => setFile(null)}>取消导入草稿</button>
    </div> : null}
  </section>;
}

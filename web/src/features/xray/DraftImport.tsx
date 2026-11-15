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
  return <section aria-label={`Draft ${label} import`}>
    <label>File format<select aria-label="Draft import format" disabled={disabled} value={format} onChange={event => {
      setFormat(event.target.value as DraftImportFormat); setFile(null);
    }}><option value="json">JSON</option><option value="yaml">YAML</option></select></label>
    <label>Draft {label} file<input aria-label={`Draft ${label} file`} type="file" disabled={disabled}
      onChange={event => { setFile(event.target.files?.[0] ?? null); event.target.value = ''; }} /></label>
    {file ? <div role="dialog" aria-label={`Confirm Draft ${label} import`}>
      <p>Import {file.name} into saved Node {nodeId}.</p>
      <p>This saves the file’s complete configuration to the central Draft and replaces all four local text groups. Clients and bindings remain unchanged. Explicit Push is still required.</p>
      {hasLocalEdits ? <p>Your unsaved local edits will be replaced.</p> : null}
      <button type="button" disabled={disabled} onClick={() => { onConfirm(file, format); setFile(null); }}>Import and save Draft</button>
      <button type="button" disabled={disabled} onClick={() => setFile(null)}>Cancel Draft import</button>
    </div> : null}
  </section>;
}

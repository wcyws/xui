import { useState } from 'react';

// Reference: 3x-ui 2730e4d071ae7d05225d44930463fccfa89b630e,
// OutboundsTab.importOutbounds / XrayPage.onSaveAll (GNU GPL v3).
// Selection and explicit submission are separate; XUI sends the original File
// and replaces a complete central Document instead of appending parsed JSON.
export function DraftImport({ nodeId, disabled, hasLocalEdits, onConfirm }: {
  nodeId: string; disabled: boolean; hasLocalEdits: boolean; onConfirm: (file: File) => void;
}) {
  const [file, setFile] = useState<File | null>(null);
  return <section aria-label="Draft JSON import">
    <label>Draft JSON file<input aria-label="Draft JSON file" type="file" disabled={disabled}
      onChange={event => { setFile(event.target.files?.[0] ?? null); event.target.value = ''; }} /></label>
    {file ? <div role="dialog" aria-label="Confirm Draft JSON import">
      <p>Import {file.name} into saved Node {nodeId}.</p>
      <p>This saves the file’s complete configuration to the central Draft and replaces all four local text groups. Clients and bindings remain unchanged. Explicit Push is still required.</p>
      {hasLocalEdits ? <p>Your unsaved local edits will be replaced.</p> : null}
      <button type="button" disabled={disabled} onClick={() => { onConfirm(file); setFile(null); }}>Import and save Draft</button>
      <button type="button" disabled={disabled} onClick={() => setFile(null)}>Cancel Draft import</button>
    </div> : null}
  </section>;
}

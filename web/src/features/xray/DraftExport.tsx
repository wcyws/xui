import { useEffect, useRef, useState } from 'react';
import type { ApiClient } from '../../api/ApiClient';
import type { ApiError, DraftExportFormat } from '../../api';
import { ErrorBlock } from '../../components';

/** Saved-source download has its own lifetime and never changes editor state. */
export function DraftExport({ client, nodeId, disabled }: { client: ApiClient; nodeId: string; disabled: boolean }) {
  const scope = useRef({ client, nodeId, key: 0, token: 0, mounted: true, busy: false });
  const abort = useRef<AbortController | null>(null);
  const [stored, setState] = useState<{ key: number; pending: boolean; error: ApiError | null }>({ key: 0, pending: false, error: null });
  if (scope.current.client !== client || scope.current.nodeId !== nodeId) {
    abort.current?.abort();
    scope.current = { client, nodeId, key: scope.current.key + 1, token: 0, mounted: true, busy: false };
  }
  const state = stored.key === scope.current.key ? stored : { pending: false, error: null };
  useEffect(() => {
    scope.current.mounted = true;
    return () => { scope.current.mounted = false; scope.current.token += 1; abort.current?.abort(); };
  }, []);

  async function download(format: DraftExportFormat) {
    const request = scope.current;
    if (disabled || request.busy || !request.mounted) return;
    request.busy = true;
    const token = ++request.token;
    setState({ key: request.key, pending: true, error: null });
    abort.current = new AbortController();
    const result = await client.exportNodeDraft(nodeId, abort.current.signal, format);
    if (scope.current !== request || !request.mounted || request.token !== token) return;
    if (result.ok) {
      // Directly reused from ControllerRecoveryPanel's original Blob download,
      // adapted from MHSanaei/3x-ui 2730e4d071ae7d05225d44930463fccfa89b630e,
      // frontend/src/utils/index.ts FileManager.downloadTextFile (GNU GPL v3).
      // The response Blob is the original attachment; no rebuilding or decoding.
      const url = URL.createObjectURL(result.value.blob);
      const link = document.createElement('a');
      link.href = url; link.download = result.value.filename;
      document.body.appendChild(link); link.click(); link.remove();
      URL.revokeObjectURL(url);
    }
    request.busy = false;
    abort.current = null;
    setState({ key: request.key, pending: false, error: result.ok ? null : result.error });
  }

  return <div>
    <button type="button" disabled={disabled || state.pending} onClick={() => download('json')}>Download saved Draft JSON</button>
    <button type="button" disabled={disabled || state.pending} onClick={() => download('yaml')}>Download saved Draft YAML</button>
    <p className="muted">Downloads the central saved Draft. Unsaved edits are not included.</p>
    {state.pending ? <p role="status">Downloading saved Draft…</p> : null}
    {state.error ? <ErrorBlock error={state.error} title="Saved Draft download failed" /> : null}
  </div>;
}

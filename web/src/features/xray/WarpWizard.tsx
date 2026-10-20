import { useEffect, useMemo, useRef, useState } from 'react';
import type { ApiClient, ApiError, WARPImportInput, WARPParameters } from '../../api';
import { readProxyOutbounds } from './outboundProxyFields';
import { appendWARPOutbound } from './warpFields';

type WARPClient = Pick<ApiClient, 'generateWARPParameters' | 'importWARPParameters'>;
const emptyAccount = (): WARPImportInput => ({ device_id: '', access_token: '', private_key: '' });

// The workspace owns local text and its shared formsEditKey. This component
// only holds an unsaved preparation and cancels requests on its input lifetime.
export function WarpWizard({ client, outboundsText, disabled, onSubmit, onPending }: {
  client: WARPClient; outboundsText: string; disabled: boolean;
  onSubmit: (text: string) => void; onPending: (pending: boolean) => void;
}) {
  const [opened, setOpened] = useState(false);
  const [source, setSource] = useState<'generate' | 'import'>('generate');
  const [input, setInput] = useState(emptyAccount);
  const [tag, setTag] = useState('');
  const [prepared, setPrepared] = useState<WARPParameters | null>(null);
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const request = useRef<AbortController | null>(null);
  const textError = useMemo(() => {
    try { readProxyOutbounds(outboundsText); return null; }
    catch (cause) { return cause instanceof Error ? cause.message : String(cause); }
  }, [outboundsText]);

  function invalidate() {
    const previous = request.current;
    request.current = null;
    previous?.abort();
    setPending(false);
    onPending(false);
    setPrepared(null);
    setError(null);
  }
  useEffect(() => {
    setOpened(false); setPrepared(null); setError(null); setInput(emptyAccount()); setPending(false);
    return () => {
      const previous = request.current;
      request.current = null;
      previous?.abort();
      onPending(false);
    };
  }, [client, outboundsText, disabled, onPending]);

  async function prepare() {
    if (disabled || request.current || textError) return;
    setPrepared(null); setError(null);
    const controller = new AbortController();
    request.current = controller;
    setPending(true); onPending(true);
    const result = await (source === 'generate' ? client.generateWARPParameters(controller.signal) :
      client.importWARPParameters(input, controller.signal));
    if (request.current !== controller) return;
    request.current = null;
    setPending(false); onPending(false);
    if (result.ok) setPrepared(result.value);
    else setError(result.error);
  }
  function cancel() {
    invalidate(); setInput(emptyAccount()); setTag(''); setOpened(false);
  }
  function download() {
    if (!prepared) return;
    const url = URL.createObjectURL(new Blob([JSON.stringify(prepared.account, null, 2)+'\n'], { type: 'application/json' }));
    try {
      const link = document.createElement('a');
      link.href = url; link.download = 'warp-account.json'; link.click();
    } finally { URL.revokeObjectURL(url); }
  }

  return <section className="inbound-xhttp" aria-label="WARP account parameters">
    <h3>Cloudflare WARP</h3>
    <p className="muted">Generate a free account or import an existing account. Prepare, Add locally, Save Draft and explicit Push are separate actions. Prepared parameters do not confirm a working tunnel.</p>
    {textError ? <p role="alert" className="draft-edit-error">Cannot add WARP: {textError} Original JSON is kept.</p> : null}
    <button type="button" disabled={disabled || !!textError || opened} onClick={() => setOpened(true)}>Prepare WARP outbound</button>
    {opened && !disabled && !textError ? <div role="dialog" aria-label="Prepare WARP outbound" className="inbound-xhttp-form">
      <label>Account source<select aria-label="WARP account source" value={source}
        onChange={(event) => { invalidate(); setSource(event.target.value as typeof source); }}>
        <option value="generate">Generate a free account</option><option value="import">Import an existing account</option>
      </select></label>
      {source === 'import' ? <>
        <p className="muted">Use the three fields from your account original. A WireGuard profile alone does not contain the account token and device ID.</p>
        {(['device_id', 'access_token', 'private_key'] as const).map((key) => <label key={key}>{key}
          <input aria-label={`WARP ${key}`} type={key === 'device_id' ? 'text' : 'password'} value={input[key]}
            autoComplete="off" spellCheck={false} onChange={(event) => {
              invalidate(); setInput((current) => ({ ...current, [key]: event.target.value }));
            }} />
        </label>)}
      </> : <p className="muted">Generate makes one explicit free Cloudflare registration. Download the account original for future Import.</p>}
      <button type="button" disabled={pending || (source === 'import' && Object.values(input).some((value) => value.trim() === ''))}
        onClick={prepare}>{source === 'generate' ? 'Generate WARP parameters' : 'Import WARP parameters'}</button>
      {pending ? <p role="status">Preparing WARP parameters…</p> : null}
      <p className="muted">Cancelling stops local waiting; registration may already have occurred. No automatic retry or account deletion.</p>
      {error ? <p role="alert" className="draft-edit-error">{error.message}{error.code ? ` · ${error.code}` : ''}
        {error.requestId ? ` · request_id: ${error.requestId}` : ''}</p> : null}
      {prepared ? <>
        <p role="status">WARP parameters prepared from {source === 'generate' ? 'generation' : 'your imported account'}. Not added, saved or applied.</p>
        {source === 'generate' ? <button type="button" onClick={download}>Download WARP account original</button> : null}
        <label>Tag<input aria-label="WARP outbound tag" value={tag} onChange={(event) => setTag(event.target.value)} /></label>
        <button type="button" disabled={tag === ''} onClick={() => {
          const text = appendWARPOutbound(outboundsText, tag, prepared.wireguard);
          cancel(); onSubmit(text);
        }}>Add WARP to local Draft</button>
      </> : null}
      <button type="button" onClick={cancel}>Cancel WARP preparation</button>
    </div> : null}
  </section>;
}

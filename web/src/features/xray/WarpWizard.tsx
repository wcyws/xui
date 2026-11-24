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

  return <section className="inbound-xhttp" aria-label="WARP 账户参数">
    <h3>Cloudflare WARP</h3>
    <p className="muted">生成免费账户或导入已有账户。准备参数、加入本地草稿、保存和下发分别执行；准备参数后仍需验证隧道。</p>
    {textError ? <p role="alert" className="draft-edit-error">无法添加 WARP： {textError} 已保留原始 JSON。</p> : null}
    <button type="button" disabled={disabled || !!textError || opened} onClick={() => setOpened(true)}>准备 WARP 出站</button>
    {opened && !disabled && !textError ? <div role="dialog" aria-label="准备 WARP 出站" className="inbound-xhttp-form">
      <label>账户来源<select aria-label="WARP 账户来源" value={source}
        onChange={(event) => { invalidate(); setSource(event.target.value as typeof source); }}>
        <option value="generate">生成免费账户</option><option value="import">导入已有账户</option>
      </select></label>
      {source === 'import' ? <>
        <p className="muted">请使用原账户文件中的三个字段。单独的 WireGuard 配置缺少账户令牌和设备 ID。</p>
        {(['device_id', 'access_token', 'private_key'] as const).map((key) => <label key={key}>{key}
          <input aria-label={`WARP ${key}`} type={key === 'device_id' ? 'text' : 'password'} value={input[key]}
            autoComplete="off" spellCheck={false} onChange={(event) => {
              invalidate(); setInput((current) => ({ ...current, [key]: event.target.value }));
            }} />
        </label>)}
      </> : <p className="muted">生成操作会向 Cloudflare 提交一次免费注册。请下载原账户文件，以便日后导入。</p>}
      <button type="button" disabled={pending || (source === 'import' && Object.values(input).some((value) => value.trim() === ''))}
        onClick={prepare}>{source === 'generate' ? '生成 WARP 参数' : '导入 WARP 参数'}</button>
      {pending ? <p role="status">正在准备 WARP 参数…</p> : null}
      <p className="muted">取消仅结束本地等待，注册可能已经发生。系统不会自动重试或删除账户。</p>
      {error ? <p role="alert" className="draft-edit-error">{error.message}{error.code ? ` · ${error.code}` : ''}
        {error.requestId ? ` · 请求 ID： ${error.requestId}` : ''}</p> : null}
      {prepared ? <>
        <p role="status">WARP 参数准备来源 {source === 'generate' ? '新注册账户' : '已导入账户'}。尚未添加、保存或应用。</p>
        {source === 'generate' ? <button type="button" onClick={download}>下载原 WARP 账户文件</button> : null}
        <label>标签<input aria-label="WARP 出站标签" value={tag} onChange={(event) => setTag(event.target.value)} /></label>
        <button type="button" disabled={tag === ''} onClick={() => {
          const text = appendWARPOutbound(outboundsText, tag, prepared.wireguard);
          cancel(); onSubmit(text);
        }}>将 WARP 加入本地草稿</button>
      </> : null}
      <button type="button" onClick={cancel}>取消准备 WARP</button>
    </div> : null}
  </section>;
}

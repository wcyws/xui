// Default VLESS/TCP/no TLS and editable port adapted from 3x-ui buildAddModeValues
// (MHSanaei/3x-ui @26737945, GPL-3.0, see ../../LICENSE.3x-ui).
import { useState } from 'react';
import { stringify } from 'lossless-json';
import type { ApiClient, ApiError, DraftCore } from '../../api';
import { ErrorBlock } from '../../components';
import { appendInbound } from './inboundCreateFields';
import { appendOutbound } from './outboundCreateFields';
import { readXHTTPInbounds } from './xhttpFields';
import { readProxyOutbounds } from './outboundProxyFields';

export function FirstXraySetup({client, nodeId, disabled, onChange}: {
  client: ApiClient; nodeId: string; disabled: boolean;
  onChange: (inbounds: string, outbounds: string, core: DraftCore) => void;
}) {
  const [version, setVersion] = useState('');
  const [versions, setVersions] = useState<string[] | null>(null);
  const [api, setAPI] = useState('');
  const [port, setPort] = useState(() => String(10000 + Math.floor(Math.random() * 50001)));
  const [listen, setListen] = useState('0.0.0.0');
  const [tag, setTag] = useState('vless-in');
  const [reading, setReading] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  async function readInstalled() {
    setReading(true);
    const result = await client.getInstalledCoreFiles(nodeId, 'xray');
    setReading(false);
    setError(result.ok ? null : result.error);
    if (!result.ok) { setVersions(null); return; }
    const verified = result.value.files.filter(file => file.state === 'verified' && file.actual_version);
    const choices = [...new Set(verified.map(file => file.actual_version!))];
    setVersions(choices);
    const loaded = verified.find(file => file.path === result.value.legacy_xray_path?.path);
    if (loaded || choices.length === 1) setVersion(loaded?.actual_version ?? choices[0]);
  }
  function useSettings() {
    const outbounds = appendOutbound('[]', 'freedom', 'direct');
    const inbound = readXHTTPInbounds(appendInbound('[]', {tag, port:Number(port), protocol:'vless', transport:'raw', security:'none', decryption:'none', flow:''}))[0];
    onChange(stringify([{...inbound, listen, default_outbound_id:readProxyOutbounds(outbounds)[0].id}], null, 2)!, outbounds,
      {core_type:'xray', target_version:version.trim(), api_address:api.trim()});
  }
  return <fieldset className="advanced-panel" disabled={disabled || reading}>
    <legend>首次配置 · Xray</legend>
    <div className="core-settings__fields">
      <label>目标 Xray 版本<input value={version} list="first-xray-versions" onChange={e => setVersion(e.target.value)} /></label>
      <datalist id="first-xray-versions">{versions?.map(v => <option key={v}>{v}</option>)}</datalist>
      <button type="button" onClick={readInstalled}>{reading ? '正在核验…' : '读取此节点已安装版本'}</button>
      {versions ? <p>{versions.length ? '已核验文件版本：' + versions.join('、') : '未找到已核验的 Xray 版本。'}</p> : null}
      {error ? <ErrorBlock error={error} title="版本核验失败" /> : null}
      <label>节点管理 API 地址<input placeholder="填写初始化时设置的回环地址和端口" value={api} onChange={e => setAPI(e.target.value)} /></label>
      <label>入站标签<input value={tag} onChange={e => setTag(e.target.value)} /></label>
      <label>监听地址<input value={listen} onChange={e => setListen(e.target.value)} /></label>
      <label>监听端口<input type="number" min="1" max="65535" value={port} onChange={e => setPort(e.target.value)} /></label>
    </div>
    <p>VLESS · TCP · 无 TLS · 直接出站</p>
    <button type="button" disabled={!version.trim() || !api.trim() || !listen.trim() || !tag.trim() || !/^\d+$/.test(port) || +port < 1 || +port > 65535} onClick={useSettings}>使用这组设置</button>
  </fieldset>;
}

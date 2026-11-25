import type { SavedObservation } from '../../api';

export function isHistoricalObservation(receivedAt: string, readAt: string): boolean {
  return Date.parse(readAt) - Date.parse(receivedAt) > 90_000;
}

export function hasSingBoxObservation(observation: SavedObservation | null | undefined): observation is SavedObservation {
  return !!observation && (observation.sing_box_runtime !== undefined || observation.sing_box_instance_traffic !== undefined);
}

const runtimeErrors = new Map([
  ['section_failed', '独立受管运行观察失败。'],
  ['identity_unavailable', '独立受管运行观察的节点归属不可确认。'],
  ['generation_mismatch', '独立受管运行观察与实例流量观察代际不一致，不能确认共同运行版本。'],
]);

// Both saved-detail consumers prefer a trusted instance's own version and
// Node time. An independent runtime observation carries no Node timestamp.
export function SingBoxRuntimeVersion({ observation }: { observation: SavedObservation }) {
  const runtime = observation.sing_box_runtime;
  const instance = observation.sing_box_instance_traffic;
  const sample = instance?.error === null ? instance.value : null;
  const independent = runtime?.error === null ? runtime.value : null;
  const conflict = runtime?.error === 'generation_mismatch';
  const version = conflict ? null : sample?.core_version ?? independent?.core_version;
  return <section aria-label="sing-box 运行版本观察">
    <p>采样时运行版本：{version ? `sing-box ${version}` : '未取得'}</p>
    {sample ? <p>{conflict ? `实例流量观察：sing-box ${sample.core_version}` : '来源：实例流量观察'} · 节点采样（UTC） <time dateTime={sample.observed_at}>{sample.observed_at}</time></p> :
      independent ? <p>来源：独立受管运行观察 · 该段未记录节点采样时刻。</p> : null}
    {runtime?.error ? <p>{runtimeErrors.get(runtime.error)}</p> : !runtime && !sample ? <p>已保存观察中缺少独立受管运行版本。</p> : null}
  </section>;
}

export function SingBoxInstanceTraffic({ section }: { section: SavedObservation['sing_box_instance_traffic'] }) {
  if (section === undefined) return null;
  if (section === null) return <p>内核实例流量尚未采集</p>;
  if (section.error !== null || section.value === null) return <p>内核实例流量采集失败</p>;
  const { upload_bytes, download_bytes, observed_at } = section.value;
  return <section aria-label="内核实例流量">
    <dl className="node-traffic">
      <div><dt>内核实例上传</dt><dd>{upload_bytes} B</dd></div>
      <div><dt>内核实例下载</dt><dd>{download_bytes} B</dd></div>
      <div><dt>节点采样（UTC）</dt><dd><time dateTime={observed_at}>{observed_at}</time></dd></div>
    </dl>
  </section>;
}

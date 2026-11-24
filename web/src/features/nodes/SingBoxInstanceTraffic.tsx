import type { SavedObservation } from '../../api';

export function isHistoricalObservation(receivedAt: string, readAt: string): boolean {
  return Date.parse(readAt) - Date.parse(receivedAt) > 90_000;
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

import type { StaticExportRow } from '../../api/types';

const statusLabels = { exportable: '可导出', blocked: '已阻止', unsupported: '暂不支持' };
const runtimeLabels = {
  unknown: '未知', observed_allow: '观测到允许访问', observed_block: '观测到访问受限',
  source_mismatch: '与来源版本不一致', unapplied: '尚未应用',
};
const usageLabels: Record<string, string> = {
  sum_in_out: '收发流量之和', max_in_out: '收发流量中的较大值', outbound_only: '仅计出站流量',
};

export function ExportRowSummary({ row }: { row: StaticExportRow }) {
  const source = row.source?.kind === 'applied' ? '已应用版本' : row.source ? '已保存草稿' : '无来源记录';
  const changed = row.identity.changed_since_source;
  const eligible = row.center_b.eligible;
  return <>
    <h4>{row.label} · {statusLabels[row.status]}</h4>
    <p>来源：{source} · {row.source?.unapplied ? `草稿版本 ${row.source.draft_version}，尚未应用` : row.source?.revision_id ?? '无修订号'}。节点运行状态：{runtimeLabels[row.runtime.state]}。</p>
    <p>身份自来源版本后已变更：{changed === null ? '未知' : changed ? '是' : '否'}。当前绑定：{row.binding.present ? `${row.binding.enabled ? '启用' : '停用'}，${row.binding.selected ? '已分配' : '未分配'}` : '无'}。</p>
    <p>中心客户端额度 B：{eligible === null ? '未知' : eligible ? '可使用' : '不可使用'} {row.center_b.reason}。中心节点额度 A：{row.center_a ? `${row.center_a.quota_bytes} 字节（${usageLabels[row.center_a.usage_mode] ?? row.center_a.usage_mode}）` : '未知'}。</p>
  </>;
}

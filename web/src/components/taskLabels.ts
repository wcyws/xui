// Only translate known task metadata at its display sites. IDs, logs and payloads
// may contain arbitrary user or provider data.
const taskStates: Record<string, string> = {
  queued: '排队中', pending: '待执行', running: '执行中', succeeded: '成功', failed: '失败',
  skipped: '已跳过', canceled: '已取消', cancelled: '已取消', unknown: '未知',
  restored: '已恢复', partial: '部分完成',
  applied: '已应用', completed: '已完成', apply: '应用中', ready: '已就绪', not_ready: '未就绪',
  applicable: '适用', not_applicable: '不适用', complete: '已完成', source: '来源',
  upload: '上传', probe: '探测', download: '下载', verify: '核验', binding: '节点绑定', dependencies: '依赖检查',
  'reconcile-limits': '同步流量限制', 'verify-assets': '核验安装文件',
  observe_before: '读取变更前状态', check_support: '核对执行条件', write_runtime: '设置运行参数',
  observe_after: '回读运行参数', write_persistence: '写入持久文件', read_persistence: '回读持久文件',
  'management-preflight': '核对原管理组件', 'management-agent-publish': '替换 Agent 文件',
  'management-agent-restart': '重启 Agent', 'management-agent-health': '核验新 Agent',
  'management-cli-publish': '替换 CLI 文件', 'management-readback': '核验更新结果',
  'node.push': '下发节点配置', 'relay.deploy': '部署中转', 'node.bootstrap': '初始化节点管理环境',
  'node.custom.command': '执行自定义命令', 'node.probe': '探测节点', 'node.dd': '重装节点系统',
  'node.core.install': '安装代理内核', 'node.traffic.reset': '重置节点流量', 'node.reboot': '重启节点',
  'node.management.update': '更新节点管理组件',
  'node.system.upgrade': '升级节点系统', 'node.kernel.default': '设置默认系统内核', 'node.kernel.install': '安装系统内核',
  'node.apt.update': '更新软件包索引', 'node.network.tuning': '调整网络参数', 'node.provider.cleanup': '清理服务商组件',
  'node.network.route-tuning.apply': '应用 TCP 线路参数', 'node.network.route-tuning.restore': '恢复 TCP 线路原值',
  'certificate.issue': '签发证书', 'certificate.renew': '续签证书', 'cloudflare.dns.upsert': '保存 DNS 记录',
  'cloudflare.dns.proxy': '调整 DNS 代理', 'node.restore': '恢复节点', 'controller.restore': '恢复管理中心',
  unavailable: '不可用', offline: '离线', healthy: '正常', stale: '已过期',
};

export const taskFieldLabels = {
  id: '任务 ID', kind: '类型', node_id: '节点 ID', status: '状态', phase: '阶段',
  progress: '进度', created_at: '创建时间', updated_at: '更新时间', payload: '任务数据',
};

export function stateLabel(value: string) {
  return Object.hasOwn(taskStates, value) ? taskStates[value] : value;
}

const taskRecordKinds: Record<string, string> = {
  'node.onboard': '接入节点',
  'node.onboard.download-recovery': '继续下载并安装管理组件',
  'node.onboard.password-policy': '继续关闭 SSH 密码登录',
  'node.command.template': '运行预设命令模板',
  'client.traffic.reset': '重置用户流量周期',
};

export function taskRecordKindLabel(kind: string) {
  if (Object.hasOwn(taskRecordKinds, kind)) return taskRecordKinds[kind];
  return Object.hasOwn(taskStates, kind) ? stateLabel(kind) : '未知任务类型';
}

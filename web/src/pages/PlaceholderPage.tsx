import { PageHeader } from '../components';

export function PlaceholderPage() {
  return <div className="page">
    <PageHeader title="导出" subtitle="选择数据来源，在对应工作区导出。" />
    <nav className="workflow-links" aria-label="导出入口">
      <a href="/clients"><strong>用户订阅</strong><span>打开用户清单，选择节点绑定后导出订阅或汇总为 ZIP 文件</span></a>
      <a href="/xray"><strong>节点配置草稿</strong><span>选择节点后导出已保存的草稿</span></a>
    </nav>
  </div>;
}

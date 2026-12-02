import { Link, useLocation } from 'react-router-dom';
import { ErrorBlock, Spinner } from '../../components';
import { stateLabel } from '../../components/taskLabels';
import { nodeWorkspaceUrl } from './nodeWorkspace';
import { useTaskRecords } from '../../hooks/useApiData';

export function NodeDeploymentResults({ nodeId }: {nodeId: string}) {
  const { data, loading, error } = useTaskRecords();
  const location = useLocation();
  const tasks = data?.filter(t => t.node_id === nodeId && (t.kind === 'node.push' || t.kind === 'relay.deploy'));
  return <section className="panel"><h2>部署结果</h2>
    {loading ? <Spinner label="正在读取任务…" /> : error ? <ErrorBlock title="读取部署任务失败" error={error} /> :
      tasks?.length ? <ul>{tasks.map(task => <li key={task.id}><Link to={'/tasks?task_id='+encodeURIComponent(task.id)} state={{ fleet:location.search }}>{task.id}</Link> · {stateLabel(task.status)} · {stateLabel(task.phase)}</li>)}</ul> :
        <p>中心最近 20 条任务中没有此节点的下发记录。</p>}
    <nav className="workflow-links" aria-label="核对节点部署">
      <Link to={nodeWorkspaceUrl(nodeId, 'detail', new URLSearchParams(location.search))}>查看此节点的持久运行确认</Link>
      <Link to={'/deployments?node_id=' + encodeURIComponent(nodeId)}>打开此节点的部署应用</Link>
    </nav>
  </section>;
}

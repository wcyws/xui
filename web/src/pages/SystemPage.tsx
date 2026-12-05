/** Controller recovery plus management of an explicitly selected persisted Node. */

import { useEffect, useRef, useState } from 'react';
import { useAsync } from '../hooks/useAsync';
import { useAvailableKernels, useKernelDefault, useSystemNodes } from '../hooks/useApiData';
import { useApiClient } from '../api';
import type { ApiClient } from '../api/ApiClient';
import type { ApiError, TaskRecord } from '../api';
import type { AsyncState } from '../hooks/useAsync';
import type { KernelPackage, KernelDefaultEntry, KernelDefaultState, NodeSummary } from '../api/types';
import { EmptyState, ErrorBlock, PageHeader, Spinner } from '../components';
import { nodeWorkspaceUrl } from '../features/nodes/nodeWorkspace';
import { KernelDefaultPanel, type KernelDefaultControl } from '../features/system/KernelDefaultPanel';
import { SystemUpgradePanel, type SystemUpgradeControl } from '../features/system/SystemUpgradePanel';
import type { SystemUpgradeMode } from '../api/types';
import { CustomCommandPanel, type CustomCommandControl } from '../features/system/CustomCommandPanel';
import { CoreServiceLogsPanel } from '../features/system/CoreServiceLogsPanel';
import { CommandTemplatesPanel, type CommandTemplatesControl } from '../features/system/CommandTemplatesPanel';
import type { CommandTemplate, CommandTemplateInput, CommandTemplatePreview } from '../api/types';
import { CommandPresetsPanel, type CommandPresetDeleteReviewControl } from '../features/system/CommandPresetsPanel';
import { NodeRebootPanel, type NodeRebootControl } from '../features/system/NodeRebootPanel';
import { RouteTuningPanel } from '../features/system/RouteTuningPanel';
import { NetworkTuningPanel, type NetworkTuningControl } from '../features/system/NetworkTuningPanel';
import type { NetworkTuningPreset, CleanupSelection, CleanupPlan } from '../api/types';
import { ProviderCleanupPanel, type ProviderCleanupControl } from '../features/system/ProviderCleanupPanel';
import { ControllerRecoveryPanel } from '../features/system/ControllerRecoveryPanel';
import { NodeRecoveryPanel } from '../features/system/NodeRecoveryPanel';
import { NodeDDPanel, readNodeDDResult, nodeDDNeedsLossConfirmation, nodeDDRelease, type NodeDDControl, type NodeDDReview } from '../features/system/NodeDDPanel';
import type { NodeDDCoreVersion, NodeDDInput } from '../api/types';
import type { ReactNode } from 'react';

// React adaptation of 1Panel-dev/1Panel terminal/index.vue and setting/snapshot/index.vue (e7ef3574).
// Copyright 1Panel contributors. GPL-3.0, see ../LICENSE.1panel.
const nodeOperations = [
  ['commands', '快捷命令与执行'],
  ['templates', '受控命令模板'],
  ['logs', '代理内核服务日志'],
  ['apt', '刷新软件包索引'],
  ['kernel-install', '安装内核'],
  ['kernel-default', '默认启动内核'],
  ['upgrade', '系统包升级'],
  ['reboot', '重启节点'],
  ['network', '单机网络调优'],
  ['cleanup', '组件清理'],
  ['dd', 'DD 重装'],
  ['node-recovery', '节点备份与恢复'],
] as const;

type SystemOperation = typeof nodeOperations[number][0] | 'controller-recovery' | 'route-tuning';

export interface SystemPageViewProps {
  controllerRecovery?: ReactNode;
  nodeRecovery?: ReactNode;
  coreServiceLogs?: ReactNode;
  nodes: AsyncState<NodeSummary[]>;
  kernels: AsyncState<KernelPackage[] | null>;
  fixedNode?: boolean;
  selectedNodeId: string;
  nodeAccess: { kind: 'pending' | 'unmanaged' } | { kind: 'error'; error: ApiError } | null;
  operation?: SystemOperation | null;
  onOperationChange: (operation: SystemOperation | null) => void;
  onNodeChange: (nodeId: string) => void;
  onRefresh: () => void;
  apt?: { pending: boolean; error: ApiError | null; task: TaskRecord | null; onStart: () => void };
  install?: { pending: boolean; selection: KernelPackage | null; confirming: boolean; error: ApiError | null; task: TaskRecord | null; onSelect: (selection: KernelPackage) => void; onReview: () => void; onCancel: () => void; onConfirm: () => void };
  kernelDefault?: { state: AsyncState<KernelDefaultState | null>; control: KernelDefaultControl };
  reboot?: NodeRebootControl;
  upgrade?: SystemUpgradeControl;
  customCommand?: CustomCommandControl;
  commandPresets?: ReactNode;
  commandTemplates?: CommandTemplatesControl;
  networkTuning?: NetworkTuningControl;
  routeTuning?: ReactNode;
  providerCleanup?: ProviderCleanupControl;
  nodeDD?: NodeDDControl;
}

export function SystemPageView({
  controllerRecovery,
  nodeRecovery,
  coreServiceLogs,
  nodes,
  kernels,
  selectedNodeId, fixedNode, nodeAccess,
  operation = null, onOperationChange,
  onNodeChange,
  onRefresh,
  apt,
  install,
  kernelDefault,
  reboot,
  upgrade,
  customCommand,
  commandPresets,
  commandTemplates,
  networkTuning,
  routeTuning,
  providerCleanup,
  nodeDD,
}: SystemPageViewProps) {
  const listedNode = !nodes.loading && !nodes.error ? nodes.data?.find((node) => node.id === selectedNodeId) : undefined;
  const selectedNode = nodeAccess ? undefined : listedNode;
  const globalOperation = operation === 'controller-recovery' || operation === 'route-tuning';
  const nodeListStatus = <>
    {nodes.loading ? <Spinner label="正在读取节点…" /> : null}
    {nodes.error ? <ErrorBlock error={nodes.error} title="节点列表读取失败" /> : null}
    {nodes.data?.length === 0 ? <EmptyState>尚未添加节点。</EmptyState> : null}
    {fixedNode && nodes.data && !selectedNode && nodes.data.length > 0 ? <EmptyState>节点不存在。</EmptyState> : null}
  </>;

  return (
    <div className="page system-workspace">
      <PageHeader
        title={fixedNode ? '节点运维' : '系统维护'}
        subtitle={fixedNode && selectedNode ? `${selectedNode.alias} · ${selectedNode.host}:${selectedNode.sshPort}` : undefined}
        actions={
          listedNode && !globalOperation ? (
            <button className="link-button" type="button" onClick={onRefresh}>
              刷新
            </button>
          ) : null
        }
      />

      {!fixedNode ? <nav className="system-scopes" aria-label="系统维护范围">
        <button type="button" aria-pressed={!globalOperation} onClick={() => onOperationChange(null)}>节点运维</button>
        <button type="button" aria-pressed={operation === 'controller-recovery'} onClick={() => onOperationChange('controller-recovery')}>中心备份与恢复</button>
        <button type="button" aria-pressed={operation === 'route-tuning'} onClick={() => onOperationChange('route-tuning')}>TCP 线路调优</button>
      </nav> : null}

      {operation === 'controller-recovery' ? controllerRecovery : null}
      {operation === 'route-tuning' ? routeTuning ?? nodeListStatus : null}
      {!globalOperation ? nodeListStatus : null}

      {!globalOperation && !fixedNode && nodes.data?.length ? (
        <section className="panel system-target">
          <label htmlFor="system-node">选择节点</label>
          <select
            id="system-node"
            value={selectedNodeId}
            onChange={(event) => onNodeChange(event.target.value)}
          >
            <option value="">请选择节点</option>
            {nodes.data.map((node) => (
              <option key={node.id} value={node.id}>
                {node.alias} · {node.host}:{node.sshPort}
              </option>
            ))}
          </select>
        </section>
      ) : null}

      {!globalOperation && listedNode && nodeAccess ? <section className="panel" aria-label="所选节点的运维资格">
        <h2>{listedNode.alias} · {listedNode.host}:{listedNode.sshPort}</h2>
        {nodeAccess.kind === 'pending' && <Spinner label="正在核对节点接入资格…" />}
        {nodeAccess.kind === 'error' && <ErrorBlock error={nodeAccess.error} title="接入资格读取失败，请刷新重查" />}
        {nodeAccess.kind === 'unmanaged' && <p>此节点待完成接入。<a href={nodeWorkspaceUrl(listedNode.id, 'connection', new URLSearchParams())}>打开节点连接与接入</a></p>}
      </section> : null}

      {!operation && (selectedNode || !fixedNode) ? <section className="panel">
        <h2>运维事项</h2>
        <div className="system-operations">
          {nodeOperations.filter(([key]) => selectedNode || key === 'commands').map(([key, label]) => (
            <button key={key} type="button" onClick={() => onOperationChange(key)}>{selectedNode ? label : '自存命令'}</button>
          ))}
        </div>
      </section> : null}

      {operation && !globalOperation ? <div className="system-operation">
        <button type="button" onClick={() => onOperationChange(null)}>返回运维事项</button>

        {operation === 'commands' ? <>
          {selectedNode && customCommand ? <CustomCommandPanel node={selectedNode} control={customCommand} /> : null}
          {commandPresets}
        </> : null}
        {selectedNode ? <>
        {operation === 'logs' ? coreServiceLogs : null}
        {operation === 'node-recovery' ? nodeRecovery : null}
        {operation === 'dd' && nodeDD ? <NodeDDPanel node={selectedNode} control={nodeDD} /> : null}
        {operation === 'cleanup' && providerCleanup ? <ProviderCleanupPanel node={selectedNode} control={providerCleanup} /> : null}
        {operation === 'templates' && commandTemplates ? <CommandTemplatesPanel node={selectedNode} control={commandTemplates} /> : null}
        {operation === 'network' && networkTuning ? <NetworkTuningPanel node={selectedNode} control={networkTuning} /> : null}
        {operation === 'upgrade' && upgrade ? <SystemUpgradePanel node={selectedNode} control={upgrade} /> : null}
        {operation === 'kernel-default' && kernelDefault ? <KernelDefaultPanel node={selectedNode} state={kernelDefault.state} control={kernelDefault.control} /> : null}
        {operation === 'reboot' && reboot ? <NodeRebootPanel node={selectedNode} control={reboot} /> : null}

        {operation === 'apt' && selectedNode && apt ? (
          <section className="panel">
            <h2>刷新 apt 索引</h2>
            <p>{selectedNode.alias} · {selectedNode.id} · {selectedNode.host}:{selectedNode.sshPort}</p>
            <p>显式刷新此节点的 apt 软件包索引。执行结果和警告见原任务；随后可手动 Refresh 读取内核列表。</p>
            <button type="button" disabled={apt.pending} onClick={apt.onStart}>{apt.pending ? '正在提交…' : '刷新 apt 索引'}</button>
            {apt.error ? <><ErrorBlock error={apt.error} title="未确认任务接受" /><p>结果可能未知；页面不会自动重发。请先检查原任务记录，再自行决定。</p></> : null}
          </section>
        ) : null}
        {operation === 'apt' && apt?.task ? <section className="panel"><p>任务已接受：{apt.task.node_id} · {apt.task.kind}</p><a href={`/tasks?task_id=${encodeURIComponent(apt.task.id)}`}>查看原任务 {apt.task.id}</a><p>接受不等于执行完成；任务中保留实际输出和结果。</p></section> : null}

        {operation === 'kernel-install' ? <>
          {selectedNodeId && kernels.loading ? (
            <Spinner label="正在读取可用内核…" />
          ) : null}
          {selectedNodeId && kernels.error ? (
            <ErrorBlock error={kernels.error} title="可用内核读取失败" />
          ) : null}

          {selectedNodeId && kernels.data && kernels.data.length === 0 ? (
            <EmptyState>暂无可用内核。</EmptyState>
          ) : null}

          {selectedNodeId && selectedNode && kernels.data && kernels.data.length > 0 ? (
            <section className="panel">
              <div className="panel__head">
                <h2>可用内核 · {selectedNode.alias}</h2>
              </div>
              <table className="kernel-table">
                <thead>
                  <tr>
                    <th>名称</th>
                    <th>版本</th>
                    <th>架构</th>
                    {install ? <th>选择</th> : null}
                  </tr>
                </thead>
                <tbody>
                  {kernels.data.map((kernel) => (
                    <tr key={`${kernel.name}-${kernel.version}-${kernel.architecture}`}>
                      <td className="mono">{kernel.name}</td>
                      <td>{kernel.version}</td>
                      <td>{kernel.architecture}</td>
                      {install ? <td><button type="button" disabled={install.pending || kernels.loading || !!kernels.error || nodes.loading || !!nodes.error} onClick={() => install.onSelect(kernel)}>{install.selection === kernel ? '已选择' : '选择内核'}</button></td> : null}
                    </tr>
                  ))}
                </tbody>
              </table>
            </section>
          ) : null}
          {selectedNode && install?.selection && !kernels.loading && !kernels.error ? <section className="panel">
            <h2>安装具体内核包</h2>
            <p>{selectedNode.alias} · {selectedNode.id}</p>
            <p className="mono">{install.selection.name} · {install.selection.version} · {install.selection.architecture}</p>
            <button type="button" disabled={install.pending || nodes.loading || !!nodes.error} onClick={install.onReview}>核对安装影响</button>
            {install.confirming ? <div role="dialog" aria-label="确认安装内核">
              <p>目标：{selectedNode.alias} · {selectedNode.host}:{selectedNode.sshPort} · {selectedNode.id}</p>
              <p>{install.selection.name} · {install.selection.version} · {install.selection.architecture}</p>
              <p>将安装此精确版本及所需依赖，生成 initramfs 并执行 Debian 标准 hooks，启动菜单可能更新。安装不会自动改变当前运行内核。</p>
              <button type="button" disabled={install.pending} onClick={install.onCancel}>取消</button>
              <button type="button" disabled={install.pending || nodes.loading || !!nodes.error} onClick={install.onConfirm}>{install.pending ? '正在提交…' : '确认安装'}</button>
            </div> : null}
          </section> : null}
          {install?.error ? <section className="panel"><ErrorBlock error={install.error} title="未确认安装任务接受" /><p>结果可能未知；先查看任务记录，页面不会自动重发。</p></section> : null}
          {install?.task ? <section className="panel"><p>任务已接受：{install.task.node_id} · {install.task.kind}</p><a href={`/tasks?task_id=${encodeURIComponent(install.task.id)}`}>查看原安装任务 {install.task.id}</a><p>接受不等于安装完成；以任务中的真实输出和 dpkg 安装观察为准。</p></section> : null}
        </> : null}
        </> : null}
      </div> : null}
    </div>
  );
}

export function SystemPage({ nodeId }: { nodeId?: string } = {}) {
  const client = useApiClient();
  const [operation, setOperation] = useState<SystemOperation | null>(null);
  const operationVersion = useRef(0);
  const openVersion = operationVersion.current;
  const [refreshKey, setRefreshKey] = useState(0);
  const [routeConfirmationVersion, setRouteConfirmationVersion] = useState(0);
  const invalidateRouteConfirmation = () => setRouteConfirmationVersion(version => version + 1);
  const nodes = useSystemNodes(refreshKey);
  const [selection, setSelection] = useState({ source: client, id: '' });
  const selectedNodeId = nodeId ?? (selection.source === client ? selection.id : '');
  const listedNode = !nodes.loading && !nodes.error ? nodes.data?.find((n) => n.id === selectedNodeId) : undefined;
  // The fixed-node route has already checked the same provider in NodeTool.
  const access = useAsync(client, async source => {
    const result = !nodeId && selectedNodeId ? await source.getPasswordPolicy(selectedNodeId) : null;
    return { ok: true, value: { source, selection, refreshKey, result } };
  }, [client, nodeId, selection, refreshKey]);
  const policy = access.data?.source === client && access.data.selection === selection &&
    access.data.refreshKey === refreshKey ? access.data.result : null;
  const nodeAccess: SystemPageViewProps['nodeAccess'] = !listedNode || nodeId ? null :
    access.error ? { kind: 'error', error: access.error } :
    !policy ? { kind: 'pending' } : !policy.ok ? { kind: 'error', error: policy.error } :
    policy.value.workspace ? null : { kind: 'unmanaged' };
  const selectedNode = nodeAccess ? undefined : listedNode;
  const kernels = useAvailableKernels(operation === 'kernel-install' ? selectedNode?.id : undefined, refreshKey);
  const kernelDefault = useKernelDefault(operation === 'kernel-default' ? selectedNode?.id : undefined, refreshKey);
  const [aptState, setAptState] = useState<{ source: ApiClient; pending: boolean; error: ApiError | null; task: TaskRecord | null }>(() => ({ source: client, pending: false, error: null, task: null }));
  const current = useRef({ client, selectedNodeId, mounted: true, generation: 0 });
  if (current.current.client !== client || current.current.selectedNodeId !== selectedNodeId) {
    current.current = { client, selectedNodeId, mounted: true, generation: current.current.generation + 1 };
  }
  const generation = current.current.generation;
  const isOpen = (expected: SystemOperation) => current.current.mounted && current.current.client === client &&
    current.current.generation === generation && operation === expected && operationVersion.current === openVersion;
  const [kernelSelection, setKernelSelection] = useState<{ generation: number; list: KernelPackage[] | null; value: KernelPackage; confirming: boolean } | null>(null);
  const [installState, setInstallState] = useState<{ source: ApiClient; error: ApiError | null; task: TaskRecord | null }>({ source: client, error: null, task: null });
  const selectedKernel = kernelSelection?.generation === current.current.generation && kernelSelection?.list === kernels.data && !kernels.loading && !kernels.error ? kernelSelection : null;
  const installCurrent = useRef({ selectedKernel, selectedNode });
  installCurrent.current = { selectedKernel, selectedNode };
  const [defaultSelection, setDefaultSelection] = useState<{ generation: number; read: KernelDefaultState; value: KernelDefaultEntry; confirming: boolean } | null>(null);
  const [defaultTask, setDefaultTask] = useState<{ source: ApiClient; error: ApiError | null; task: TaskRecord | null }>({ source: client, error: null, task: null });
  const selectedDefault = defaultSelection?.generation === current.current.generation && defaultSelection?.read === kernelDefault.data && !kernelDefault.loading && !kernelDefault.error && kernelDefault.data?.node_id === selectedNode?.id && kernelDefault.data?.status === 'ready' ? defaultSelection : null;
  const defaultCurrent = useRef({ selectedDefault, selectedNode });
  defaultCurrent.current = { selectedDefault, selectedNode };
  const [rebootSelection, setRebootSelection] = useState<{ generation: number; node: NodeSummary; list: NodeSummary[] } | null>(null);
  const [rebootState, setRebootState] = useState<{ source: ApiClient; error: ApiError | null; task: TaskRecord | null }>({ source: client, error: null, task: null });
  const selectedReboot = rebootSelection?.generation === current.current.generation && rebootSelection?.node === selectedNode && rebootSelection?.list === nodes.data ? rebootSelection : null;
  const rebootCurrent = useRef({ selectedReboot, selectedNode });
  rebootCurrent.current = { selectedReboot, selectedNode };
  const [upgradeMode, setUpgradeMode] = useState<{ generation: number; mode: SystemUpgradeMode | '' }>({ generation: 0, mode: '' });
  const mode = upgradeMode.generation === current.current.generation ? upgradeMode.mode : '';
  const [upgradeSelection, setUpgradeSelection] = useState<{ generation: number; node: NodeSummary; list: NodeSummary[]; mode: SystemUpgradeMode } | null>(null);
  const [upgradeState, setUpgradeState] = useState<{ source: ApiClient; error: ApiError | null; task: TaskRecord | null }>({ source: client, error: null, task: null });
  const selectedUpgrade = upgradeSelection?.generation === current.current.generation && upgradeSelection?.node === selectedNode && upgradeSelection?.list === nodes.data && upgradeSelection?.mode === mode ? upgradeSelection : null;
  const upgradeCurrent = useRef({ selectedUpgrade, selectedNode });
  upgradeCurrent.current = { selectedUpgrade, selectedNode };
  const [templateCatalog, setTemplateCatalog] = useState<{ source: ApiClient; templates: CommandTemplate[] | null; loading: boolean; error: ApiError | null }>({ source: client, templates: null, loading: true, error: null });
  useEffect(() => {
    if (operation !== 'templates' || !selectedNode) return;
    let active = true;
    setTemplateCatalog({ source: client, templates: null, loading: true, error: null });
    void client.listCommandTemplates().then(result => {
      if (active) setTemplateCatalog({ source: client, templates: result.ok ? result.value : null, loading: false, error: result.ok ? null : result.error });
    });
    return () => { active = false; };
  }, [client, operation, selectedNode?.id]);
  type TemplateForm = { generation: number; id: string; params: Record<string, string> };
  const [templateForm, setTemplateForm] = useState<TemplateForm>({ generation: 0, id: '', params: {} });
  const form = templateForm.generation === current.current.generation ? templateForm : { generation: current.current.generation, id: '', params: {} };
  const templateToken = useRef(0);
  const templatePrivate = useRef<CommandTemplateInput | null>(null);
  type TemplateReview = { source: ApiClient; node: NodeSummary; list: NodeSummary[]; generation: number; token: number; input: CommandTemplateInput; target: NodeSummary; preview: CommandTemplatePreview };
  const [templateReview, setTemplateReview] = useState<TemplateReview | null>(null);
  const [templateState, setTemplateState] = useState<{ source: ApiClient; reading: boolean; error: ApiError | null; task: TaskRecord | null }>({ source: client, reading: false, error: null, task: null });
  const templateContext = useRef({ source: client, node: selectedNode, list: nodes.data, generation: current.current.generation, form });
  templateContext.current = { source: client, node: selectedNode, list: nodes.data, generation: current.current.generation, form };
  const selectedTemplate = templateReview?.source === client && templateReview.node === selectedNode && templateReview.list === nodes.data && templateReview.generation === current.current.generation && templateReview.token === templateToken.current ? templateReview : null;
  const templateCurrent = useRef(selectedTemplate); templateCurrent.current = selectedTemplate;
  const clearPrivateTemplate = () => {
    if (templatePrivate.current) { delete templatePrivate.current.params.password; templatePrivate.current = null; }
  };
  const invalidateTemplate = (clearSecret = true) => {
    templateToken.current += 1; templateCurrent.current = null; setTemplateReview(null);
    clearPrivateTemplate();
    setTemplateState(s => ({ ...s, reading: false, error: null }));
    if (clearSecret) setTemplateForm(s => { const { password: _secret, ...params } = s.params; return { ...s, params }; });
  };
  useEffect(() => { invalidateTemplate(); setTemplateForm({ generation: current.current.generation, id: '', params: {} }); }, [client, selectedNode, nodes.data, nodes.loading, nodes.error]);
  useEffect(() => () => { templateToken.current += 1; templateCurrent.current = null; clearPrivateTemplate(); }, []);
  const [commandInput, setCommandInput] = useState({ generation: 0, value: '' });
  const command = commandInput.generation === current.current.generation ? commandInput.value : '';
  const [commandSelection, setCommandSelection] = useState<{ generation: number; source: ApiClient; node: NodeSummary; list: NodeSummary[]; command: string } | null>(null);
  const [commandState, setCommandState] = useState<{ source: ApiClient; error: ApiError | null; task: TaskRecord | null }>({ source: client, error: null, task: null });
  const selectedCommand = commandSelection?.source === client && commandSelection.generation === current.current.generation && commandSelection.node === selectedNode && commandSelection.list === nodes.data && commandSelection.command === command ? commandSelection : null;
  const commandCurrent = useRef(selectedCommand);
  commandCurrent.current = selectedCommand;
  const invalidateCommand = (clearTemplateSecret = true) => { invalidateTemplate(clearTemplateSecret); commandCurrent.current = null; setCommandSelection(null); };
  const [tuningInput, setTuningInput] = useState<{ generation: number; preset: NetworkTuningPreset | '' }>({ generation: 0, preset: '' });
  const preset = tuningInput.generation === current.current.generation ? tuningInput.preset : '';
  const [tuningSelection, setTuningSelection] = useState<{ generation: number; source: ApiClient; node: NodeSummary; list: NodeSummary[]; preset: NetworkTuningPreset } | null>(null);
  const [tuningState, setTuningState] = useState<{ source: ApiClient; error: ApiError | null; task: TaskRecord | null }>({ source: client, error: null, task: null });
  const selectedTuning = tuningSelection?.source === client && tuningSelection.generation === current.current.generation && tuningSelection.node === selectedNode && tuningSelection.list === nodes.data && tuningSelection.preset === preset ? tuningSelection : null;
  const tuningCurrent = useRef(selectedTuning);
  tuningCurrent.current = selectedTuning;
  const invalidateTuning = () => { tuningCurrent.current = null; setTuningSelection(null); };
  const [cleanupInput, setCleanupInput] = useState({ generation: 0, services: '', packages: '' });
  const cleanupServices = cleanupInput.generation === current.current.generation ? cleanupInput.services : '';
  const cleanupPackages = cleanupInput.generation === current.current.generation ? cleanupInput.packages : '';
  type CleanupRead = { source: ApiClient; node: NodeSummary; list: NodeSummary[]; generation: number; token: number; plan: CleanupPlan; confirming: boolean };
  const [cleanupRead, setCleanupRead] = useState<CleanupRead | null>(null);
  const [cleanupState, setCleanupState] = useState<{ source: ApiClient; reading: boolean; error: ApiError | null; task: TaskRecord | null }>({ source: client, reading: false, error: null, task: null });
  const cleanupToken = useRef(0);
  const cleanupAbort = useRef<AbortController | null>(null);
  const selectedCleanup = cleanupRead?.source === client && cleanupRead.generation === current.current.generation && cleanupRead.node === selectedNode && cleanupRead.list === nodes.data && cleanupRead.token === cleanupToken.current ? cleanupRead : null;
  const cleanupCurrent = useRef(selectedCleanup);
  cleanupCurrent.current = selectedCleanup;
  const invalidateCleanup = () => { cleanupToken.current += 1; cleanupAbort.current?.abort(); cleanupAbort.current = null; cleanupCurrent.current = null; setCleanupRead(null); setCleanupState(s => ({ ...s, reading: false })); };
  useEffect(() => { invalidateCleanup(); invalidateDD(); }, [client, nodes.data, nodes.loading, selectedNode]);
  useEffect(() => () => { cleanupToken.current += 1; cleanupAbort.current?.abort(); cleanupCurrent.current = null; }, []);
  type DDForm = { generation: number; osVersion: '12' | '13' | ''; disk: string; release: string; coreVersion: NodeDDCoreVersion | ''; apiAddress: string; taskId: string; withoutBackup: boolean };
  const [ddForm, setDDForm] = useState<DDForm>({ generation: 0, osVersion: '', disk: '', release: '', coreVersion: '', apiAddress: '', taskId: '', withoutBackup: false });
  const ddFields: DDForm = ddForm.generation === current.current.generation ? ddForm : { generation: current.current.generation, osVersion: '', disk: '', release: '', coreVersion: '', apiAddress: '', taskId: '', withoutBackup: false };
  const ddRelease = nodeDDRelease(ddFields.coreVersion, ddFields.release);
  const [ddHistory, setDDHistory] = useState<{ source: ApiClient; generation: number; node?: NodeSummary; list: NodeSummary[] | null; task: TaskRecord | null } | null>(null);
  const ddTask = ddHistory?.source === client && ddHistory.generation === current.current.generation && ddHistory.node === selectedNode && ddHistory.list === nodes.data ? ddHistory.task : null;
  const [ddError, setDDError] = useState<{ source: ApiClient; generation: number; error: ApiError | null } | null>(null);
  const [ddReading, setDDReading] = useState(false);
  const ddReadToken = useRef(0);
  type DDSelection = { source: ApiClient; generation: number; node: NodeSummary; list: NodeSummary[]; form: DDForm; task: TaskRecord | null; review: NodeDDReview };
  const [ddSelection, setDDSelection] = useState<DDSelection | null>(null);
  const selectedDD = ddSelection?.source === client && ddSelection.generation === current.current.generation && ddSelection.node === selectedNode && ddSelection.list === nodes.data && (ddSelection.review.taskId ? ddSelection.task === ddTask && ddSelection.form.withoutBackup === ddFields.withoutBackup : ddSelection.form === ddFields) ? ddSelection : null;
  const ddCurrent = useRef<{ selection: DDSelection | null; node?: NodeSummary; list: NodeSummary[] | null }>({ selection: selectedDD, node: selectedNode, list: nodes.data });
  ddCurrent.current = { selection: selectedDD, node: selectedNode, list: nodes.data };
  const invalidateDD = () => { ddReadToken.current += 1; ddCurrent.current.selection = null; setDDSelection(null); setDDReading(false); };
  useEffect(() => () => { ddReadToken.current += 1; ddCurrent.current.selection = null; }, []);
  const invalidateNodeReviews = (clearTemplateSecret: boolean) => {
    invalidateCommand(clearTemplateSecret);
    invalidateTuning();
    invalidateCleanup();
    invalidateDD();
    rebootCurrent.current.selectedReboot = null;
    upgradeCurrent.current.selectedUpgrade = null;
    installCurrent.current.selectedKernel = null;
    defaultCurrent.current.selectedDefault = null;
    setRebootSelection(null);
    setUpgradeSelection(null);
    setKernelSelection(selection => selection?.confirming ? { ...selection, confirming: false } : selection);
    setDefaultSelection(selection => selection?.confirming ? { ...selection, confirming: false } : selection);
  };
  const pending = useRef(false);
  const beginRecoveryRequest = (expected: 'controller-recovery' | 'node-recovery') => {
    if (!isOpen(expected) || pending.current) return null;
    invalidateRouteConfirmation();
    pending.current = true;
    setAptState(s => ({ ...s, pending: true }));
    return () => {
      pending.current = false;
      if (current.current.mounted) setAptState(s => ({ ...s, pending: false }));
    };
  };
  const beginRouteReview = () => {
    if (!isOpen('route-tuning') || pending.current) return false;
    invalidateNodeReviews(true);
    return true;
  };
  const beginRouteRequest = () => {
    if (!beginRouteReview()) return null;
    pending.current = true;
    setAptState(s => ({ ...s, pending: true }));
    return () => {
      pending.current = false;
      if (current.current.mounted) setAptState(s => ({ ...s, pending: false }));
    };
  };
  useEffect(() => { current.current.mounted = true; return () => { current.current.mounted = false; }; }, []);
  const presetDeleteReview = useRef<CommandPresetDeleteReviewControl>(null);
  const changeOperation = (next: SystemOperation | null) => {
    if (next === operation) return;
    operationVersion.current += 1;
    invalidateRouteConfirmation();
    invalidateNodeReviews(true);
    presetDeleteReview.current?.cancelDeleteReview();
    setOperation(next);
  };
  const reviewTemplate = async () => {
    const template = templateCatalog.source === client ? templateCatalog.templates?.find(item => item.id === form.id) : undefined;
    if (!isOpen('templates') || pending.current || templateContext.current.form !== form || !selectedNode || !nodes.data || !template) return;
    invalidateRouteConfirmation();
    presetDeleteReview.current?.cancelDeleteReview();
    invalidateCommand(); invalidateTuning(); invalidateCleanup(); invalidateDD();
    setKernelSelection(null); setDefaultSelection(null); setRebootSelection(null); setUpgradeSelection(null);
    // The private request is a memory copy; the preview contains only the public projection.
    const node = selectedNode, list = nodes.data, generation = current.current.generation, token = templateToken.current;
    const isCurrentReview = () => {
      const now = templateContext.current;
      return current.current.mounted && now.source === client && now.node === node && now.list === list && now.generation === generation && templateToken.current === token;
    };
    const input: CommandTemplateInput = { template_version: template.version, params: { ...form.params } };
    templatePrivate.current = input;
    // Keep the private input while reviewing; every invalidation clears it.
    setTemplateForm({ ...form, params: { ...input.params } });
    setTemplateState(s => ({ ...s, source: client, reading: true, error: null }));
    const saved = await client.listNodes();
    if (!isCurrentReview()) return;
    const target = saved.ok ? saved.value.find(item => item.id === node.id) : undefined;
    if (!target) {
      const error: ApiError = saved.ok ? { phase: 'not_found', cause: 'not_found', message: 'Selected Node is no longer saved' } : saved.error;
      invalidateTemplate();
      setTemplateState(s => ({ ...s, source: client, error }));
      return;
    }
    const result = await client.previewCommandTemplate(node.id, template.id, input);
    if (!isCurrentReview()) return;
    if (result.ok && result.value.node_id === node.id && result.value.template_id === template.id && result.value.template_version === input.template_version && result.value.ssh_username) {
      const next = { source: client, node, list, generation, token, input, target, preview: result.value };
      templateCurrent.current = next; setTemplateReview(next);
      setTemplateState(s => ({ ...s, reading: false }));
    } else { invalidateTemplate(); setTemplateState(s => ({ ...s, source: client, error: result.ok ? { phase: 'fetch', cause: 'invalid_response', message: 'Template preview is invalid' } : result.error })); }
  };
  const confirmTemplate = async () => {
    const review = selectedTemplate;
    if (!isOpen('templates') || !review || templateCurrent.current !== review || pending.current || current.current.generation !== review.generation) return;
    pending.current = true; setAptState(s => ({ ...s, pending: true }));
    // Consume the confirmation before the POST; same-tick duplicates see the existing lock.
    const request: CommandTemplateInput = { template_version: review.input.template_version, params: { ...review.input.params } };
    const promise = client.runCommandTemplate(review.node.id, review.preview.template_id, request);
    invalidateTemplate(); templatePrivate.current = request;
    setTemplateState(s => ({ ...s, source: client, error: null }));
    const result = await promise;
    delete request.params.password; if (templatePrivate.current === request) templatePrivate.current = null;
    pending.current = false;
    if (current.current.mounted) setAptState(s => ({ ...s, pending: false }));
    const now = templateContext.current;
    if (!isOpen('templates') || now.source !== review.source || now.node !== review.node || now.list !== review.list || now.generation !== review.generation) return;
    const accepted = result.ok && result.value.node_id === review.node.id && result.value.kind === 'node.command.template' && result.value.status === 'queued';
    setTemplateState(s => ({ ...s, source: client, task: accepted ? result.value : s.task, error: result.ok ? accepted ? null : { phase: 'fetch', cause: 'invalid_response', message: 'Template Task response is invalid' } : result.error }));
  };
  const start = async () => {
    if (!isOpen('apt') || !selectedNode || pending.current) return;
    invalidateRouteConfirmation();
    pending.current = true;
    invalidateCommand(); invalidateTuning(); invalidateCleanup(); invalidateDD();
    setUpgradeSelection(null);
    setKernelSelection(null);
    setDefaultSelection(null);
    setRebootSelection(null);
    const generation = current.current.generation;
    const target = selectedNode.id;
    setAptState({ source: client, pending: true, error: null, task: aptState.source === client ? aptState.task : null });
    const result = await client.runAptUpdate(target);
    pending.current = false;
    if (!isOpen('apt') || current.current.generation !== generation) {
      if (current.current.mounted) setAptState((s) => ({ ...s, pending: false }));
      return;
    }
    const accepted = result.ok && result.value.node_id === target && result.value.kind === 'node.apt.update' && result.value.status === 'queued';
    setAptState((s) => ({ source: client, pending: false, task: accepted ? result.value : s.task, error: result.ok ? accepted ? null : { phase: 'fetch', cause: 'invalid_response', message: 'APT 任务返回的数据无效' } : result.error }));
  };
  const confirmInstall = async () => {
    if (!isOpen('kernel-install') || !selectedNode || !selectedKernel?.confirming || installCurrent.current.selectedKernel !== selectedKernel || installCurrent.current.selectedNode !== selectedNode || pending.current) return;
    invalidateRouteConfirmation();
    pending.current = true;
    invalidateCommand(); invalidateTuning(); invalidateCleanup(); invalidateDD();
    setUpgradeSelection(null);
    setDefaultSelection(null);
    setRebootSelection(null);
    const generation = current.current.generation;
    const target = selectedNode.id;
    setAptState((s) => ({ ...s, pending: true }));
    setInstallState((s) => ({ ...s, source: client, error: null }));
    const result = await client.installKernel(target, selectedKernel.value);
    pending.current = false;
    if (current.current.mounted) setAptState((s) => ({ ...s, pending: false }));
    if (!current.current.mounted || current.current.client !== client || current.current.generation !== generation || installCurrent.current.selectedKernel !== selectedKernel || installCurrent.current.selectedNode?.id !== target) return;
    const accepted = result.ok && result.value.node_id === target && result.value.kind === 'node.kernel.install' && result.value.status === 'queued';
    setInstallState((s) => ({ source: client, task: accepted ? result.value : s.task, error: result.ok ? accepted ? null : { phase: 'fetch', cause: 'invalid_response', message: '内核任务返回的数据无效' } : result.error }));
    setKernelSelection((s) => s ? { ...s, confirming: false } : null);
  };
  const confirmDefault = async () => {
    if (!isOpen('kernel-default') || !selectedNode || !selectedDefault?.confirming || !selectedDefault.read.snapshot || defaultCurrent.current.selectedDefault !== selectedDefault || defaultCurrent.current.selectedNode !== selectedNode || pending.current) return;
    invalidateRouteConfirmation();
    pending.current = true;
    invalidateCommand(); invalidateTuning(); invalidateCleanup(); invalidateDD();
    setUpgradeSelection(null);
    setKernelSelection(null);
    setRebootSelection(null);
    const generation = current.current.generation;
    const target = selectedNode.id;
    setAptState(s => ({ ...s, pending: true }));
    setDefaultTask(s => ({ ...s, source: client, error: null }));
    const result = await client.setDefaultKernel(target, { entry_id: selectedDefault.value.entry_id, snapshot: selectedDefault.read.snapshot });
    pending.current = false;
    if (current.current.mounted) setAptState(s => ({ ...s, pending: false }));
    if (!current.current.mounted || current.current.client !== client || current.current.generation !== generation || defaultCurrent.current.selectedDefault !== selectedDefault || defaultCurrent.current.selectedNode?.id !== target) return;
    const accepted = result.ok && result.value.node_id === target && result.value.kind === 'node.kernel.default' && result.value.status === 'queued';
    setDefaultTask(s => ({ source: client, task: accepted ? result.value : s.task, error: result.ok ? accepted ? null : { phase: 'fetch', cause: 'invalid_response', message: '默认内核任务返回的数据无效' } : result.error }));
    setDefaultSelection(s => s ? { ...s, confirming: false } : null);
  };
  const confirmReboot = async () => {
    if (!isOpen('reboot') || !selectedNode || !selectedReboot || rebootCurrent.current.selectedReboot !== selectedReboot || rebootCurrent.current.selectedNode !== selectedNode || pending.current) return;
    invalidateRouteConfirmation();
    pending.current = true;
    invalidateCommand(); invalidateTuning(); invalidateCleanup(); invalidateDD();
    setUpgradeSelection(null);
    setKernelSelection(null);
    setDefaultSelection(null);
    const generation = current.current.generation;
    const target = selectedNode.id;
    setAptState(s => ({ ...s, pending: true }));
    setRebootState(s => ({ ...s, source: client, error: null }));
    const result = await client.rebootNode(target);
    pending.current = false;
    if (current.current.mounted) setAptState(s => ({ ...s, pending: false }));
    if (!current.current.mounted || current.current.client !== client || current.current.generation !== generation || rebootCurrent.current.selectedReboot !== selectedReboot || rebootCurrent.current.selectedNode !== selectedNode) return;
    const accepted = result.ok && result.value.node_id === target && result.value.kind === 'node.reboot' && result.value.status === 'queued';
    setRebootState(s => ({ source: client, task: accepted ? result.value : s.task, error: result.ok ? accepted ? null : { phase: 'fetch', cause: 'invalid_response', message: '节点重启任务返回的数据无效' } : result.error }));
    setRebootSelection(null);
  };

  const confirmUpgrade = async () => {
    if (!isOpen('upgrade') || !selectedNode || !selectedUpgrade || upgradeCurrent.current.selectedUpgrade !== selectedUpgrade || upgradeCurrent.current.selectedNode !== selectedNode || pending.current) return;
    invalidateRouteConfirmation();
    pending.current = true;
    invalidateCommand(); invalidateTuning(); invalidateCleanup(); invalidateDD();
    setKernelSelection(null);
    setDefaultSelection(null);
    setRebootSelection(null);
    const generation = current.current.generation;
    const target = selectedNode.id;
    setAptState(s => ({ ...s, pending: true }));
    setUpgradeState(s => ({ ...s, source: client, error: null }));
    const result = await client.runSystemUpgrade(target, selectedUpgrade.mode);
    pending.current = false;
    if (current.current.mounted) setAptState(s => ({ ...s, pending: false }));
    if (!current.current.mounted || current.current.client !== client || current.current.generation !== generation || upgradeCurrent.current.selectedUpgrade !== selectedUpgrade || upgradeCurrent.current.selectedNode !== selectedNode) return;
    const accepted = result.ok && result.value.node_id === target && result.value.kind === 'node.system.upgrade' && result.value.status === 'queued';
    setUpgradeState(s => ({ source: client, task: accepted ? result.value : s.task, error: result.ok ? accepted ? null : { phase: 'fetch', cause: 'invalid_response', message: '系统升级任务返回的数据无效' } : result.error }));
    setUpgradeSelection(null);
  };

  const confirmCommand = async () => {
    if (!isOpen('commands') || !selectedCommand || commandCurrent.current !== selectedCommand || current.current.generation !== selectedCommand.generation || pending.current) return;
    invalidateRouteConfirmation();
    pending.current = true;
    invalidateTemplate(); invalidateTuning(); invalidateCleanup(); invalidateDD();
    setKernelSelection(null); setDefaultSelection(null); setRebootSelection(null); setUpgradeSelection(null);
    const review = selectedCommand;
    setAptState(s => ({ ...s, pending: true }));
    setCommandState(s => ({ ...s, source: client, error: null }));
    const result = await client.runCustomCommand(review.node.id, review.command);
    pending.current = false;
    if (current.current.mounted) setAptState(s => ({ ...s, pending: false }));
    if (!current.current.mounted || current.current.client !== review.source || current.current.generation !== review.generation || commandCurrent.current !== review) return;
    const accepted = result.ok && result.value.node_id === review.node.id && result.value.kind === 'node.custom.command' && result.value.status === 'queued';
    setCommandState(s => ({ source: client, task: accepted ? result.value : s.task, error: result.ok ? accepted ? null : { phase: 'fetch', cause: 'invalid_response', message: '自定义命令任务返回的数据无效' } : result.error }));
    invalidateCommand(); invalidateTuning(); invalidateCleanup(); invalidateDD();
  };

  const confirmTuning = async () => {
    if (!isOpen('network') || !selectedTuning || tuningCurrent.current !== selectedTuning || current.current.generation !== selectedTuning.generation || pending.current) return;
    invalidateRouteConfirmation();
    pending.current = true;
    invalidateCommand(); invalidateCleanup(); invalidateDD();
    setKernelSelection(null); setDefaultSelection(null); setRebootSelection(null); setUpgradeSelection(null);
    const review = selectedTuning;
    setAptState(s => ({ ...s, pending: true }));
    setTuningState(s => ({ ...s, source: client, error: null }));
    const result = await client.applyNetworkTuning(review.node.id, review.preset);
    pending.current = false;
    if (current.current.mounted) setAptState(s => ({ ...s, pending: false }));
    if (!current.current.mounted || current.current.client !== review.source || current.current.generation !== review.generation || tuningCurrent.current !== review) return;
    const accepted = result.ok && result.value.node_id === review.node.id && result.value.kind === 'node.network.tuning' && result.value.status === 'queued';
    setTuningState(s => ({ source: client, task: accepted ? result.value : s.task, error: result.ok ? accepted ? null : { phase: 'fetch', cause: 'invalid_response', message: '网络调优任务返回的数据无效' } : result.error }));
    invalidateTuning();
  };

  const prepareCleanup = async () => {
    if (!isOpen('cleanup') || pending.current || !selectedNode || !nodes.data) return;
    invalidateCleanup(); invalidateDD(); invalidateCommand(); invalidateTuning();
    setKernelSelection(null); setDefaultSelection(null); setRebootSelection(null); setUpgradeSelection(null);
    const generation = current.current.generation;
    const token = cleanupToken.current;
    const target = selectedNode;
    const list = nodes.data;
    const lines = (value: string) => value === '' ? [] : value.split('\n');
    const selection: CleanupSelection = { services: lines(cleanupServices), packages: lines(cleanupPackages).map(value => { const [name, architecture = '', ...rest] = value.split(':'); return { name, architecture: rest.length ? '' : architecture }; }) };
    const abort = new AbortController(); cleanupAbort.current = abort;
    setCleanupState(s => ({ ...s, source: client, reading: true, error: null }));
    const result = await client.prepareProviderCleanup(target.id, selection, abort.signal);
    if (!current.current.mounted || current.current.client !== client || current.current.generation !== generation || cleanupToken.current !== token) return;
    cleanupAbort.current = null;
    setCleanupState(s => ({ ...s, source: client, reading: false, error: result.ok ? null : result.error }));
    if (result.ok && result.value.node_id === target.id) setCleanupRead({ source: client, node: target, list, generation, token, plan: result.value, confirming: false });
  };

  const confirmCleanup = async () => {
    const review = selectedCleanup;
    if (!isOpen('cleanup') || !review?.confirming || review.plan.status !== 'ready' || !review.plan.snapshot || cleanupCurrent.current !== review || pending.current) return;
    invalidateRouteConfirmation();
    pending.current = true;
    invalidateCommand(); invalidateTuning();
    setKernelSelection(null); setDefaultSelection(null); setRebootSelection(null); setUpgradeSelection(null);
    setAptState(s => ({ ...s, pending: true }));
    setCleanupState(s => ({ ...s, source: client, error: null }));
    const result = await client.removeProviderBloat(review.node.id, { ...review.plan.selection, snapshot: review.plan.snapshot });
    pending.current = false;
    if (current.current.mounted) setAptState(s => ({ ...s, pending: false }));
    if (!current.current.mounted || current.current.client !== review.source || current.current.generation !== review.generation || cleanupCurrent.current !== review || cleanupToken.current !== review.token) return;
    const accepted = result.ok && result.value.node_id === review.node.id && result.value.kind === 'node.provider.cleanup' && result.value.status === 'queued';
    setCleanupState(s => ({ ...s, source: client, task: accepted ? result.value : s.task, error: result.ok ? accepted ? null : { phase: 'fetch', cause: 'invalid_response', message: '组件清理任务返回的数据无效' } : result.error }));
    invalidateCleanup(); invalidateDD();
  };

  const changeDD = (patch: Partial<DDForm>, forgetTask = false) => {
    if (pending.current) return;
    invalidateDD(); invalidateTemplate();
    setDDForm({ ...ddFields, ...patch, generation: current.current.generation });
    if (forgetTask) setDDHistory(null);
    setDDError(null);
  };
  const readDD = async () => {
    if (!isOpen('dd') || pending.current || !selectedNode || !nodes.data || !ddFields.taskId) return;
    invalidateDD(); invalidateTemplate();
    const token = ddReadToken.current, generation = current.current.generation, target = selectedNode, list = nodes.data;
    setDDReading(true);
    setDDError(null);
    const result = await client.getTaskRecord(ddFields.taskId);
    if (!current.current.mounted || current.current.client !== client || current.current.generation !== generation || ddReadToken.current !== token || ddCurrent.current.node !== target || ddCurrent.current.list !== list) return;
    setDDReading(false);
    if (result.ok && result.value.id === ddFields.taskId && readNodeDDResult(result.value, target.id)) {
      setDDHistory({ source: client, generation, node: target, list, task: result.value });
    } else {
      setDDHistory(null);
      setDDError({ source: client, generation, error: result.ok ? { phase: 'fetch', cause: 'invalid_response', message: '原 DD 任务与所选节点或安全结果不相配' } : result.error });
    }
  };
  const reviewDD = (resume: boolean) => {
    if (!isOpen('dd') || pending.current || !selectedNode || !nodes.data) return;
    let review: NodeDDReview;
    if (resume) {
      const result = ddTask && readNodeDDResult(ddTask, selectedNode.id);
      if (!ddTask || ddTask.status !== 'failed' || !result) return;
      const loss = nodeDDNeedsLossConfirmation(ddTask, selectedNode.id);
      if (loss && !ddFields.withoutBackup) return;
      review = { input: result.options, taskId: ddTask.id, resume: loss ? { confirm: true, continue_without_backup: true } : { confirm: true } };
    } else {
      if (!ddFields.osVersion || !ddFields.disk.startsWith('/dev/') || !ddRelease || !ddFields.coreVersion || !ddFields.apiAddress) return;
      const input: NodeDDInput = { os_version: ddFields.osVersion, target_disk: ddFields.disk, bootstrap: { node_release: ddRelease, core: { type: 'xray', version: ddFields.coreVersion, api_address: ddFields.apiAddress } }, confirm: true };
      review = { input };
    }
    invalidateCommand(); invalidateTuning(); invalidateCleanup();
    setKernelSelection(null); setDefaultSelection(null); setRebootSelection(null); setUpgradeSelection(null);
    invalidateDD();
    const next = { source: client, generation: current.current.generation, node: selectedNode, list: nodes.data, form: ddFields, task: ddTask, review };
    ddCurrent.current.selection = next;
    invalidateRouteConfirmation();
    setDDSelection(next);
    setDDError(null);
  };
  const confirmDD = async () => {
    const selected = selectedDD;
    if (!isOpen('dd') || !selected || ddCurrent.current.selection !== selected || current.current.generation !== selected.generation || pending.current) return;
    invalidateRouteConfirmation();
    pending.current = true;
    invalidateCommand(); invalidateTuning(); invalidateCleanup();
    setKernelSelection(null); setDefaultSelection(null); setRebootSelection(null); setUpgradeSelection(null);
    setAptState(s => ({ ...s, pending: true }));
    setDDError(null);
    const r = selected.review;
    const result = r.taskId && r.resume ? await client.resumeNodeDD(r.taskId, r.resume) : await client.ddNode(selected.node.id, r.input);
    // Cancel, source/list changes and navigation cannot release an in-flight POST.
    pending.current = false;
    if (current.current.mounted) setAptState(s => ({ ...s, pending: false }));
    if (!current.current.mounted || current.current.client !== selected.source || current.current.generation !== selected.generation || ddCurrent.current.selection !== selected) return;
    const value = result.ok ? readNodeDDResult(result.value, selected.node.id) : null;
    const accepted = result.ok && result.value.status === 'queued' && value &&
      (r.taskId ? value.previous_task_id === r.taskId : value.root_task_id === result.value.id) &&
      value.options.target_disk === r.input.target_disk && value.options.os_version === r.input.os_version &&
      value.options.bootstrap.node_release === r.input.bootstrap.node_release &&
      value.options.bootstrap.core.version === r.input.bootstrap.core.version &&
      value.options.bootstrap.core.api_address === r.input.bootstrap.core.api_address;
    if (accepted && result.ok) {
      setDDHistory({ source: client, generation: selected.generation, node: selected.node, list: selected.list, task: result.value });
      setDDForm(s => ({ ...s, generation: selected.generation, taskId: result.value.id, withoutBackup: false }));
    } else setDDError({ source: client, generation: selected.generation, error: result.ok ? { phase: 'fetch', cause: 'invalid_response', message: '未确认同节点的原 DD 任务接受；请先只读 Tasks' } : result.error });
    invalidateDD();
  };

  const loadGeneration = current.current.generation;
  const loadTarget = { node: selectedNode, list: nodes.data };
  const loadCurrent = useRef(loadTarget);
  loadCurrent.current = loadTarget;
  const customCommand: CustomCommandControl = { command, pending: aptState.pending, confirming: selectedCommand !== null, error: commandState.source === client ? commandState.error : null, task: commandState.source === client ? commandState.task : null,
    onCommand: value => { if (!pending.current) { invalidateCommand(); invalidateTuning(); invalidateCleanup(); invalidateDD(); setCommandInput({ generation: current.current.generation, value }); } },
    onReview: () => { if (!pending.current && selectedNode && nodes.data && command.trim() && !command.includes('\0')) { invalidateRouteConfirmation(); invalidateTemplate(); invalidateTuning(); invalidateCleanup(); invalidateDD(); setKernelSelection(null); setDefaultSelection(null); setRebootSelection(null); setUpgradeSelection(null); setCommandSelection({ generation: current.current.generation, source: client, node: selectedNode, list: nodes.data, command }); } },
    onCancel: () => { invalidateCommand(); invalidateCleanup(); invalidateDD(); }, onConfirm: confirmCommand,
  };
  return (
    <SystemPageView
      fixedNode={!!nodeId}
      nodeAccess={nodeAccess}
      operation={operation}
      onOperationChange={changeOperation}
      controllerRecovery={!nodeId && <ControllerRecoveryPanel pending={aptState.pending} beginRequest={() => beginRecoveryRequest('controller-recovery')} />}
      nodeRecovery={selectedNode ? <NodeRecoveryPanel key={JSON.stringify([selectedNode.id, selectedNode.host, selectedNode.sshPort, selectedNode.credentialId, selectedNode.updatedAt])} node={selectedNode} pending={aptState.pending} beginRequest={() => beginRecoveryRequest('node-recovery')} /> : null}
      coreServiceLogs={selectedNode ? <CoreServiceLogsPanel key={JSON.stringify(['core-service-logs', selectedNode.id, selectedNode.host, selectedNode.sshPort, selectedNode.credentialId, selectedNode.updatedAt])} node={selectedNode} client={client} /> : null}
      nodeDD={{ ...ddFields, release: ddRelease, pending: aptState.pending, reading: ddReading, review: selectedDD?.review ?? null, task: ddTask, error: ddError?.source === client && ddError.generation === current.current.generation ? ddError.error : null,
        onOS: osVersion => changeDD({ osVersion }), onDisk: disk => changeDD({ disk }), onRelease: release => changeDD({ release }), onCore: coreVersion => changeDD({ coreVersion }), onAPI: apiAddress => changeDD({ apiAddress }), onTaskID: taskId => changeDD({ taskId }, true), onWithoutBackup: withoutBackup => changeDD({ withoutBackup }),
        onRead: readDD, onReview: () => reviewDD(false), onReviewResume: () => reviewDD(true), onCancel: () => { if (!pending.current) invalidateDD(); }, onConfirm: confirmDD }}
      nodes={nodes}
      kernels={kernels}
      selectedNodeId={selectedNodeId}
      onNodeChange={(id) => { current.current.generation += 1; invalidateNodeReviews(true); presetDeleteReview.current?.cancelDeleteReview(); setSelection({ source: client, id }); setKernelSelection(null); setDefaultSelection(null); setAptState((s) => ({ ...s, error: null })); setInstallState((s) => ({ ...s, error: null })); setDefaultTask(s => ({ ...s, error: null })); setRebootState(s => ({ ...s, error: null })); setTuningState(s => ({ ...s, error: null })); }}
      onRefresh={() => { current.current.generation += 1; invalidateNodeReviews(true); presetDeleteReview.current?.cancelDeleteReview(); setKernelSelection(null); setDefaultSelection(null); setRefreshKey((current) => current + 1); }}
      providerCleanup={{ services: cleanupServices, packages: cleanupPackages, reading: cleanupState.reading, pending: aptState.pending, plan: selectedCleanup?.plan ?? null, confirming: selectedCleanup?.confirming ?? false, error: cleanupState.source === client ? cleanupState.error : null, task: cleanupState.source === client ? cleanupState.task : null,
        onServices: value => { if (!pending.current) { invalidateCleanup(); invalidateDD(); invalidateTemplate(); setCleanupInput(s => ({ ...s, generation: current.current.generation, services: value })); } },
        onPackages: value => { if (!pending.current) { invalidateCleanup(); invalidateDD(); invalidateTemplate(); setCleanupInput(s => ({ ...s, generation: current.current.generation, packages: value })); } },
        onPrepare: prepareCleanup,
        onReview: () => { if (!pending.current && selectedCleanup?.plan.status === 'ready') { invalidateRouteConfirmation(); invalidateCommand(); invalidateTuning(); setKernelSelection(null); setDefaultSelection(null); setRebootSelection(null); setUpgradeSelection(null); setCleanupRead({ ...selectedCleanup, confirming: true }); } },
        onCancel: invalidateCleanup, onConfirm: confirmCleanup }}
      routeTuning={!nodeId && !nodes.loading && !nodes.error && nodes.data?.length ? <RouteTuningPanel client={client} nodes={nodes.data} revision={current.current.generation}
        pending={aptState.pending} confirmationVersion={routeConfirmationVersion} beginReview={beginRouteReview} beginRequest={beginRouteRequest} /> : null}
      networkTuning={{ preset, pending: aptState.pending, confirming: selectedTuning !== null, error: tuningState.source === client ? tuningState.error : null, task: tuningState.source === client ? tuningState.task : null,
        onPreset: value => { if (!pending.current) { invalidateTuning(); invalidateCommand(); invalidateCleanup(); invalidateDD(); setTuningInput({ generation: current.current.generation, preset: value }); } },
        onReview: () => { if (!pending.current && selectedNode && nodes.data && preset === 'bbr-fq-tfo') { invalidateRouteConfirmation(); invalidateCommand(); invalidateCleanup(); invalidateDD(); setKernelSelection(null); setDefaultSelection(null); setRebootSelection(null); setUpgradeSelection(null); setTuningSelection({ generation: current.current.generation, source: client, node: selectedNode, list: nodes.data, preset }); } },
        onCancel: () => { invalidateTuning(); invalidateCleanup(); invalidateDD(); }, onConfirm: confirmTuning }}
      customCommand={customCommand}
      commandTemplates={{ templates: templateCatalog.source === client ? templateCatalog.templates : null, loading: templateCatalog.source !== client || templateCatalog.loading, templateId: form.id, params: form.params, reading: templateState.source === client && templateState.reading, pending: aptState.pending,
        review: selectedTemplate ? { target: selectedTemplate.target, preview: selectedTemplate.preview } : null,
        error: templateState.source === client ? templateState.error ?? templateCatalog.error : null, task: templateState.source === client ? templateState.task : null,
        onTemplate: id => {
          if (isOpen('templates') && templateContext.current.form === form && !pending.current) {
            invalidateNodeReviews(true);
            setTemplateForm({ generation: current.current.generation, id, params: {} });
          }
        },
        onParam: (name, value) => {
          if (isOpen('templates') && templateContext.current.form === form && !pending.current) {
            invalidateNodeReviews(false);
            setTemplateForm({ ...form, params: { ...form.params, [name]: value } });
          }
        },
        onReview: reviewTemplate, onCancel: () => { if (!pending.current) invalidateTemplate(); }, onConfirm: confirmTemplate }}
      commandPresets={<CommandPresetsPanel key={nodeId} deleteReviewRef={presetDeleteReview} onDeleteReview={() => invalidateCommand()} onLoad={selectedNode && !aptState.pending ? value => {
        if (isOpen('commands') &&
            current.current.generation === loadGeneration && loadCurrent.current === loadTarget) {
          customCommand.onCommand(value);
        }
      } : undefined} />}
      upgrade={{ mode, pending: aptState.pending, confirming: selectedUpgrade !== null, error: upgradeState.source === client ? upgradeState.error : null, task: upgradeState.source === client ? upgradeState.task : null,
        onMode: value => { if (!pending.current) { invalidateCommand(); invalidateTuning(); invalidateCleanup(); invalidateDD(); setUpgradeMode({ generation: current.current.generation, mode: value }); setUpgradeSelection(null); } },
        onReview: () => { if (!pending.current && selectedNode && nodes.data && mode) { invalidateRouteConfirmation(); invalidateCommand(); invalidateTuning(); invalidateCleanup(); invalidateDD(); setKernelSelection(null); setDefaultSelection(null); setRebootSelection(null); setUpgradeSelection({ generation: current.current.generation, node: selectedNode, list: nodes.data, mode }); } },
        onCancel: () => { upgradeCurrent.current.selectedUpgrade = null; setUpgradeSelection(null); invalidateCleanup(); invalidateDD(); }, onConfirm: confirmUpgrade }}
      apt={{ pending: aptState.pending, error: aptState.source === client ? aptState.error : null, task: aptState.source === client ? aptState.task : null, onStart: start }}
      install={{ pending: aptState.pending, selection: selectedKernel?.value ?? null, confirming: selectedKernel?.confirming ?? false, error: installState.source === client ? installState.error : null, task: installState.source === client ? installState.task : null,
        onSelect: (value) => { if (!pending.current && kernels.data) { invalidateCommand(); invalidateTuning(); invalidateCleanup(); invalidateDD(); setKernelSelection({ generation: current.current.generation, list: kernels.data, value, confirming: false }); } },
        onReview: () => { if (!pending.current && selectedKernel) { invalidateRouteConfirmation(); invalidateCommand(); invalidateTuning(); invalidateCleanup(); invalidateDD(); setUpgradeSelection(null); setKernelSelection({ ...selectedKernel, confirming: true }); } },
        onCancel: () => { installCurrent.current.selectedKernel = null; setKernelSelection((s) => s ? { ...s, confirming: false } : null); invalidateCleanup(); invalidateDD(); }, onConfirm: confirmInstall }}
      kernelDefault={{ state: kernelDefault, control: { pending: aptState.pending, selection: selectedDefault?.value ?? null, confirming: selectedDefault?.confirming ?? false, error: defaultTask.source === client ? defaultTask.error : null, task: defaultTask.source === client ? defaultTask.task : null,
        onSelect: value => { if (!pending.current && kernelDefault.data?.status === 'ready' && kernelDefault.data.entries.includes(value)) { invalidateCommand(); invalidateTuning(); invalidateCleanup(); invalidateDD(); setDefaultSelection({ generation: current.current.generation, read: kernelDefault.data, value, confirming: false }); } },
        onReview: () => { if (!pending.current && selectedDefault) { invalidateRouteConfirmation(); invalidateCommand(); invalidateTuning(); invalidateCleanup(); invalidateDD(); setUpgradeSelection(null); setDefaultSelection({ ...selectedDefault, confirming: true }); } },
        onCancel: () => { defaultCurrent.current.selectedDefault = null; setDefaultSelection(s => s ? { ...s, confirming: false } : null); invalidateCleanup(); invalidateDD(); }, onConfirm: confirmDefault } }}
      reboot={{ pending: aptState.pending, confirming: selectedReboot !== null, error: rebootState.source === client ? rebootState.error : null, task: rebootState.source === client ? rebootState.task : null,
        onReview: () => { if (!pending.current && selectedNode && nodes.data) { invalidateRouteConfirmation(); invalidateCommand(); invalidateTuning(); invalidateCleanup(); invalidateDD(); setUpgradeSelection(null); setKernelSelection(null); setDefaultSelection(null); setRebootSelection({ generation: current.current.generation, node: selectedNode, list: nodes.data }); } },
        onCancel: () => { rebootCurrent.current.selectedReboot = null; setRebootSelection(null); invalidateCleanup(); invalidateDD(); }, onConfirm: confirmReboot }}
    />
  );
}

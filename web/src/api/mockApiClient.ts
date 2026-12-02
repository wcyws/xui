import type { OnboardNodeInput } from './types';
import type { CommandTemplate, CommandTemplateInput, CommandTemplatePreview } from './types';
import type { DraftExportAttachment, DraftExportFormat, DraftImportFormat } from './types';
import type { CommandPreset, CommandPresetInput, CommandPresetDelete } from './types';
import type { DNSRecords, DNSUpsertInput } from './types';
import type { CFXHTTPPreset, CFXHTTPPresetInput, HostnameBindingInput } from '../features/certificates/types';
import type { CoreServiceLogs, CoreVersions, InstalledCoreFiles, OfficialCoreVersions, VersionedCore } from './types';
import type { WARPImportInput } from './types';
import type { RelayView, RelayCreate, RelayConnection, RelayMutation } from './types';
import type { CloudflareProvider, CreateCloudflareProvider, CertificateHostname, CreateCertificateHostname, CertificateProfile, CreateCertificateProfile, CertificateStatus } from './types';
import type { ClientTrafficHistory, ClientTrafficHistoryQuery } from './types';
import type { NodeScopeHistory, NodeScopeHistoryQuery } from './types';
import type { NodeResourceHistory, NodeResourceHistoryQuery } from './types';
import type { NodeTrafficHistory, NodeTrafficHistoryQuery } from './types';
import type { NodeHealthCard, ProbeRecord, ProbeSelection } from './types';
import type { NetworkTuningPreset, RouteTuningInput, RouteTuningPlan, RouteTuningRestorePlan, SystemUpgradeMode } from './types';
import type { CleanupSelection, CleanupRequest, CleanupPlan } from './types';
import type { ClientObservation, ClientCycle, ClientSync } from './types';
import type { SavedNodeDetail } from './types';
import type { TemplateInput, TemplateView, TemplateDeleteReport, TemplateInstantiateInput, TemplateInstantiateResult } from './types';
import type { CloneNodeInput, CloneNodeResult } from './types';
import type { StaticExportRequest, StaticExportResult, AllClientsExportRequest, AllClientsExportResult } from './types';
import type { ControllerBackup, ControllerRestorePreview } from './types';
import type { NodeBackup, NodeRestorePreview, NodeRestoreReceipt } from './types';
import type { NodeDDInput, NodeDDResumeInput } from './types';
/**
 * Mock implementation of `ApiClient`.
 *
 * This is an explicit development/test/demo provider for the web shell. It
 * serves the in-memory fixtures in `mockData.ts` and simulates an observable,
 * progressing Task so the phase/log presentation components have something
 * live to render.
 *
 * Failure handling: read methods always resolve to a `Result`. Unknown ids
 * resolve to a `not_found` error rather than throwing. The contract is: the
 * boundary never swallows errors and never throws for expected failures.
 *
 * Seam for real REST: replace this object in `ApiProvider` with a `restApiClient`
 * that maps fetch/HTTP errors into the same `ApiError` shape. The UI does not
 * import this module directly.
 */

import { unavailableApiClient } from './unavailableApiClient';
import type { ApiClient, TaskObserver, TaskRecordObserver } from './ApiClient';
import { err, ok, type ApiError, type Result } from './errors';
import {
  mockDashboardSummary,
  mockNodeDetails,
  mockNodes,
  mockRunningTask,
  mockTasks,
  mockXrayConfigs,
} from './mockData';
import type {
  CredentialView, CredentialDeleteReport, NodeDeleteReport, CredentialUpdatePatch, CreateCredentialInput, CreateNodeInput, NodeUpdatePatch, CreatedNode, EditAuthInput, EditAuthCheck, SSHTestResult, ConfirmHostKeyInput, HostKeyConfirmation, BootstrapInput,
  NodeQuotaPolicy, ClientTrafficPolicy, NodeQuotaPatch, ClientTrafficPatch, NodeQuotaSave, ClientTrafficSave,
  CreateClientInput, GlobalClient, ClientPatch, ClientUpdate, ClientDeleteReport, AssignClientInput, NodeClientBinding, NodeClientBindingPatch,
  CopyOutboundInput, CopyOutboundResult, CopyInboundInput, CopyInboundResult, RevisionSummary, DraftView, DraftPatch, NodeDraft, DraftValidation, DraftCompilation, PushReview, DraftDiff,
  DashboardSummary,
  KernelPackage,
  KernelDefaultState,
  KernelDefaultSelection,
  NodeDetail,
  NodeSummary,
  Task,
  TaskRecord, PasswordPolicyState, RecoveryTarget,
  TaskLogEntry,
  XrayConfigSnapshot,
} from './types';

/** Simulated network latency for reads, to model real async I/O. */
const READ_LATENCY_MS = 80;

const delay = (ms: number) => new Promise<void>((resolve) => setTimeout(resolve, ms));

/** Deep clone so callers cannot mutate the fixtures. */
const clone = <T>(value: T): T =>
  typeof structuredClone === 'function'
    ? structuredClone(value)
    : (JSON.parse(JSON.stringify(value)) as T);

/**
 * Build the scripted phase sequence for the running task so observers see it
 * progress: stage -> apply -> verify, with a log line per transition, ending
 * in a succeeded state. The script then loops back to its initial running
 * snapshot so a long-lived observer keeps seeing activity.
 */
interface RunningTaskScript {
  /** Snapshot emitted via onTask at each step. */
  task: Task;
  /** Log line emitted via onLog right after the task snapshot, if any. */
  appendedLog?: TaskLogEntry;
}

const nowIso = () => new Date().toISOString();

function buildRunningTaskScript(): RunningTaskScript[] {
  const baseLogSeq = mockRunningTask.logs.length;
  const steps: RunningTaskScript[] = [];

  // Step 0: re-emit the initial running snapshot (stage phase running).
  steps.push({ task: clone(mockRunningTask) });

  // Step 1: stage -> apply.
  {
    const task = clone(mockRunningTask);
    const stagePhase = task.phases.find((p) => p.id === 'stage')!;
    const applyPhase = task.phases.find((p) => p.id === 'apply')!;
    stagePhase.status = 'succeeded';
    stagePhase.endedAt = nowIso();
    applyPhase.status = 'running';
    applyPhase.startedAt = nowIso();
    task.progress = 2;
    task.updatedAt = nowIso();
    const entry: TaskLogEntry = {
      seq: baseLogSeq + 1,
      at: nowIso(),
      level: 'info',
      message: 'Config staged; applying to node',
    };
    task.logs.push(entry);
    steps.push({ task, appendedLog: entry });
  }

  // Step 2: apply -> verify.
  {
    const task = clone(mockRunningTask);
    const applyPhase = task.phases.find((p) => p.id === 'apply')!;
    const verifyPhase = task.phases.find((p) => p.id === 'verify')!;
    applyPhase.status = 'succeeded';
    applyPhase.endedAt = nowIso();
    verifyPhase.status = 'running';
    verifyPhase.startedAt = nowIso();
    task.progress = 3;
    task.updatedAt = nowIso();
    const entry: TaskLogEntry = {
      seq: baseLogSeq + 2,
      at: nowIso(),
      level: 'info',
      message: 'Apply complete; verifying health',
    };
    task.logs.push(entry);
    steps.push({ task, appendedLog: entry });
  }

  // Step 3: verify -> succeeded (terminal).
  {
    const task = clone(mockRunningTask);
    const verifyPhase = task.phases.find((p) => p.id === 'verify')!;
    verifyPhase.status = 'succeeded';
    verifyPhase.endedAt = nowIso();
    task.state = 'succeeded';
    task.progress = 4;
    task.updatedAt = nowIso();
    const entry: TaskLogEntry = {
      seq: baseLogSeq + 3,
      at: nowIso(),
      level: 'info',
      message: 'Health check passed; task succeeded',
    };
    task.logs.push(entry);
    steps.push({ task, appendedLog: entry });
  }

  return steps;
}

const notFound = (refId: string, what: string): Result<never> =>
  err('not_found', 'not_found', `${what} not found`, { refId });

const mockAvailableKernels: KernelPackage[] = [
  {
    name: 'linux-image-6.1.0-31-amd64',
    version: '6.1.0-31',
    architecture: 'amd64',
  },
];

class MockApiClient implements ApiClient {
  bindHostnameToInbound(nodeId: string, inboundId: string, input: HostnameBindingInput): Promise<Result<NodeDraft>> { return unavailableApiClient.bindHostnameToInbound(nodeId, inboundId, input); }
  buildCFXHTTPPreset(nodeId: string, input: CFXHTTPPresetInput, signal?: AbortSignal): Promise<Result<CFXHTTPPreset>> { return unavailableApiClient.buildCFXHTTPPreset(nodeId, input, signal); }
  listRelays(): Promise<Result<RelayView[]>> { return unavailableApiClient.listRelays(); }
  createRelay(input: RelayCreate): Promise<Result<RelayMutation>> { return unavailableApiClient.createRelay(input); }
  updateRelay(id: string, patch: Partial<RelayConnection>): Promise<Result<RelayMutation>> { return unavailableApiClient.updateRelay(id,patch); }
  deleteRelay(id: string): Promise<Result<RelayMutation>> { return unavailableApiClient.deleteRelay(id); }
  deployRelay(id: string): Promise<Result<TaskRecord[]>> { return unavailableApiClient.deployRelay(id); }

  exportNodeDraft(nodeId: string, signal?: AbortSignal, format?: DraftExportFormat): Promise<Result<DraftExportAttachment>> { return unavailableApiClient.exportNodeDraft(nodeId, signal, format); }
  backupController(signal?: AbortSignal): Promise<Result<ControllerBackup>> { return unavailableApiClient.backupController(signal); }
  previewControllerRestore(file: File, signal?: AbortSignal): Promise<Result<ControllerRestorePreview>> { return unavailableApiClient.previewControllerRestore(file, signal); }
  restoreController(file: File): Promise<Result<TaskRecord>> { return unavailableApiClient.restoreController(file); }
  backupNode(nodeId: string, signal?: AbortSignal): Promise<Result<NodeBackup>> { return unavailableApiClient.backupNode(nodeId, signal); }
  previewNodeRestore(nodeId: string, file: File, signal?: AbortSignal): Promise<Result<NodeRestorePreview>> { return unavailableApiClient.previewNodeRestore(nodeId, file, signal); }
  restoreNode(nodeId: string, file: File): Promise<Result<TaskRecord>> { return unavailableApiClient.restoreNode(nodeId, file); }
  readNodeRestoreState(nodeId: string, taskId: string): Promise<Result<NodeRestoreReceipt>> { return unavailableApiClient.readNodeRestoreState(nodeId, taskId); }
  ddNode(nodeId: string, input: NodeDDInput): Promise<Result<TaskRecord>> { return unavailableApiClient.ddNode(nodeId, input); }
  resumeNodeDD(taskId: string, input: NodeDDResumeInput): Promise<Result<TaskRecord>> { return unavailableApiClient.resumeNodeDD(taskId, input); }
  listCloudflareProviders(): Promise<Result<CloudflareProvider[]>> { return unavailableApiClient.listCloudflareProviders(); }
  getDNSRecords(hostnameId: string): Promise<Result<DNSRecords>> { return unavailableApiClient.getDNSRecords(hostnameId); }
  upsertDNSRecord(hostnameId: string, input: DNSUpsertInput): Promise<Result<TaskRecord>> { return unavailableApiClient.upsertDNSRecord(hostnameId, input); }
  setDNSProxy(hostnameId: string, recordId: string, proxied: boolean): Promise<Result<TaskRecord>> { return unavailableApiClient.setDNSProxy(hostnameId, recordId, proxied); }
  createCloudflareProvider(input: CreateCloudflareProvider): Promise<Result<CloudflareProvider>> { return unavailableApiClient.createCloudflareProvider(input); }
  listCertificateHostnames(nodeId?: string, providerId?: string): Promise<Result<CertificateHostname[]>> { return unavailableApiClient.listCertificateHostnames(nodeId, providerId); }
  createCertificateHostname(input: CreateCertificateHostname): Promise<Result<CertificateHostname>> { return unavailableApiClient.createCertificateHostname(input); }
  listCertificateProfiles(nodeId?: string): Promise<Result<CertificateProfile[]>> { return unavailableApiClient.listCertificateProfiles(nodeId); }
  createCertificateProfile(input: CreateCertificateProfile): Promise<Result<CertificateProfile>> { return unavailableApiClient.createCertificateProfile(input); }
  getCertificateStatus(nodeId: string): Promise<Result<CertificateStatus>> { return unavailableApiClient.getCertificateStatus(nodeId); }
  issueCertificate(nodeId: string, profileId: string): Promise<Result<TaskRecord>> { return unavailableApiClient.issueCertificate(nodeId, profileId); }
  renewCertificate(nodeId: string, profileId: string): Promise<Result<TaskRecord>> { return unavailableApiClient.renewCertificate(nodeId, profileId); }

  watchTaskRecordEvents(taskId: string, after: string, observer: TaskRecordObserver): () => void {
    return unavailableApiClient.watchTaskRecordEvents(taskId, after, observer);
  }
  cloneNode(sourceId: string, input: CloneNodeInput): Promise<Result<CloneNodeResult>> { return unavailableApiClient.cloneNode(sourceId, input); }
  exportAllClients(input: AllClientsExportRequest): Promise<Result<AllClientsExportResult>> { return unavailableApiClient.exportAllClients(input); }
  exportStaticSubscription(input: StaticExportRequest): Promise<Result<StaticExportResult>> { return unavailableApiClient.exportStaticSubscription(input); }
  readonly kind = 'mock' as const;
  generateRealityShortID(signal?: AbortSignal) { return unavailableApiClient.generateRealityShortID(signal); }
  generateWARPParameters(signal?: AbortSignal) { return unavailableApiClient.generateWARPParameters(signal); }
  importWARPParameters(input: WARPImportInput, signal?: AbortSignal) { return unavailableApiClient.importWARPParameters(input, signal); }
  generateRealityKeyPair(signal?: AbortSignal) { return unavailableApiClient.generateRealityKeyPair(signal); }

  listCredentials(): Promise<Result<CredentialView[]>> { return unavailableApiClient.listCredentials(); }
  createCredential(input: CreateCredentialInput): Promise<Result<CredentialView>> { return unavailableApiClient.createCredential(input); }
  deleteCredential(id: string): Promise<Result<CredentialDeleteReport>> { return unavailableApiClient.deleteCredential(id); }
  updateCredential(id: string, patch: CredentialUpdatePatch): Promise<Result<CredentialView>> { return unavailableApiClient.updateCredential(id, patch); }
  updateNode(nodeId: string, patch: NodeUpdatePatch): Promise<Result<CreatedNode>> { return unavailableApiClient.updateNode(nodeId, patch); }
  deleteNode(nodeId: string): Promise<Result<NodeDeleteReport>> { return unavailableApiClient.deleteNode(nodeId); }
  getPasswordPolicy(nodeId: string): Promise<Result<PasswordPolicyState>> { return unavailableApiClient.getPasswordPolicy(nodeId); }
  continueDownload(nodeId: string, after: string, target: RecoveryTarget, password: string): Promise<Result<TaskRecord>> { return unavailableApiClient.continueDownload(nodeId, after, target, password); }
  continuePasswordPolicy(nodeId: string, after: string): Promise<Result<TaskRecord>> { return unavailableApiClient.continuePasswordPolicy(nodeId, after); }
  onboardNode(input: OnboardNodeInput): Promise<Result<TaskRecord>> { return unavailableApiClient.onboardNode(input); }
  createNode(input: CreateNodeInput): Promise<Result<CreatedNode>> { return unavailableApiClient.createNode(input); }
  verifyNodeAuth(nodeId: string, input: EditAuthInput): Promise<Result<EditAuthCheck[]>> { return unavailableApiClient.verifyNodeAuth(nodeId, input); }
  testNodeSSH(nodeId: string): Promise<Result<SSHTestResult>> { return unavailableApiClient.testNodeSSH(nodeId); }
  confirmHostKey(nodeId: string, input: ConfirmHostKeyInput): Promise<Result<HostKeyConfirmation>> { return unavailableApiClient.confirmHostKey(nodeId, input); }
  getCoreVersions(): Promise<Result<CoreVersions>> { return unavailableApiClient.getCoreVersions(); }
  getOfficialCoreVersions(): Promise<Result<OfficialCoreVersions>> { return unavailableApiClient.getOfficialCoreVersions(); }
  getInstalledCoreFiles(nodeId: string, core: VersionedCore): Promise<Result<InstalledCoreFiles>> { return unavailableApiClient.getInstalledCoreFiles(nodeId, core); }
  installCore(nodeId: string, version: string, core?: VersionedCore): Promise<Result<TaskRecord>> { return unavailableApiClient.installCore(nodeId, version, core); }
  updateNodeManagement(nodeId: string, nodeRelease: string): Promise<Result<TaskRecord>> { return unavailableApiClient.updateNodeManagement(nodeId, nodeRelease); }
  bootstrapNode(nodeId: string, input: BootstrapInput): Promise<Result<TaskRecord>> { return unavailableApiClient.bootstrapNode(nodeId, input); }

  async getNodeQuota(_id: string): Promise<Result<NodeQuotaPolicy>> { return err('network', 'unreachable', 'Traffic policy provider unavailable'); }
  async patchNodeQuota(_id: string, _patch: NodeQuotaPatch): Promise<Result<NodeQuotaSave>> { return err('network', 'unreachable', 'Traffic policy provider unavailable'); }
  async getClientTrafficPolicy(_id: string): Promise<Result<ClientTrafficPolicy>> { return err('network', 'unreachable', 'Traffic policy provider unavailable'); }
  async patchClientTrafficPolicy(_id: string, _patch: ClientTrafficPatch): Promise<Result<ClientTrafficSave>> { return err('network', 'unreachable', 'Traffic policy provider unavailable'); }


  /** Live task store keyed by id; the running task is mutated over time. */
  private tasks: Map<string, Task> = new Map(mockTasks.map((t) => [t.id, clone(t)]));

  /** Active subscriptions for a given task id. */
  private watchers = new Map<string, Set<TaskObserver>>();

  getNodeHealthCards(): Promise<Result<NodeHealthCard[]>> { return unavailableApiClient.getNodeHealthCards(); }
  getProbeSelections(nodeId: string): Promise<Result<ProbeRecord[]>> { return unavailableApiClient.getProbeSelections(nodeId); }
  putProbeSelections(nodeId: string, selections: ProbeSelection[]): Promise<Result<ProbeRecord[]>> { return unavailableApiClient.putProbeSelections(nodeId, selections); }
  probeNode(nodeId: string): Promise<Result<TaskRecord>> { return unavailableApiClient.probeNode(nodeId); }
  async getDashboardSummary(): Promise<Result<DashboardSummary>> {
    await delay(READ_LATENCY_MS);
    const summary: DashboardSummary = {
      ...mockDashboardSummary,
      generatedAt: nowIso(),
    };
    return ok(summary);
  }

  async getClientTrafficHistory(_query: ClientTrafficHistoryQuery): Promise<Result<ClientTrafficHistory>> { return err('network', 'unreachable', 'Client traffic history provider unavailable'); }
  async getNodeScopeHistory(_id: string, _query: NodeScopeHistoryQuery): Promise<Result<NodeScopeHistory>> { return err('network', 'unreachable', 'Scope history provider unavailable'); }
  async getNodeResourceHistory(_id: string, _query: NodeResourceHistoryQuery): Promise<Result<NodeResourceHistory>> { return err('network', 'unreachable', 'Resource history provider unavailable'); }
  async getNodeTrafficHistory(_id: string, _query: NodeTrafficHistoryQuery): Promise<Result<NodeTrafficHistory>> { return err('network', 'unreachable', 'Traffic history provider unavailable'); }
  async getNodeDetail(_id: string): Promise<Result<SavedNodeDetail>> { return err('network', 'unreachable', 'Saved observation provider unavailable'); }
  async listNodes(): Promise<Result<NodeSummary[]>> {
    await delay(READ_LATENCY_MS);
    return ok(clone(mockNodes));
  }

  installKernel(_nodeId: string, _selection: KernelPackage): Promise<Result<TaskRecord>> {
    return unavailableApiClient.runAptUpdate(_nodeId);
  }

  getKernelDefault(nodeId: string): Promise<Result<KernelDefaultState>> {
    return unavailableApiClient.getKernelDefault(nodeId);
  }

  getCoreServiceLogs(nodeId: string, core: VersionedCore): Promise<Result<CoreServiceLogs>> {
    return unavailableApiClient.getCoreServiceLogs(nodeId, core);
  }

  setDefaultKernel(nodeId: string, selection: KernelDefaultSelection): Promise<Result<TaskRecord>> {
    return unavailableApiClient.setDefaultKernel(nodeId, selection);
  }

  previewRouteTuning(input: RouteTuningInput, signal?: AbortSignal): Promise<Result<RouteTuningPlan>> {
    return unavailableApiClient.previewRouteTuning(input, signal);
  }

  applyRouteTuning(nodeId: string, input: RouteTuningInput, previewId: string): Promise<Result<TaskRecord>> {
    return unavailableApiClient.applyRouteTuning(nodeId, input, previewId);
  }

  previewRouteRestore(nodeId: string, taskId: string, signal?: AbortSignal): Promise<Result<RouteTuningRestorePlan>> {
    return unavailableApiClient.previewRouteRestore(nodeId, taskId, signal);
  }

  restoreRouteTuning(nodeId: string, taskId: string, previewId: string): Promise<Result<TaskRecord>> {
    return unavailableApiClient.restoreRouteTuning(nodeId, taskId, previewId);
  }

  applyNetworkTuning(nodeId: string, preset: NetworkTuningPreset): Promise<Result<TaskRecord>> {
    return unavailableApiClient.applyNetworkTuning(nodeId, preset);
  }

  prepareProviderCleanup(nodeId: string, selection: CleanupSelection, signal?: AbortSignal): Promise<Result<CleanupPlan>> { return unavailableApiClient.prepareProviderCleanup(nodeId, selection, signal); }
  removeProviderBloat(nodeId: string, request: CleanupRequest): Promise<Result<TaskRecord>> { return unavailableApiClient.removeProviderBloat(nodeId, request); }

  listCommandTemplates(): Promise<Result<CommandTemplate[]>> { return unavailableApiClient.listCommandTemplates(); }
  previewCommandTemplate(nodeId: string, templateId: string, input: CommandTemplateInput): Promise<Result<CommandTemplatePreview>> { return unavailableApiClient.previewCommandTemplate(nodeId, templateId, input); }
  runCommandTemplate(nodeId: string, templateId: string, input: CommandTemplateInput): Promise<Result<TaskRecord>> { return unavailableApiClient.runCommandTemplate(nodeId, templateId, input); }

  listCommandPresets(): Promise<Result<CommandPreset[]>> { return unavailableApiClient.listCommandPresets(); }
  createCommandPreset(input: CommandPresetInput): Promise<Result<CommandPreset>> { return unavailableApiClient.createCommandPreset(input); }
  updateCommandPreset(id: string, input: CommandPresetInput): Promise<Result<CommandPreset>> { return unavailableApiClient.updateCommandPreset(id, input); }
  deleteCommandPreset(id: string): Promise<Result<CommandPresetDelete>> { return unavailableApiClient.deleteCommandPreset(id); }

  runCustomCommand(nodeId: string, command: string): Promise<Result<TaskRecord>> {
    return unavailableApiClient.runCustomCommand(nodeId, command);
  }

  runSystemUpgrade(nodeId: string, mode: SystemUpgradeMode): Promise<Result<TaskRecord>> {
    return unavailableApiClient.runSystemUpgrade(nodeId, mode);
  }

  runAptUpdate(nodeId: string): Promise<Result<TaskRecord>> {
    return unavailableApiClient.runAptUpdate(nodeId);
  }

  rebootNode(nodeId: string): Promise<Result<TaskRecord>> {
    return unavailableApiClient.rebootNode(nodeId);
  }

  async listAvailableKernels(_nodeId: string): Promise<Result<KernelPackage[]>> {
    await delay(READ_LATENCY_MS);
    return ok(clone(mockAvailableKernels));
  }

  listRevisions(nodeId: string): Promise<Result<RevisionSummary[]>> { return unavailableApiClient.listRevisions(nodeId); }
  restoreDraft(nodeId: string, revisionId: string): Promise<Result<NodeDraft>> { return unavailableApiClient.restoreDraft(nodeId, revisionId); }

 createTemplate(input: TemplateInput) { return unavailableApiClient.createTemplate(input); }
 updateTemplate(id: string, input: TemplateInput) { return unavailableApiClient.updateTemplate(id, input); }
 deleteTemplate(id: string): Promise<Result<TemplateDeleteReport>> { return unavailableApiClient.deleteTemplate(id); }
 getTemplate(id: string): Promise<Result<TemplateView>> { return unavailableApiClient.getTemplate(id); }
 listTemplates(): Promise<Result<TemplateView[]>> { return unavailableApiClient.listTemplates(); }
 instantiateTemplate(id: string, input: TemplateInstantiateInput): Promise<Result<TemplateInstantiateResult>> { return unavailableApiClient.instantiateTemplate(id, input); }
  copyOutbound(sourceNodeId: string, outboundId: string, input: CopyOutboundInput): Promise<Result<CopyOutboundResult>> { return unavailableApiClient.copyOutbound(sourceNodeId, outboundId, input); }
  copyInbound(sourceNodeId: string, inboundId: string, input: CopyInboundInput): Promise<Result<CopyInboundResult>> { return unavailableApiClient.copyInbound(sourceNodeId, inboundId, input); }
  importNodeDraft(nodeId: string, file: File, signal?: AbortSignal, format?: DraftImportFormat): Promise<Result<NodeDraft>> { return unavailableApiClient.importNodeDraft(nodeId, file, signal, format); }

  async getDraft(_nodeId: string): Promise<Result<DraftView>> {
    return err('network', 'unreachable', 'Persisted Draft workspace is unavailable from the explicit mock.');
  }

  async patchDraft(_nodeId: string, _patch: DraftPatch): Promise<Result<NodeDraft>> {
    return err('network', 'unreachable', 'Persisted Draft workspace is unavailable from the explicit mock.');
  }

  async validateDraft(_nodeId: string): Promise<Result<DraftValidation>> {
    return err('network', 'unreachable', 'Persisted Draft workspace is unavailable from the explicit mock.');
  }

  async compileDraft(_nodeId: string): Promise<Result<DraftCompilation>> {
    return err('network', 'unreachable', 'Persisted Draft workspace is unavailable from the explicit mock.');
  }

  async diffDraft(_nodeId: string): Promise<Result<DraftDiff>> {
    return err('network', 'unreachable', 'Saved Draft comparison is unavailable from the explicit mock.');
  }

  resetClientTraffic(clientId: string) { return unavailableApiClient.resetClientTraffic(clientId); }
  getNodeTraffic(nodeId: string) { return unavailableApiClient.getNodeTraffic(nodeId); }
  resetNodeTraffic(nodeId: string) { return unavailableApiClient.resetNodeTraffic(nodeId); }
  getClientSync(clientId: string): Promise<Result<ClientSync>> { return unavailableApiClient.getClientSync(clientId); }
  getClientCycle(clientId: string): Promise<Result<ClientCycle>> { return unavailableApiClient.getClientCycle(clientId); }
 getClientObservation(clientId: string): Promise<Result<ClientObservation>> { return unavailableApiClient.getClientObservation(clientId); }
  getClientTraffic(clientId: string) { return unavailableApiClient.getClientTraffic(clientId); }
  listClients(): Promise<Result<GlobalClient[]>> { return unavailableApiClient.listClients(); }
  createClient(input: CreateClientInput): Promise<Result<GlobalClient>> { return unavailableApiClient.createClient(input); }
  getClient(clientId: string): Promise<Result<GlobalClient>> { return unavailableApiClient.getClient(clientId); }
  updateClient(clientId: string, patch: ClientPatch): Promise<Result<ClientUpdate>> { return unavailableApiClient.updateClient(clientId, patch); }
  deleteClient(clientId: string): Promise<Result<ClientDeleteReport>> { return unavailableApiClient.deleteClient(clientId); }
  unassignClient(clientId: string, nodeId: string): Promise<Result<ClientDeleteReport>> { return unavailableApiClient.unassignClient(clientId, nodeId); }
  updateNodeClientBinding(nodeId: string, clientId: string, patch: NodeClientBindingPatch): Promise<Result<NodeClientBinding>> { return unavailableApiClient.updateNodeClientBinding(nodeId, clientId, patch); }
  assignClient(clientId: string, input: AssignClientInput): Promise<Result<NodeClientBinding>> { return unavailableApiClient.assignClient(clientId, input); }

  async getNode(id: string): Promise<Result<NodeDetail>> {
    await delay(READ_LATENCY_MS);
    const detail = mockNodeDetails[id];
    if (!detail) return notFound(id, 'Node');
    return ok(clone(detail));
  }

  async getXrayConfig(nodeId: string): Promise<Result<XrayConfigSnapshot>> {
    await delay(READ_LATENCY_MS);
    const cfg = mockXrayConfigs[nodeId];
    if (!cfg) return notFound(nodeId, 'Xray config for node');
    return ok(clone(cfg));
  }

  async listTaskRecords(): Promise<Result<TaskRecord[]>> {
    await delay(READ_LATENCY_MS);
    return err(
      'network',
      'unreachable',
      'Task records are not available from the explicit rich-task mock.',
    );
  }

  async listTasks(): Promise<Result<Task[]>> {
    await delay(READ_LATENCY_MS);
    return ok([...this.tasks.values()].map(clone));
  }

  reviewPush(_nodeId: string): Promise<Result<PushReview>> { return unavailableApiClient.reviewPush(_nodeId); }
  async pushNodeConfig(_nodeId: string): Promise<Result<TaskRecord>> {
    return err('network', 'unreachable', 'Saved configuration Push is unavailable from the explicit mock.');
  }

  async getTaskRecord(_taskId: string): Promise<Result<TaskRecord>> {
    return err('network', 'unreachable', 'Task records are unavailable from the explicit rich-task mock.');
  }

  async getTask(id: string): Promise<Result<Task>> {
    await delay(READ_LATENCY_MS);
    const task = this.tasks.get(id);
    if (!task) return notFound(id, 'Task');
    return ok(clone(task));
  }

  /**
   * Subscribe to scripted updates for the running task. For other task ids the
   * observer is called once with the current snapshot and never again. Returns
   * an unsubscribe function.
   */
  watchTask(id: string, observer: TaskObserver): () => void {
    const task = this.tasks.get(id);
    if (!task) {
      // Surface a synthetic fault so the UI's error path is exercised.
      const error: ApiError = {
        phase: 'not_found',
        cause: 'not_found',
        message: 'Task not found',
        refId: id,
      };
      // Observers cannot receive a Result, but the contract says never swallow:
      // route the failure through a synthesized failed task update so it is
      // visible. (Components should normally use getTask for initial load.)
      observer.onTask({
        id,
        kind: 'xray_apply',
        target: 'unknown',
        state: 'failed',
        progress: 0,
        createdAt: nowIso(),
        updatedAt: nowIso(),
        phases: [{ id: 'fetch', label: 'Fetch', status: 'failed', message: error.message }],
        logs: [{ seq: 1, at: nowIso(), level: 'error', message: error.message }],
      });
      return () => undefined;
    }

    let observers = this.watchers.get(id);
    if (!observers) {
      observers = new Set();
      this.watchers.set(id, observers);
    }
    observers.add(observer);

    // Emit the current snapshot immediately.
    observer.onTask(clone(task));

    // Only the running task has a scripted progression.
    if (task.state === 'running') {
      void this.runScript(id);
    }

    return () => {
      const set = this.watchers.get(id);
      if (set) {
        set.delete(observer);
        if (set.size === 0) this.watchers.delete(id);
      }
    };
  }

  /** Drive the running task through its script once, then stop. */
  private async runScript(id: string): Promise<void> {
    // Guard against multiple concurrent script runs for the same task.
    if (this.runningScripts.has(id)) return;
    this.runningScripts.add(id);

    const steps = buildRunningTaskScript();
    // Skip step 0 (initial snapshot) since we already emitted it.
    for (let i = 1; i < steps.length; i++) {
      await delay(1500);
      const { task, appendedLog } = steps[i];
      this.tasks.set(id, clone(task));
      const set = this.watchers.get(id);
      if (!set) break;
      for (const observer of set) {
        observer.onTask(clone(task));
        if (appendedLog) observer.onLog?.(clone(appendedLog));
      }
      if (task.state !== 'running') break;
    }

    this.runningScripts.delete(id);
  }

  private runningScripts = new Set<string>();
}

/** Shared singleton mock client instance. */
export const mockApiClient: ApiClient = new MockApiClient();

import type { OnboardNodeInput } from './types';
import type { CommandTemplate, CommandTemplateInput, CommandTemplatePreview } from './types';
import type { DraftExportAttachment, DraftExportFormat, DraftImportFormat } from './types';
import type { CommandPreset, CommandPresetInput, CommandPresetDelete } from './types';
import type { CFXHTTPPreset, CFXHTTPPresetInput, HostnameBindingInput } from '../features/certificates/types';
import type { DNSRecords, DNSUpsertInput } from './types';
import type { CoreServiceLogs, CoreVersions, InstalledCoreFiles, OfficialCoreVersions, VersionedCore } from './types';
import type { WARPImportInput, WARPParameters } from './types';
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
 * The swappable data-access boundary for XUI web.
 *
 * The UI talks ONLY to an `ApiClient`. Production uses the real REST
 * implementation. A mock implementation may be supplied explicitly for
 * development, tests, or demos without changing any component.
 *
 * Design rules:
 *  - Every method returns a `Result<T>`. No method throws for expected
 *    failures; all failures surface as a structured `ApiError`.
 *  - Read methods are async to model real I/O.
 *  - "Observable" Task accessors (`watchTask`) return an unsubscribe function
 *    so subscribers can simulate streaming phase/log updates from the mock.
 */

import type { Result } from './errors';
import type {
  RealityKeyPair,
  RealityShortID,
  CredentialView, CredentialDeleteReport, NodeDeleteReport, CredentialUpdatePatch, CreateCredentialInput, CreateNodeInput, NodeUpdatePatch, CreatedNode, EditAuthInput, EditAuthCheck, SSHTestResult, ConfirmHostKeyInput, HostKeyConfirmation, BootstrapInput,
  NodeTraffic, NodeQuotaPolicy, ClientTraffic, ClientTrafficPolicy, NodeQuotaPatch, ClientTrafficPatch, NodeQuotaSave, ClientTrafficSave,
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
	TaskLogRecord,
  TaskLogEntry,
  XrayConfigSnapshot,
} from './types';

/** Observer for streaming Task updates (phases + appended log lines). */
export interface TaskObserver {
  /** Called whenever the task's phases or state change. */
  onTask: (task: Task) => void;
  /** Called for each newly appended log line (after onTask for the same tick). */
  onLog?: (entry: TaskLogEntry) => void;
}

export interface TaskRecordObserver {
  onTask: (task: TaskRecord) => void;
  onLog: (log: TaskLogRecord) => void;
  onPage: (after: string) => void;
  onEnd: (after: string) => void;
  onError: (error: import('./errors').ApiError) => void;
}

export interface ApiClient {
  exportNodeDraft(nodeId: string, signal?: AbortSignal, format?: DraftExportFormat): Promise<Result<DraftExportAttachment>>;
  bindHostnameToInbound(nodeId: string, inboundId: string, input: HostnameBindingInput): Promise<Result<NodeDraft>>;
  buildCFXHTTPPreset(nodeId: string, input: CFXHTTPPresetInput, signal?: AbortSignal): Promise<Result<CFXHTTPPreset>>;
  getCoreVersions(core?: VersionedCore, purpose?: 'bootstrap'): Promise<Result<CoreVersions>>;
  getOfficialCoreVersions(core?: VersionedCore): Promise<Result<OfficialCoreVersions>>;
  getInstalledCoreFiles(nodeId: string, core: VersionedCore): Promise<Result<InstalledCoreFiles>>;
  installCore(nodeId: string, version: string, core?: VersionedCore): Promise<Result<TaskRecord>>;
  updateNodeManagement(nodeId: string, nodeRelease: string): Promise<Result<TaskRecord>>;
  listRelays(): Promise<Result<RelayView[]>>;
  createRelay(input: RelayCreate): Promise<Result<RelayMutation>>;
  updateRelay(id: string, patch: Partial<RelayConnection>): Promise<Result<RelayMutation>>;
  deleteRelay(id: string): Promise<Result<RelayMutation>>;
  deployRelay(id: string): Promise<Result<TaskRecord[]>>;

  backupController(signal?: AbortSignal): Promise<Result<ControllerBackup>>;
  previewControllerRestore(file: File, signal?: AbortSignal): Promise<Result<ControllerRestorePreview>>;
  restoreController(file: File): Promise<Result<TaskRecord>>;
  backupNode(nodeId: string, signal?: AbortSignal): Promise<Result<NodeBackup>>;
  previewNodeRestore(nodeId: string, file: File, signal?: AbortSignal): Promise<Result<NodeRestorePreview>>;
  restoreNode(nodeId: string, file: File): Promise<Result<TaskRecord>>;
  readNodeRestoreState(nodeId: string, taskId: string): Promise<Result<NodeRestoreReceipt>>;
  listCloudflareProviders(): Promise<Result<CloudflareProvider[]>>;
  getDNSRecords(hostnameId: string): Promise<Result<DNSRecords>>;
  upsertDNSRecord(hostnameId: string, input: DNSUpsertInput): Promise<Result<TaskRecord>>;
  setDNSProxy(hostnameId: string, recordId: string, proxied: boolean): Promise<Result<TaskRecord>>;
  createCloudflareProvider(input: CreateCloudflareProvider): Promise<Result<CloudflareProvider>>;
  listCertificateHostnames(nodeId?: string, providerId?: string): Promise<Result<CertificateHostname[]>>;
  createCertificateHostname(input: CreateCertificateHostname): Promise<Result<CertificateHostname>>;
  listCertificateProfiles(nodeId?: string): Promise<Result<CertificateProfile[]>>;
  createCertificateProfile(input: CreateCertificateProfile): Promise<Result<CertificateProfile>>;
  getCertificateStatus(nodeId: string): Promise<Result<CertificateStatus>>;
  issueCertificate(nodeId: string, profileId: string): Promise<Result<TaskRecord>>;
  renewCertificate(nodeId: string, profileId: string): Promise<Result<TaskRecord>>;

 getClientTrafficHistory(query: ClientTrafficHistoryQuery): Promise<Result<ClientTrafficHistory>>;
 getNodeScopeHistory(id: string, query: NodeScopeHistoryQuery): Promise<Result<NodeScopeHistory>>;
 getNodeResourceHistory(id: string, query: NodeResourceHistoryQuery): Promise<Result<NodeResourceHistory>>;
 getNodeTrafficHistory(id: string, query: NodeTrafficHistoryQuery): Promise<Result<NodeTrafficHistory>>;
  getNodeHealthCards(): Promise<Result<NodeHealthCard[]>>;
  getProbeSelections(nodeId: string): Promise<Result<ProbeRecord[]>>;
  putProbeSelections(nodeId: string, selections: ProbeSelection[]): Promise<Result<ProbeRecord[]>>;
  probeNode(nodeId: string): Promise<Result<TaskRecord>>;

 createTemplate(input: TemplateInput): Promise<Result<TemplateView>>;
 updateTemplate(id: string, input: TemplateInput): Promise<Result<TemplateView>>;
 deleteTemplate(id: string): Promise<Result<TemplateDeleteReport>>;
 getTemplate(id: string): Promise<Result<TemplateView>>;
 listTemplates(): Promise<Result<TemplateView[]>>;
 instantiateTemplate(id: string, input: TemplateInstantiateInput): Promise<Result<TemplateInstantiateResult>>;

  exportAllClients(input: AllClientsExportRequest): Promise<Result<AllClientsExportResult>>;
  exportStaticSubscription(input: StaticExportRequest): Promise<Result<StaticExportResult>>;
  generateRealityShortID(signal?: AbortSignal): Promise<Result<RealityShortID>>;
  generateWARPParameters(signal?: AbortSignal): Promise<Result<WARPParameters>>;
  importWARPParameters(input: WARPImportInput, signal?: AbortSignal): Promise<Result<WARPParameters>>;
  generateRealityKeyPair(signal?: AbortSignal): Promise<Result<RealityKeyPair>>;
  readonly kind: 'mock' | 'rest' | 'unavailable';
  getNodeQuota(id: string): Promise<Result<NodeQuotaPolicy>>;
  patchNodeQuota(id: string, patch: NodeQuotaPatch): Promise<Result<NodeQuotaSave>>;
  getClientObservation(clientId: string): Promise<Result<ClientObservation>>;
 getClientSync(clientId: string): Promise<Result<ClientSync>>;
 getClientCycle(clientId: string): Promise<Result<ClientCycle>>;
  getClientTraffic(clientId: string): Promise<Result<ClientTraffic>>;
  resetClientTraffic(clientId: string): Promise<Result<TaskRecord>>;
  getNodeTraffic(nodeId: string): Promise<Result<NodeTraffic>>;
  resetNodeTraffic(nodeId: string): Promise<Result<TaskRecord>>;
  getClientTrafficPolicy(id: string): Promise<Result<ClientTrafficPolicy>>;
  patchClientTrafficPolicy(id: string, patch: ClientTrafficPatch): Promise<Result<ClientTrafficSave>>;

  // --- Dashboard ---
  getDashboardSummary(): Promise<Result<DashboardSummary>>;

  // --- Nodes ---
  listCredentials(): Promise<Result<CredentialView[]>>;
  createCredential(input: CreateCredentialInput): Promise<Result<CredentialView>>;
  deleteCredential(id: string): Promise<Result<CredentialDeleteReport>>;
  updateCredential(id: string, patch: CredentialUpdatePatch): Promise<Result<CredentialView>>;
  updateNode(nodeId: string, patch: NodeUpdatePatch): Promise<Result<CreatedNode>>;
  deleteNode(nodeId: string): Promise<Result<NodeDeleteReport>>;
  getPasswordPolicy(nodeId: string): Promise<Result<PasswordPolicyState>>;
  continueDownload(nodeId: string, afterTaskId: string, target: RecoveryTarget, password: string): Promise<Result<TaskRecord>>;
  continuePasswordPolicy(nodeId: string, afterTaskId: string): Promise<Result<TaskRecord>>;
  onboardNode(input: OnboardNodeInput): Promise<Result<TaskRecord>>;
  createNode(input: CreateNodeInput): Promise<Result<CreatedNode>>;
  cloneNode(sourceId: string, input: CloneNodeInput): Promise<Result<CloneNodeResult>>;
  verifyNodeAuth(nodeId: string, input: EditAuthInput): Promise<Result<EditAuthCheck[]>>;
  testNodeSSH(nodeId: string): Promise<Result<SSHTestResult>>;
  confirmHostKey(nodeId: string, input: ConfirmHostKeyInput): Promise<Result<HostKeyConfirmation>>;
  bootstrapNode(nodeId: string, input: BootstrapInput): Promise<Result<TaskRecord>>;
  ddNode(nodeId: string, input: NodeDDInput): Promise<Result<TaskRecord>>;
  resumeNodeDD(taskId: string, input: NodeDDResumeInput): Promise<Result<TaskRecord>>;
  getNodeDetail(id: string): Promise<Result<SavedNodeDetail>>;
  listNodes(): Promise<Result<NodeSummary[]>>;
  listAvailableKernels(nodeId: string): Promise<Result<KernelPackage[]>>;
  getCoreServiceLogs(nodeId: string, core: VersionedCore): Promise<Result<CoreServiceLogs>>;
  installKernel(nodeId: string, selection: KernelPackage): Promise<Result<TaskRecord>>;
  getKernelDefault(nodeId: string): Promise<Result<KernelDefaultState>>;
  setDefaultKernel(nodeId: string, selection: KernelDefaultSelection): Promise<Result<TaskRecord>>;
  applyNetworkTuning(nodeId: string, preset: NetworkTuningPreset): Promise<Result<TaskRecord>>;
  previewRouteTuning(input: RouteTuningInput, signal?: AbortSignal): Promise<Result<RouteTuningPlan>>;
  applyRouteTuning(nodeId: string, input: RouteTuningInput, previewId: string): Promise<Result<TaskRecord>>;
  previewRouteRestore(nodeId: string, taskId: string, signal?: AbortSignal): Promise<Result<RouteTuningRestorePlan>>;
  restoreRouteTuning(nodeId: string, taskId: string, previewId: string): Promise<Result<TaskRecord>>;
  prepareProviderCleanup(nodeId: string, selection: CleanupSelection, signal?: AbortSignal): Promise<Result<CleanupPlan>>;
  removeProviderBloat(nodeId: string, request: CleanupRequest): Promise<Result<TaskRecord>>;
  listCommandTemplates(): Promise<Result<CommandTemplate[]>>;
  previewCommandTemplate(nodeId: string, templateId: string, input: CommandTemplateInput): Promise<Result<CommandTemplatePreview>>;
  runCommandTemplate(nodeId: string, templateId: string, input: CommandTemplateInput): Promise<Result<TaskRecord>>;

  listCommandPresets(): Promise<Result<CommandPreset[]>>;
  createCommandPreset(input: CommandPresetInput): Promise<Result<CommandPreset>>;
  updateCommandPreset(id: string, input: CommandPresetInput): Promise<Result<CommandPreset>>;
  deleteCommandPreset(id: string): Promise<Result<CommandPresetDelete>>;
  runCustomCommand(nodeId: string, command: string): Promise<Result<TaskRecord>>;
  runSystemUpgrade(nodeId: string, mode: SystemUpgradeMode): Promise<Result<TaskRecord>>;
  runAptUpdate(nodeId: string): Promise<Result<TaskRecord>>;
  rebootNode(nodeId: string): Promise<Result<TaskRecord>>;
  getNode(id: string): Promise<Result<NodeDetail>>;
  getXrayConfig(nodeId: string): Promise<Result<XrayConfigSnapshot>>;
  /** Push only the node's centrally saved configuration; acceptance is not application. */
  reviewPush(nodeId: string): Promise<Result<PushReview>>;
  pushNodeConfig(nodeId: string, digest?: string): Promise<Result<TaskRecord>>;

  // --- Persisted Draft workspace ---
  listRevisions(nodeId: string): Promise<Result<RevisionSummary[]>>;
  restoreDraft(nodeId: string, revisionId: string): Promise<Result<NodeDraft>>;
  copyOutbound(sourceNodeId: string, outboundId: string, input: CopyOutboundInput): Promise<Result<CopyOutboundResult>>;
  copyInbound(sourceNodeId: string, inboundId: string, input: CopyInboundInput): Promise<Result<CopyInboundResult>>;
  importNodeDraft(nodeId: string, file: File, signal?: AbortSignal, format?: DraftImportFormat): Promise<Result<NodeDraft>>;
  getDraft(nodeId: string): Promise<Result<DraftView>>;
  patchDraft(nodeId: string, patch: DraftPatch): Promise<Result<NodeDraft>>;
  validateDraft(nodeId: string): Promise<Result<DraftValidation>>;
  compileDraft(nodeId: string): Promise<Result<DraftCompilation>>;
  diffDraft(nodeId: string): Promise<Result<DraftDiff>>;

  // --- Global identities and independent complete node bindings ---
  listClients(): Promise<Result<GlobalClient[]>>;
  createClient(input: CreateClientInput): Promise<Result<GlobalClient>>;
  getClient(clientId: string): Promise<Result<GlobalClient>>;
  updateClient(clientId: string, patch: ClientPatch): Promise<Result<ClientUpdate>>;
  deleteClient(clientId: string): Promise<Result<ClientDeleteReport>>;
  unassignClient(clientId: string, nodeId: string): Promise<Result<ClientDeleteReport>>;
  updateNodeClientBinding(nodeId: string, clientId: string, patch: NodeClientBindingPatch): Promise<Result<NodeClientBinding>>;
  assignClient(clientId: string, input: AssignClientInput): Promise<Result<NodeClientBinding>>;

  // --- Tasks ---
  /** Read-only nine-field records for the independent Tasks page. */
  listTaskRecords(): Promise<Result<TaskRecord[]>>;
  /** Read the exact accepted Task ID without converting to a rich Task. */
  getTaskRecord(taskId: string): Promise<Result<TaskRecord>>;
  watchTaskRecordEvents(taskId: string, after: string, observer: TaskRecordObserver): () => void;
  listTasks(): Promise<Result<Task[]>>;
  getTask(id: string): Promise<Result<Task>>;
  /** Subscribe to observable Task updates. Returns an unsubscribe function. */
  watchTask(id: string, observer: TaskObserver): () => void;
}

/**
 * Type guard helpers so consumers can narrow `Result` ergonomically. Exported
 * for tests and components that prefer function-style checks.
 */
export const isOk = <T>(r: Result<T>): r is { ok: true; value: T } => r.ok;
export const isErr = <T>(r: Result<T>): r is { ok: false; error: import('./errors').ApiError } =>
  !r.ok;

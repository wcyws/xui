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
 * Honest production default while no real REST provider exists.
 *
 * Every read returns a structured unavailable result and no fixture data. The
 * task observer has no stream to subscribe to, so it returns a no-op
 * unsubscribe function without invoking the observer or scheduling work.
 */

import type { ApiClient, TaskObserver, TaskRecordObserver } from './ApiClient';
import { err, type Result } from './errors';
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
  XrayConfigSnapshot,
} from './types';

const unavailable = <T>(): Promise<Result<T>> =>
  Promise.resolve(
    err('network', 'unreachable', 'API unavailable: no real REST provider is configured.'),
  );

class UnavailableApiClient implements ApiClient {
  bindHostnameToInbound(_nodeId: string, _inboundId: string, _input: HostnameBindingInput): Promise<Result<NodeDraft>> { return unavailable(); }
  buildCFXHTTPPreset(_nodeId: string, _input: CFXHTTPPresetInput, _signal?: AbortSignal): Promise<Result<CFXHTTPPreset>> { return unavailable(); }
  listRelays(): Promise<Result<RelayView[]>> { return unavailable(); }
  createRelay(_input: RelayCreate): Promise<Result<RelayMutation>> { return unavailable(); }
  updateRelay(_id: string, _patch: Partial<RelayConnection>): Promise<Result<RelayMutation>> { return unavailable(); }
  deleteRelay(_id: string): Promise<Result<RelayMutation>> { return unavailable(); }
  deployRelay(_id: string): Promise<Result<TaskRecord[]>> { return unavailable(); }

  exportNodeDraft(_nodeId: string, _signal?: AbortSignal, _format?: DraftExportFormat): Promise<Result<DraftExportAttachment>> { return unavailable(); }
  backupController(_signal?: AbortSignal): Promise<Result<ControllerBackup>> { return unavailable(); }
  previewControllerRestore(_file: File, _signal?: AbortSignal): Promise<Result<ControllerRestorePreview>> { return unavailable(); }
  restoreController(_file: File): Promise<Result<TaskRecord>> { return unavailable(); }
  backupNode(_nodeId: string, _signal?: AbortSignal): Promise<Result<NodeBackup>> { return unavailable(); }
  previewNodeRestore(_nodeId: string, _file: File, _signal?: AbortSignal): Promise<Result<NodeRestorePreview>> { return unavailable(); }
  restoreNode(_nodeId: string, _file: File): Promise<Result<TaskRecord>> { return unavailable(); }
  readNodeRestoreState(_nodeId: string, _taskId: string): Promise<Result<NodeRestoreReceipt>> { return unavailable(); }
  listCloudflareProviders(): Promise<Result<CloudflareProvider[]>> { return unavailable(); }
  getDNSRecords(_hostnameId: string): Promise<Result<DNSRecords>> { return unavailable(); }
  upsertDNSRecord(_hostnameId: string, _input: DNSUpsertInput): Promise<Result<TaskRecord>> { return unavailable(); }
  setDNSProxy(_hostnameId: string, _recordId: string, _proxied: boolean): Promise<Result<TaskRecord>> { return unavailable(); }
  createCloudflareProvider(_input: CreateCloudflareProvider): Promise<Result<CloudflareProvider>> { return unavailable(); }
  listCertificateHostnames(_nodeId?: string, _providerId?: string): Promise<Result<CertificateHostname[]>> { return unavailable(); }
  createCertificateHostname(_input: CreateCertificateHostname): Promise<Result<CertificateHostname>> { return unavailable(); }
  listCertificateProfiles(_nodeId?: string): Promise<Result<CertificateProfile[]>> { return unavailable(); }
  createCertificateProfile(_input: CreateCertificateProfile): Promise<Result<CertificateProfile>> { return unavailable(); }
  getCertificateStatus(_nodeId: string): Promise<Result<CertificateStatus>> { return unavailable(); }
  issueCertificate(_nodeId: string, _profileId: string): Promise<Result<TaskRecord>> { return unavailable(); }
  renewCertificate(_nodeId: string, _profileId: string): Promise<Result<TaskRecord>> { return unavailable(); }

  watchTaskRecordEvents(_taskId: string, _after: string, observer: TaskRecordObserver): () => void {
    observer.onError({ phase: 'network', cause: 'unreachable', message: 'Persistent task events are unavailable from this API source.' });
    return () => undefined;
  }
  exportAllClients(_input: AllClientsExportRequest): Promise<Result<AllClientsExportResult>> { return unavailable(); }
  exportStaticSubscription(_input: StaticExportRequest): Promise<Result<StaticExportResult>> { return unavailable(); }
  readonly kind = 'unavailable' as const;
  generateRealityShortID(_signal?: AbortSignal): Promise<Result<RealityShortID>> { return unavailable(); }
  generateWARPParameters(_signal?: AbortSignal): Promise<Result<WARPParameters>> { return unavailable(); }
  importWARPParameters(_input: WARPImportInput, _signal?: AbortSignal): Promise<Result<WARPParameters>> { return unavailable(); }
  generateRealityKeyPair(_signal?: AbortSignal): Promise<Result<RealityKeyPair>> { return unavailable(); }

  listCredentials(): Promise<Result<CredentialView[]>> { return unavailable(); }
  createCredential(_input: CreateCredentialInput): Promise<Result<CredentialView>> { return unavailable(); }
  deleteCredential(_id: string): Promise<Result<CredentialDeleteReport>> { return unavailable(); }
  updateCredential(_id: string, _patch: CredentialUpdatePatch): Promise<Result<CredentialView>> { return unavailable(); }
  updateNode(_nodeId: string, _patch: NodeUpdatePatch): Promise<Result<CreatedNode>> { return unavailable(); }
  deleteNode(_nodeId: string): Promise<Result<NodeDeleteReport>> { return unavailable(); }
  getPasswordPolicy(_nodeId: string): Promise<Result<PasswordPolicyState>> { return unavailable(); }
  continueDownload(_nodeId: string, _after: string, _target: RecoveryTarget, _password: string): Promise<Result<TaskRecord>> { return unavailable(); }
  continuePasswordPolicy(_nodeId: string, _after: string): Promise<Result<TaskRecord>> { return unavailable(); }
  onboardNode(_input: OnboardNodeInput): Promise<Result<TaskRecord>> { return unavailable(); }
  createNode(_input: CreateNodeInput): Promise<Result<CreatedNode>> { return unavailable(); }
  cloneNode(_sourceId: string, _input: CloneNodeInput): Promise<Result<CloneNodeResult>> { return unavailable(); }
  verifyNodeAuth(_nodeId: string, _input: EditAuthInput): Promise<Result<EditAuthCheck[]>> { return unavailable(); }
  testNodeSSH(_nodeId: string): Promise<Result<SSHTestResult>> { return unavailable(); }
  confirmHostKey(_nodeId: string, _input: ConfirmHostKeyInput): Promise<Result<HostKeyConfirmation>> { return unavailable(); }
  getCoreVersions(): Promise<Result<CoreVersions>> { return unavailable(); }
  getOfficialCoreVersions(): Promise<Result<OfficialCoreVersions>> { return unavailable(); }
  getInstalledCoreFiles(_nodeId: string, _core: VersionedCore): Promise<Result<InstalledCoreFiles>> { return unavailable(); }
  installCore(_nodeId: string, _version: string, _core?: VersionedCore): Promise<Result<TaskRecord>> { return unavailable(); }
  updateNodeManagement(_nodeId: string, _nodeRelease: string): Promise<Result<TaskRecord>> { return unavailable(); }
  bootstrapNode(_nodeId: string, _input: BootstrapInput): Promise<Result<TaskRecord>> { return unavailable(); }
  ddNode(_nodeId: string, _input: NodeDDInput): Promise<Result<TaskRecord>> { return unavailable(); }
  resumeNodeDD(_taskId: string, _input: NodeDDResumeInput): Promise<Result<TaskRecord>> { return unavailable(); }

  async getNodeQuota(_id: string): Promise<Result<NodeQuotaPolicy>> { return unavailable(); }
  async patchNodeQuota(_id: string, _patch: NodeQuotaPatch): Promise<Result<NodeQuotaSave>> { return unavailable(); }
  resetClientTraffic(_clientId: string): Promise<Result<TaskRecord>> { return unavailable(); }
  getNodeTraffic(_nodeId: string): Promise<Result<NodeTraffic>> { return unavailable(); }
  resetNodeTraffic(_nodeId: string): Promise<Result<TaskRecord>> { return unavailable(); }
  getClientSync(_clientId: string): Promise<Result<ClientSync>> { return unavailable(); }
  getClientCycle(_clientId: string): Promise<Result<ClientCycle>> { return unavailable(); }
 getClientObservation(_clientId: string): Promise<Result<ClientObservation>> { return unavailable(); }
  getClientTraffic(_clientId: string): Promise<Result<ClientTraffic>> { return unavailable(); }
  async getClientTrafficPolicy(_id: string): Promise<Result<ClientTrafficPolicy>> { return unavailable(); }
  async patchClientTrafficPolicy(_id: string, _patch: ClientTrafficPatch): Promise<Result<ClientTrafficSave>> { return unavailable(); }


  getNodeHealthCards(): Promise<Result<NodeHealthCard[]>> { return unavailable(); }
  getProbeSelections(_nodeId: string): Promise<Result<ProbeRecord[]>> { return unavailable(); }
  putProbeSelections(_nodeId: string, _selections: ProbeSelection[]): Promise<Result<ProbeRecord[]>> { return unavailable(); }
  probeNode(_nodeId: string): Promise<Result<TaskRecord>> { return unavailable(); }
  getDashboardSummary(): Promise<Result<DashboardSummary>> {
    return unavailable();
  }

  getClientTrafficHistory(_query: ClientTrafficHistoryQuery): Promise<Result<ClientTrafficHistory>> { return unavailable(); }
  getNodeScopeHistory(_id: string, _query: NodeScopeHistoryQuery): Promise<Result<NodeScopeHistory>> { return unavailable(); }
  getNodeResourceHistory(_id: string, _query: NodeResourceHistoryQuery): Promise<Result<NodeResourceHistory>> { return unavailable(); }
  getNodeTrafficHistory(_id: string, _query: NodeTrafficHistoryQuery): Promise<Result<NodeTrafficHistory>> { return unavailable(); }
  getNodeDetail(_id: string): Promise<Result<SavedNodeDetail>> { return unavailable(); }
  listNodes(): Promise<Result<NodeSummary[]>> {
    return unavailable();
  }

  installKernel(_nodeId: string, _selection: KernelPackage): Promise<Result<TaskRecord>> {
    return unavailable();
  }

  getKernelDefault(_nodeId: string): Promise<Result<KernelDefaultState>> {
    return unavailable();
  }

  getCoreServiceLogs(_nodeId: string, _core: VersionedCore): Promise<Result<CoreServiceLogs>> {
    return unavailable();
  }

  setDefaultKernel(_nodeId: string, _selection: KernelDefaultSelection): Promise<Result<TaskRecord>> {
    return unavailable();
  }

  previewRouteTuning(_input: RouteTuningInput, _signal?: AbortSignal): Promise<Result<RouteTuningPlan>> {
    return unavailable();
  }

  applyRouteTuning(_nodeId: string, _input: RouteTuningInput, _previewId: string): Promise<Result<TaskRecord>> {
    return unavailable();
  }

  previewRouteRestore(_nodeId: string, _taskId: string, _signal?: AbortSignal): Promise<Result<RouteTuningRestorePlan>> {
    return unavailable();
  }

  restoreRouteTuning(_nodeId: string, _taskId: string, _previewId: string): Promise<Result<TaskRecord>> {
    return unavailable();
  }

  applyNetworkTuning(_nodeId: string, _preset: NetworkTuningPreset): Promise<Result<TaskRecord>> {
    return unavailable();
  }

  prepareProviderCleanup(_nodeId: string, _selection: CleanupSelection, _signal?: AbortSignal): Promise<Result<CleanupPlan>> { return unavailable(); }
  removeProviderBloat(_nodeId: string, _request: CleanupRequest): Promise<Result<TaskRecord>> { return unavailable(); }

  listCommandTemplates(): Promise<Result<CommandTemplate[]>> { return unavailable(); }
  previewCommandTemplate(_nodeId: string, _templateId: string, _input: CommandTemplateInput): Promise<Result<CommandTemplatePreview>> { return unavailable(); }
  runCommandTemplate(_nodeId: string, _templateId: string, _input: CommandTemplateInput): Promise<Result<TaskRecord>> { return unavailable(); }

  listCommandPresets(): Promise<Result<CommandPreset[]>> { return unavailable(); }
  createCommandPreset(_input: CommandPresetInput): Promise<Result<CommandPreset>> { return unavailable(); }
  updateCommandPreset(_id: string, _input: CommandPresetInput): Promise<Result<CommandPreset>> { return unavailable(); }
  deleteCommandPreset(_id: string): Promise<Result<CommandPresetDelete>> { return unavailable(); }

  runCustomCommand(_nodeId: string, _command: string): Promise<Result<TaskRecord>> {
    return unavailable();
  }

  runSystemUpgrade(_nodeId: string, _mode: SystemUpgradeMode): Promise<Result<TaskRecord>> {
    return unavailable();
  }

  runAptUpdate(_nodeId: string): Promise<Result<TaskRecord>> {
    return unavailable();
  }

  rebootNode(_nodeId: string): Promise<Result<TaskRecord>> {
    return unavailable();
  }

  listAvailableKernels(_nodeId: string): Promise<Result<KernelPackage[]>> {
    return unavailable();
  }

  listRevisions(_nodeId: string): Promise<Result<RevisionSummary[]>> { return unavailable(); }
  restoreDraft(_nodeId: string, _revisionId: string): Promise<Result<NodeDraft>> { return unavailable(); }

 async createTemplate(_input: TemplateInput): Promise<Result<TemplateView>> { return unavailable(); }
 async updateTemplate(_id: string, _input: TemplateInput): Promise<Result<TemplateView>> { return unavailable(); }
 async deleteTemplate(_id: string): Promise<Result<TemplateDeleteReport>> { return unavailable(); }
 async getTemplate(_id: string): Promise<Result<TemplateView>> { return unavailable(); }
 async listTemplates(): Promise<Result<TemplateView[]>> { return unavailable(); }
 async instantiateTemplate(_id: string, _input: TemplateInstantiateInput): Promise<Result<TemplateInstantiateResult>> { return unavailable(); }
  async copyOutbound(_sourceNodeId: string, _outboundId: string, _input: CopyOutboundInput): Promise<Result<CopyOutboundResult>> { return unavailable(); }
  async copyInbound(_sourceNodeId: string, _inboundId: string, _input: CopyInboundInput): Promise<Result<CopyInboundResult>> { return unavailable(); }
  async importNodeDraft(_nodeId: string, _file: File, _signal?: AbortSignal, _format?: DraftImportFormat): Promise<Result<NodeDraft>> { return unavailable(); }

  async getDraft(_nodeId: string): Promise<Result<DraftView>> {
    return unavailable();
  }

  async patchDraft(_nodeId: string, _patch: DraftPatch): Promise<Result<NodeDraft>> {
    return unavailable();
  }

  async validateDraft(_nodeId: string): Promise<Result<DraftValidation>> {
    return unavailable();
  }

  async compileDraft(_nodeId: string): Promise<Result<DraftCompilation>> {
    return unavailable();
  }

  async diffDraft(_nodeId: string): Promise<Result<DraftDiff>> {
    return unavailable();
  }

  listClients(): Promise<Result<GlobalClient[]>> { return unavailable(); }
  createClient(_input: CreateClientInput): Promise<Result<GlobalClient>> { return unavailable(); }
  getClient(_clientId: string): Promise<Result<GlobalClient>> { return unavailable(); }
  updateClient(_clientId: string, _patch: ClientPatch): Promise<Result<ClientUpdate>> { return unavailable(); }
  deleteClient(_clientId: string): Promise<Result<ClientDeleteReport>> { return unavailable(); }
  unassignClient(_clientId: string, _nodeId: string): Promise<Result<ClientDeleteReport>> { return unavailable(); }
  updateNodeClientBinding(_nodeId: string, _clientId: string, _patch: NodeClientBindingPatch): Promise<Result<NodeClientBinding>> { return unavailable(); }
  assignClient(_clientId: string, _input: AssignClientInput): Promise<Result<NodeClientBinding>> { return unavailable(); }

  getNode(_id: string): Promise<Result<NodeDetail>> {
    return unavailable();
  }

  getXrayConfig(_nodeId: string): Promise<Result<XrayConfigSnapshot>> {
    return unavailable();
  }

  listTaskRecords(): Promise<Result<TaskRecord[]>> {
    return unavailable();
  }

  reviewPush(_nodeId: string): Promise<Result<PushReview>> { return unavailable(); }
  pushNodeConfig(_nodeId: string): Promise<Result<TaskRecord>> {
    return unavailable();
  }

  getTaskRecord(_taskId: string): Promise<Result<TaskRecord>> {
    return unavailable();
  }

  listTasks(): Promise<Result<Task[]>> {
    return unavailable();
  }

  getTask(_id: string): Promise<Result<Task>> {
    return unavailable();
  }

  watchTask(_id: string, _observer: TaskObserver): () => void {
    return () => undefined;
  }
}

export const unavailableApiClient: ApiClient = new UnavailableApiClient();

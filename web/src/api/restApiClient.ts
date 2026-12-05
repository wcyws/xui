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
import { routeTuningKeys } from './types';
import type { NetworkTuningPreset, RouteTuningInput, RouteTuningPlan, RouteTuningRestorePlan, SystemUpgradeMode } from './types';
import type { CleanupSelection, CleanupRequest, CleanupPlan } from './types';
import type { ClientObservation, ClientCycle, ClientSync } from './types';
import type { SavedNodeDetail, SavedObservation } from './types';
import type { TemplateInput, TemplateView, TemplateDeleteReport, TemplateInstantiateInput, TemplateInstantiateResult } from './types';
import type { CloneNodeInput, CloneNodeResult } from './types';
import type { StaticExportRequest, StaticExportResult, AllClientsExportRequest, AllClientsExportResult } from './types';
import type { ControllerBackup, ControllerRestorePreview, ControllerEffectiveConfig } from './types';
import type { NodeBackup, NodeRestorePreview, NodeRestoreReceipt } from './types';
import type { NodeDDInput, NodeDDResumeInput } from './types';
/**
 * Production same-origin REST client.
 *
 * Covers summary, persisted nodes, kernels, ordinary Task records and explicit
 * saved-configuration Push. Other methods retain honest unavailable behavior.
 */

import { parse, stringify, isLosslessNumber } from 'lossless-json';
import type { ApiClient, TaskObserver, TaskRecordObserver } from './ApiClient';
import { watchTaskRecordEvents } from './taskEvents';
import { err, ok, type ApiError, type Result } from './errors';
import { unavailableApiClient } from './unavailableApiClient';
import type {
  RealityKeyPair,
  RealityShortID,
  CredentialView, CredentialDeleteReport, NodeDeleteReport, CredentialUpdatePatch, CreateCredentialInput, CreateNodeInput, NodeUpdatePatch, CreatedNode, EditAuthInput, EditAuthCheck, SSHTestResult, SSHTrust, SSHTrustRequired, ConfirmHostKeyInput, HostKeyConfirmation, BootstrapInput,
  NodeTraffic, NodeResetResult, NodeResetReceipt, ClientResetResult, NodeQuotaPolicy, ClientTraffic, ClientTrafficPolicy, NodeQuotaPatch, ClientTrafficPatch, NodeQuotaSave, ClientTrafficSave,
  CreateClientInput, GlobalClient, ClientPatch, ClientUpdate, ClientDeleteReport, AssignClientInput, NodeClientBinding, NodeClientBindingPatch,
  CopyOutboundInput, CopyOutboundResult, CopyInboundInput, CopyInboundResult, RevisionSummary, DraftView, DraftPatch, NodeDraft, DraftValidation, DraftCompilation, PushReview, DraftDiff, DraftChange, DraftBusinessChange,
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

const DASHBOARD_SUMMARY_PATH = '/api/v1/dashboard/summary';
const NODES_PATH = '/api/v1/nodes';
const COMMAND_PRESETS_PATH = '/api/v1/system/command-presets';
const TASKS_PATH = '/api/v1/tasks?limit=20';
const KERNELS_PATH = (nodeId: string) =>
  `/api/v1/nodes/${encodeURIComponent(nodeId)}/system/kernels`;
const RFC3339 = /^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2}):(\d{2})(?:\.(\d{1,9}))?(Z|[+-]\d{2}:\d{2})$/;

type JsonObject = Record<string, unknown>;

function isObject(value: unknown): value is JsonObject {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function isNonEmptyString(value: unknown): value is string {
  return typeof value === 'string' && value.trim().length > 0;
}

function isNonNegativeInt64String(value: unknown): value is string {
  return typeof value === 'string' && /^(0|[1-9]\d*)$/.test(value) && BigInt(value) <= 9223372036854775807n;
}

function isBareCoreVersion(value: unknown): value is string {
  return typeof value === 'string' && /^[0-9]+\.[0-9]+\.[0-9]+$/.test(value);
}

function isInstalledCoreFiles(value: unknown, nodeId: string, core: VersionedCore): value is InstalledCoreFiles {
  if (!isObject(value) || value.node_id !== nodeId || value.core !== core ||
      (value.architecture !== 'amd64' && value.architecture !== 'arm64') ||
      !isTimestamp(value.read_at) || !value.read_at.endsWith('Z') || !Array.isArray(value.files) || !value.files.length) return false;
  const files = value.files;
  if (!files.every(file => {
    if (!isObject(file) || typeof file.path !== 'string' || !file.path.startsWith('/') || file.path.includes('\0')) return false;
    if (file.source === 'versioned') {
      if (!isBareCoreVersion(file.expected_version) || file.path !== `/opt/xui/cores/${core}/${file.expected_version}/${core}`) return false;
    } else if (file.source !== 'loaded_xray' || core !== 'xray' || file.expected_version !== null) return false;
    if (file.state === 'verified') {
      return isBareCoreVersion(file.actual_version) && typeof file.sha256 === 'string' && /^[0-9a-f]{64}$/.test(file.sha256) &&
        (file.source === 'loaded_xray' || file.actual_version === file.expected_version);
    }
    return (file.state === 'missing' || file.state === 'unconfirmed') && file.actual_version === null && file.sha256 === null;
  })) return false;
  if (new Set(files.map(file => file.path)).size !== files.length || !files.some(file => file.source === 'versioned')) return false;
  const loaded = files.filter(file => file.source === 'loaded_xray');
  const legacy = value.legacy_xray_path;
  if (core === 'sing-box') return legacy === null;
  if (!isObject(legacy)) return false;
  if (legacy.state === 'unconfirmed') return legacy.path === null && loaded.length === 0;
  return legacy.state === 'resolved' && files.some(file => file.path === legacy.path) &&
    (loaded.length === 0 || loaded.length === 1 && loaded[0].path === legacy.path);
}

function isWARPParameters(value: unknown): value is WARPParameters {
  if (!isObject(value) || !isObject(value.account) || !isObject(value.wireguard)) return false;
  const a = value.account, w = value.wireguard;
  return ['device_id', 'access_token', 'private_key', 'license_key', 'client_id'].every((key) => typeof a[key] === 'string') &&
    ['device_id', 'access_token', 'private_key', 'client_id'].every((key) => isNonEmptyString(a[key])) &&
    w.private_key === a.private_key && w.reserved === a.client_id &&
    Array.isArray(w.addresses) && w.addresses.length > 0 && w.addresses.every((v) => typeof v === 'string') &&
    Array.isArray(w.peers) && w.peers.length === 1 && isObject(w.peers[0]) &&
    isNonEmptyString(w.peers[0].endpoint) && isNonEmptyString(w.peers[0].public_key) &&
    w.mtu === 1420 && w.no_kernel_tun === true && w.domain_strategy === 'ForceIPv4v6';
}

function isTimestamp(value: unknown): value is string {
  if (!isNonEmptyString(value)) return false;
  const match = RFC3339.exec(value);
  if (!match) return false;

  const year = Number(match[1]);
  const month = Number(match[2]);
  const day = Number(match[3]);
  const hour = Number(match[4]);
  const minute = Number(match[5]);
  const second = Number(match[6]);
  const offset = match[8];
  const offsetHour = offset === 'Z' ? 0 : Number(offset.slice(1, 3));
  const offsetMinute = offset === 'Z' ? 0 : Number(offset.slice(4, 6));
  const leapYear = year % 4 === 0 && (year % 100 !== 0 || year % 400 === 0);
  const daysInMonth = [31, leapYear ? 29 : 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31];

  return (
    month >= 1 &&
    month <= 12 &&
    day >= 1 &&
    day <= daysInMonth[month - 1] &&
    hour <= 23 &&
    minute <= 59 &&
    second <= 59 &&
    offsetHour <= 23 &&
    offsetMinute <= 59 &&
    Number.isFinite(Date.parse(value))
  );
}

function parseDashboardSummary(body: unknown): DashboardSummary | null {
  if (!isObject(body) || body.ok !== true || !isNonEmptyString(body.request_id)) {
    return null;
  }
  if (!isObject(body.data) || !isTimestamp(body.data.generated_at)) return null;
  if (body.data.state !== 'ready' && body.data.state !== 'not_ready') return null;
  if (!isObject(body.data.source)) return null;
  if (body.data.source.kind !== 'persisted_node_snapshots') return null;
  if (!isTimestamp(body.data.source.observed_at)) return null;

  return {
    state: body.data.state,
    generatedAt: body.data.generated_at,
    source: {
      kind: 'persisted_node_snapshots',
      observedAt: body.data.source.observed_at,
    },
  };
}

function parseUnavailableEnvelope(body: unknown): boolean {
  if (!isObject(body) || body.ok !== false || !isNonEmptyString(body.request_id)) {
    return false;
  }
  if (!isObject(body.error)) return false;
  return body.error.code === 'UNAVAILABLE' && isNonEmptyString(body.error.message);
}

function isCommandPreset(value: unknown): value is CommandPreset {
  return isObject(value) && Object.keys(value).length === 5 && isNonEmptyString(value.id) &&
    typeof value.name === 'string' && typeof value.command === 'string' &&
    isTimestamp(value.created_at) && value.created_at.endsWith('Z') &&
    isTimestamp(value.updated_at) && value.updated_at.endsWith('Z');
}

function isPort(value: unknown): value is number {
  return typeof value === 'number' && Number.isInteger(value) && value >= 1 && value <= 65535;
}

function parseNodeSummary(value: unknown): NodeSummary | null {
  if (!isObject(value)) return null;
  if (
    !isNonEmptyString(value.id) ||
    !isNonEmptyString(value.alias) ||
    !isNonEmptyString(value.host) ||
    !isPort(value.ssh_port) ||
    !isNonEmptyString(value.credential_id) ||
    !isTimestamp(value.created_at) ||
    !isTimestamp(value.updated_at)
  ) {
    return null;
  }

  return {
    id: value.id,
    alias: value.alias,
    host: value.host,
    sshPort: value.ssh_port,
    credentialId: value.credential_id,
    createdAt: value.created_at,
    updatedAt: value.updated_at,
  };
}

const routeTuningNodePath = (nodeId: string) => `${NODES_PATH}/${encodeURIComponent(nodeId)}/system/route-tuning`;
const routeTuningRestorePath = (nodeId: string, taskId: string) => `${routeTuningNodePath(nodeId)}/${encodeURIComponent(taskId)}/restore`;

function isRouteTuningAccepted(v: unknown, nodeId: string, action: 'apply' | 'restore', originalId?: string): boolean {
  const task = parseTaskRecord(v);
  return isObject(v) && Object.keys(v).length === 9 && task !== null && task.node_id === nodeId &&
    task.kind === `node.network.route-tuning.${action}` && task.status === 'queued' && task.phase === '' && task.progress === 0 &&
    isObject(task.payload) && task.payload.node_id === nodeId && task.payload.original_task_id === originalId && isRouteTuningSettings(task.payload.settings);
}

function isRouteTuningSettings(v: unknown): boolean {
  return isObject(v) && Object.keys(v).length === routeTuningKeys.length && routeTuningKeys.every(key => isNonEmptyString(v[key]));
}

function isRouteTuningPlan(v: unknown, input: RouteTuningInput): boolean {
  const directions = input.mode === 'direct' ? ['client_to_server'] :
    input.mode === 'proxy' ? ['client_to_relay', 'relay_to_server'] : ['client_to_relay', 'relay_to_server', 'end_to_end'];
  if (!isObject(v) || !isNonEmptyString(v.preview_id) || v.mode !== input.mode || !isNonEmptyString(v.persistence_path) ||
      !isObject(v.client_window) || v.client_window.kind !== input.client_window.kind ||
      input.client_window.kind === 'exact' && v.client_window.bytes !== input.client_window.bytes ||
      !(v.window_max_mbps === null || typeof v.window_max_mbps === 'number' && Number.isFinite(v.window_max_mbps)) ||
      !Array.isArray(v.links) || v.links.length !== directions.length || !Array.isArray(v.targets)) return false;
  const buffer = (b: unknown) => isObject(b) && directions.includes(String(b.link)) && Number.isSafeInteger(b.bdp_bytes) &&
    Number.isSafeInteger(b.max_bytes) && ['bdp', 'memory', 'maximum', 'minimum'].includes(String(b.limit));
  const ids = input.relay ? [input.relay.node_id, input.server.node_id] : [input.server.node_id];
  return v.links.every((link, index) => isObject(link) && link.direction === directions[index] &&
    [link.mbps, link.rtt_ms, link.loss_percent].every(x => typeof x === 'number' && Number.isFinite(x)) &&
    Number.isSafeInteger(link.bdp_bytes) && Array.isArray(link.bandwidth_limits) && link.bandwidth_limits.length > 0 &&
    link.bandwidth_limits.every(limit => ['client', 'relay', 'server'].includes(limit))) &&
    v.targets.length === ids.length && v.targets.every((target, index) => {
      const relay = index === 0 && ids.length === 2;
      return isObject(target) && target.node_id === ids[index] && target.role === (relay ? 'relay' : 'server') &&
        isNonEmptyString(target.alias) && isNonEmptyString(target.address) && (relay && input.mode === 'dnat'
          ? target.settings === null && target.send === null && target.receive === null
          : isRouteTuningSettings(target.settings) && buffer(target.send) && buffer(target.receive));
    });
}

function isSavedXrayOnlineSection(c: unknown, id: string): boolean {
  if (!isObject(c) || !('value' in c) || typeof c.duration_ns !== 'string' || !/^-?\d+$/.test(c.duration_ns)) return false;
  if (c.error === null) {
    const v = c.value;
    // The API verifies the reported version against the fixed Xray catalogue.
    return isObject(v) && v.node_id === id && v.source === 'xray.stats.GetAllOnlineUsers' && v.core_type === 'xray' &&
      isBareCoreVersion(v.core_version) && isNonEmptyString(v.revision_id) && isTimestamp(v.observed_at) &&
      Array.isArray(v.client_ids) && v.client_ids.every(isNonEmptyString) && new Set(v.client_ids).size === v.client_ids.length;
  }
  return ['source_unavailable','not_enabled','unsupported','generation_changed','read_failed','identity_unknown','invalid'].some(reason => c.error === `xray_online.${reason}`) && c.value === null;
}

function isSavedSingBoxInstanceTrafficSection(section: unknown, id: string): boolean {
  if (!isObject(section) || !isNonNegativeInt64String(section.duration_ns)) return false;
  const value = section.value;
  if (section.error !== null) return section.error === 'section_failed' && value === null;
  return isObject(value) && value.node_id === id && value.source === 'sing-box.clash.connections' &&
    isBareCoreVersion(value.core_version) && isTimestamp(value.observed_at) && value.observed_at.endsWith('Z') &&
    isNonNegativeInt64String(value.upload_bytes) && isNonNegativeInt64String(value.download_bytes);
}

function isSavedSingBoxRuntimeSection(section: unknown, id: string): boolean {
  if (!isObject(section) || Object.keys(section).length !== 3 || !isNonNegativeInt64String(section.duration_ns)) return false;
  const value = section.value;
  if (section.error !== null) return ['section_failed', 'identity_unavailable', 'generation_mismatch'].some(reason => section.error === reason) && value === null;
  return isObject(value) && Object.keys(value).length === 3 && value.node_id === id && value.source === 'sing_box' && isBareCoreVersion(value.core_version);
}

// The Go response is an explicit allowlist. Require the observation envelope,
// section availability and exact strings without converting counters to Number.
function isSavedObservation(value: unknown, id: string): value is SavedObservation {
  if (!isObject(value) || value.node_id !== id || value.schema_version !== 'snapshot.xui/v1' || !isNonEmptyString(value.request_id) || !isTimestamp(value.received_at)) return false;
  const section = (v: unknown) => isObject(v) && 'value' in v && typeof v.duration_ns === 'string' && /^-?\d+$/.test(v.duration_ns) && (v.error === null || typeof v.error === 'string');
  if (!['system', 'xray', 'running_config', 'traffic', 'certificates'].every(k => section(value[k]))) return false;
  if (!(value.runtime_confirmation === null || section(value.runtime_confirmation))) return false;
  if (value.node_a_cycle !== undefined && value.node_a_cycle !== null) {
   if (!section(value.node_a_cycle)) return false;
   const c = value.node_a_cycle as JsonObject;
   if (c.error === null) {
    const v = c.value;
    if (!isObject(v) || v.node_id !== id || !isTimestamp(v.observed_at) || !(v.reset_policy === null || isFixedReset(v.reset_policy))) return false;
    if (!['next_reset_at','last_reset_at','last_committed_at'].every(k => v[k] === null || isTimestamp(v[k])) || !(v.plan_id === null || typeof v.plan_id === 'string') || !(v.execution === null || ['pending','complete','partial','unavailable'].includes(String(v.execution))) || !(v.failure_phase === null || typeof v.failure_phase === 'string')) return false;
   }
  }
  if (value.xray_online !== undefined && value.xray_online !== null && !isSavedXrayOnlineSection(value.xray_online, id)) return false;
  if (value.sing_box_instance_traffic !== undefined && value.sing_box_instance_traffic !== null && !isSavedSingBoxInstanceTrafficSection(value.sing_box_instance_traffic, id)) return false;
  if (value.sing_box_runtime !== undefined && !isSavedSingBoxRuntimeSection(value.sing_box_runtime, id)) return false;
  const traffic = (value.traffic as JsonObject).value;
  if (!isObject(traffic)) return false;
  const exact = (v: unknown) => typeof v === 'string' && /^-?\d+$/.test(v);
  if (traffic.node !== null && (!isObject(traffic.node) || !['inbound_total', 'outbound_total', 'cycle_usage'].every(k => exact((traffic.node as JsonObject)[k])))) return false;
  return ['clients', 'inbounds', 'outbounds'].every(k => traffic[k] === null || Array.isArray(traffic[k]) && (traffic[k] as unknown[]).every(r => isObject(r) && typeof r.scope_id === 'string' && ['uplink_total', 'downlink_total', 'cycle_usage'].every(field => exact(r[field]))));
}

function parseNodeList(body: unknown): NodeSummary[] | null {
  if (!isObject(body) || body.ok !== true || !isNonEmptyString(body.request_id)) {
    return null;
  }
  if (!Array.isArray(body.data)) return null;

  const nodes: NodeSummary[] = [];
  for (const row of body.data) {
    const node = parseNodeSummary(row);
    if (!node) return null;
    nodes.push(node);
  }
  return nodes;
}

function parseKernelPackage(value: unknown): KernelPackage | null {
  if (!isObject(value)) return null;
  if (
    !isNonEmptyString(value.name) ||
    !isNonEmptyString(value.version) ||
    !isNonEmptyString(value.architecture)
  ) {
    return null;
  }

  return {
    name: value.name,
    version: value.version,
    architecture: value.architecture,
  };
}

function parseKernelList(body: unknown): KernelPackage[] | null {
  if (!isObject(body) || body.ok !== true || !isNonEmptyString(body.request_id)) {
    return null;
  }
  if (!Array.isArray(body.data)) return null;

  const kernels: KernelPackage[] = [];
  for (const row of body.data) {
    const kernel = parseKernelPackage(row);
    if (!kernel) return null;
    kernels.push(kernel);
  }
  return kernels;
}

function isKernelDefaultState(value: unknown): value is KernelDefaultState {
  if (!isObject(value) || !isNonEmptyString(value.node_id) || !['ready', 'unsupported'].includes(String(value.status)) ||
      !isTimestamp(value.observed_at) || typeof value.save_default !== 'boolean' ||
      !Array.isArray(value.installed) || !Array.isArray(value.entries) ||
      !(value.prev_saved_entry === null || typeof value.prev_saved_entry === 'string')) return false;
  const observation = (v: unknown) => v === null || isObject(v) &&
    ['selector', 'entry_id', 'title', 'release'].every(k => typeof v[k] === 'string') && ['fixed', 'saved', 'once'].includes(String(v.mode));
  if (!observation(value.default) || !observation(value.next_entry)) return false;
  if (!value.installed.every(v => parseKernelPackage(v) !== null && isObject(v) && v.status === 'installed' && typeof v.release === 'string')) return false;
  if (!value.entries.every(v => isObject(v) && ['entry_id', 'title', 'release'].every(k => isNonEmptyString(v[k])) && parseKernelPackage(v.package) !== null)) return false;
  return value.status === 'ready'
    ? typeof value.snapshot === 'string' && /^[a-f0-9]{64}$/.test(value.snapshot) && value.default !== null
    : value.snapshot === null && isNonEmptyString(value.reason);
}

function isCleanupPlan(value: unknown): value is CleanupPlan {
  const strings = (v: unknown): v is string[] => Array.isArray(v) && v.every(x => typeof x === 'string');
  const pkg = (v: unknown) => isObject(v) && ['name', 'architecture', 'version', 'status'].every(k => typeof v[k] === 'string');
  if (!isObject(value) || typeof value.node_id !== 'string' || !isObject(value.selection) || !strings(value.selection.services) ||
      !Array.isArray(value.selection.packages) || !value.selection.packages.every(p => isObject(p) && typeof p.name === 'string' && typeof p.architecture === 'string') ||
      !['ready', 'blocked', 'unsupported'].includes(String(value.status)) || !strings(value.reasons) ||
      !Array.isArray(value.apt_actions) || !value.apt_actions.every(a => isObject(a) && ['remove', 'install', 'configure'].includes(String(a.action)) && ['name', 'architecture', 'version'].every(k => typeof a[k] === 'string'))) return false;
  const before = value.before;
  if (before !== null && (!isObject(before) || !isTimestamp(before.observed_at) || before.source !== 'systemctl/dpkg-query' || typeof before.complete !== 'boolean' ||
      !Array.isArray(before.packages) || !before.packages.every(pkg) || !Array.isArray(before.services) || !before.services.every(s =>
        isObject(s) && typeof s.id === 'string' && strings(s.stop_targets) && (s.provided_by === null || pkg(s.provided_by)) &&
        (s.unit_file_exists === null || typeof s.unit_file_exists === 'boolean') &&
        (s.main_pid === null || typeof s.main_pid === 'number' && Number.isInteger(s.main_pid) && s.main_pid >= 0) &&
        ['load_state', 'active_state', 'sub_state', 'result', 'unit_file_state', 'fragment_path'].every(k => s[k] === null || typeof s[k] === 'string')))) return false;
  return value.status === 'ready'
    ? typeof value.snapshot === 'string' && /^[a-f0-9]{64}$/.test(value.snapshot) && isObject(before) && before.complete === true
    : value.snapshot === null;
}

function parseBackendError(body: unknown): ApiError | null {
  if (!isObject(body) || body.ok !== false || !isNonEmptyString(body.request_id)) {
    return null;
  }
  if (!isObject(body.error)) return null;
  if (!isNonEmptyString(body.error.code) || !isNonEmptyString(body.error.message)) {
    return null;
  }

  const error: ApiError = {
    phase: 'fetch',
    cause: 'backend_error',
    message: body.error.message,
    code: body.error.code,
    requestId: body.request_id,
  };
  if (Object.prototype.hasOwnProperty.call(body.error, 'details')) {
    error.details = body.error.details;
  }
  return error;
}

function nodeListInvalidResponse(): Result<never> {
  return err('fetch', 'invalid_response', 'Node list response is invalid');
}

function kernelListInvalidResponse(): Result<never> {
  return err('fetch', 'invalid_response', 'Kernel list response is invalid');
}

function taskListInvalidResponse(): Result<never> {
  return err('fetch', 'invalid_response', 'Task list response is invalid');
}

function parseTaskRecord(value: unknown): TaskRecord | null {
  if (!isObject(value)) return null;
  if (
    !isNonEmptyString(value.id) ||
    !isNonEmptyString(value.kind) ||
    (value.node_id !== null && !isNonEmptyString(value.node_id)) ||
    !isNonEmptyString(value.status) ||
    typeof value.phase !== 'string' ||
    typeof value.progress !== 'number' ||
    !Number.isInteger(value.progress) ||
    !Object.prototype.hasOwnProperty.call(value, 'payload') ||
    !isTimestamp(value.created_at) ||
    !isTimestamp(value.updated_at)
  ) {
    return null;
  }

  return {
    id: value.id,
    kind: value.kind,
    node_id: value.node_id,
    status: value.status,
    phase: value.phase,
    progress: value.progress,
    payload: value.payload,
    created_at: value.created_at,
    updated_at: value.updated_at,
  };
}

function parseTaskList(body: unknown): TaskRecord[] | null {
  if (!isObject(body) || body.ok !== true || !isNonEmptyString(body.request_id)) {
    return null;
  }
  if (!Array.isArray(body.data)) return null;

  const tasks: TaskRecord[] = [];
  for (const row of body.data) {
    const task = parseTaskRecord(row);
    if (!task) return null;
    tasks.push(task);
  }
  return tasks;
}

function dashboardUnavailable(
  cause: 'unreachable' | 'invalid_response',
): Result<never> {
  return err(
    cause === 'unreachable' ? 'network' : 'fetch',
    cause,
    'Dashboard unavailable',
  );
}

// Nested carriers are transported intact, never normalized or reconstructed here.
function isNodeDraft(value: unknown): value is NodeDraft {
  if (!isObject(value) || !isNonEmptyString(value.node_id) ||
      !(typeof value.draft_version === 'number' || isLosslessNumber(value.draft_version)) ||
      !isTimestamp(value.created_at) || !isTimestamp(value.updated_at) ||
      typeof value.last_applied_revision !== 'string' || !isObject(value.document)) return false;
  const document = value.document;
  return document.schema_version === 'xui-draft/v1' && (document.inbounds === null || Array.isArray(document.inbounds)) &&
    (document.outbounds === null || Array.isArray(document.outbounds)) && isObject(document.core) &&
    typeof document.core.core_type === 'string' && typeof document.core.target_version === 'string' &&
    typeof document.core.api_address === 'string' && isObject(document.raw_patch) &&
    typeof document.raw_patch.present === 'boolean' && Object.hasOwn(document.raw_patch, 'value');
}

function isDraftView(value: unknown): value is DraftView {
  return isObject(value) && isNodeDraft(value.draft) && Array.isArray(value.node_clients) &&
    value.node_clients.every((client) => isObject(client) && typeof client.ClientID === 'string' &&
      typeof client.XrayUserStatIdentity === 'string' && isObject(client.Binding) &&
      typeof client.Binding.NodeID === 'string' && typeof client.Binding.ClientID === 'string' &&
      (client.Binding.InboundIDs === null || Array.isArray(client.Binding.InboundIDs)) &&
      typeof client.Binding.Enabled === 'boolean' && isTimestamp(client.Binding.CreatedAt) &&
      isTimestamp(client.Binding.UpdatedAt));
}

function isDraftValidation(value: unknown): value is DraftValidation {
  return isObject(value) && typeof value.valid === 'boolean' &&
    (value.findings === null || (Array.isArray(value.findings) && value.findings.every((finding) =>
      isObject(finding) && typeof finding.severity === 'string' && typeof finding.code === 'string' &&
      typeof finding.message === 'string')));
}

function isDraftCompilation(value: unknown): value is DraftCompilation {
  return isObject(value) && ['node_id', 'core_type', 'target_version', 'api_address'].every((key) =>
    typeof value[key] === 'string') && isObject(value.config) && isObject(value.json) &&
    ['client_identities', 'inbound_bindings', 'outbound_identities', 'service_identities', 'relay_outbounds', 'warnings'].every((key) =>
      value[key] === null || Array.isArray(value[key])) && isDraftValidation(value.validation) &&
    isObject(value.trace);
}

function isDraftChange(value: unknown): value is DraftChange {
  if (!isObject(value) || typeof value.path !== 'string') return false;
  const before = Object.hasOwn(value, 'before');
  const after = Object.hasOwn(value, 'after');
  return value.operation === 'add' ? !before && after
    : value.operation === 'remove' ? before && !after
    : value.operation === 'replace' && before && after;
}

function isDraftBusinessChange(value: unknown): value is DraftBusinessChange {
  if (!isObject(value) || typeof value.section !== 'string' ||
      !['core', 'raw_patch', 'inbounds', 'outbounds', 'bindings', 'clients'].includes(value.section)) return false;
  const hasID = Object.hasOwn(value, 'object_id');
  const objectFields = value.section === 'bindings' || value.section === 'clients' ||
    ((value.section === 'inbounds' || value.section === 'outbounds') && value.path !== '/order');
  return (objectFields ? hasID && isNonEmptyString(value.object_id) : !hasID) && isDraftChange(value);
}

function isDiffVersion(value: unknown): boolean {
  return (typeof value === 'number' || isLosslessNumber(value)) && /^[1-9]\d*$/.test(String(value));
}

function isDraftDiff(value: unknown, nodeId: string): value is DraftDiff {
  if (!isObject(value) || value.node_id !== nodeId || !isObject(value.current) ||
      value.current.node_id !== nodeId || !isDiffVersion(value.current.draft_version) ||
      !isTimestamp(value.current.updated_at) || !Array.isArray(value.business_changes) ||
      !value.business_changes.every(isDraftBusinessChange) || !Array.isArray(value.json_changes) ||
      !value.json_changes.every(isDraftChange)) return false;
  if (value.status === 'no_applied_revision') {
    return value.applied === null && value.changed === null &&
      value.business_changes.length === 0 && value.json_changes.length === 0;
  }
  return value.status === 'compared' && isObject(value.applied) && value.applied.node_id === nodeId &&
    isNonEmptyString(value.applied.revision_id) && isDiffVersion(value.applied.draft_version) &&
    isTimestamp(value.applied.created_at) && typeof value.changed === 'boolean' &&
    value.changed === (value.business_changes.length > 0 || value.json_changes.length > 0);
}

async function draftRequest<T>(
  nodeId: string, suffix: string, method: 'GET' | 'PATCH' | 'POST',
  accepts: (value: unknown) => value is T, patch?: DraftPatch | CopyOutboundInput | CopyInboundInput | { revision_id: string } | File, signal?: AbortSignal,
  format: DraftImportFormat = 'json',
): Promise<Result<T>> {
  let response: Response;
  try {
    response = await fetch(`/api/v1/nodes/${encodeURIComponent(nodeId)}${suffix}`, {
      method, ...(signal ? { signal } : {}),
      ...(method === 'GET' ? {} : {
        headers: { 'Content-Type': format === 'yaml' ? 'application/yaml' : 'application/json' },
        body: patch instanceof Blob ? patch : patch === undefined ? '{}' : stringify(patch),
      }),
    });
  } catch {
    return err('network', 'unreachable', 'Draft request is unreachable');
  }
  let body: unknown;
  try {
    body = parse(await response.text());
  } catch {
    return err('fetch', 'invalid_response', 'Draft response is invalid');
  }
  const backendError = parseBackendError(body);
  if (backendError) return { ok: false, error: backendError };
  if (response.status !== 200 || !isObject(body) || body.ok !== true ||
      !isNonEmptyString(body.request_id) || !accepts(body.data)) {
    return err('fetch', 'invalid_response', 'Draft response is invalid');
  }
  return ok(body.data);
}

function isGlobalClient(value: unknown): value is GlobalClient {
  return isObject(value) && ['id', 'name', 'email', 'vless_uuid', 'hy2_auth', 'xray_user_stat_identity'].every((key) => typeof value[key] === 'string') &&
    isTimestamp(value.created_at) && isTimestamp(value.updated_at);
}
function isNodeClientBinding(value: unknown): value is NodeClientBinding {
  return isObject(value) && typeof value.node_id === 'string' && typeof value.client_id === 'string' &&
    Array.isArray(value.inbound_ids) && value.inbound_ids.every((id) => typeof id === 'string') &&
    typeof value.enabled === 'boolean' && isTimestamp(value.created_at) && isTimestamp(value.updated_at);
}
async function clientRequest<T>(path: string, accepts: (value: unknown) => value is T, input?: CreateClientInput | AssignClientInput | ClientPatch | NodeClientBindingPatch, method = input === undefined ? 'GET' : 'POST'): Promise<Result<T>> {
  let response: Response;
  try {
    response = await fetch(path, input === undefined ? { method } : {
      method, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(input),
    });
  } catch { return err('network', 'unreachable', 'Client request is unreachable'); }
  let body: unknown;
  try { body = await response.json(); }
  catch { return err('fetch', 'invalid_response', 'Client response is invalid'); }
  const backendError = parseBackendError(body);
  if (backendError) return { ok: false, error: backendError };
  if (response.status !== 200 || !isObject(body) || body.ok !== true || !isNonEmptyString(body.request_id) || !accepts(body.data)) {
    return err('fetch', 'invalid_response', 'Client response is invalid');
  }
  return ok(body.data);
}

function isControllerRestorePreview(value: unknown): value is ControllerRestorePreview {
  const config = (v: unknown): v is ControllerEffectiveConfig => isObject(v) &&
    ['database_path', 'database_busy_timeout', 'http_bind_address', 'https_bind_address', 'https_certificate_file', 'https_private_key_file'].every(k => typeof v[k] === 'string') &&
    typeof v.http_enabled === 'boolean' && typeof v.https_enabled === 'boolean' && isPort(v.http_port) && isPort(v.https_port);
  if (!isObject(value) || !isObject(value.manifest)) return false;
  const manifest = value.manifest;
  return manifest.format === 'xui-controller-v1' && isTimestamp(manifest.created_at) && isNonEmptyString(manifest.source_version) &&
    typeof manifest.database_sha256 === 'string' && /^[a-f0-9]{64}$/.test(manifest.database_sha256) && manifest.contains_sensitive_data === true &&
    Array.isArray(manifest.external_dependencies) && manifest.external_dependencies.every(v => typeof v === 'string') &&
    config(value.source_config) && config(value.target_config) && value.compatible === true && isNonEmptyString(value.key_check) &&
    typeof value.verified_encrypted_rows === 'number' && Number.isSafeInteger(value.verified_encrypted_rows) && value.verified_encrypted_rows >= 0;
}

function isNodeRestorePreview(value: unknown): value is NodeRestorePreview {
  if (!isObject(value) || !isObject(value.manifest)) return false;
  const m = value.manifest;
  const hash = (v: unknown) => typeof v === 'string' && /^[a-f0-9]{64}$/.test(v);
  return value.compatible === true && isNonEmptyString(value.target_node_id) && hash(value.package_sha256) &&
    Number.isSafeInteger(value.members_verified) && Number(value.members_verified) >= 0 && isNonEmptyString(value.missing_interval_disclosure) &&
    m.format === 'xui-node-v1' && m.node_id === value.target_node_id && m.contains_sensitive_data === true &&
    isTimestamp(m.created_at) && isTimestamp(m.cut_at) && isTimestamp(m.core_stopped_at) &&
    ['architecture', 'core_version', 'agent_version', 'cli_version', 'revision_id'].every(k => isNonEmptyString(m[k])) &&
    isObject(m.layout) && Array.isArray(m.entries) && m.entries.every(e => isObject(e) &&
      ['name', 'path', 'purpose'].every(k => isNonEmptyString(e[k])) && Number.isSafeInteger(e.mode) && Number.isSafeInteger(e.size) && Number(e.size) >= 0 && hash(e.sha256)) &&
    Array.isArray(m.members) && m.members.every(c => isObject(c) &&
      ['client_id', 'inbound_id', 'protocol', 'stat_identity'].every(k => isNonEmptyString(c[k])) && hash(c.authentication_sha256));
}
function isNodeRestoreReceipt(value: unknown): value is NodeRestoreReceipt {
  return isObject(value) && ['restore_id', 'node_id', 'package_sha256', 'outcome', 'phase', 'original_directory'].every(k => isNonEmptyString(value[k])) &&
    ['revision_id', 'core_boot_id'].every(k => typeof value[k] === 'string') && isTimestamp(value.gap_after) &&
    ['database_installed', 'alignment_installed', 'agent_stopped', 'handlers_drained', 'owner_drained', 'database_closed', 'enforcement_complete', 'current_preserved'].every(k => typeof value[k] === 'boolean') &&
    Number.isSafeInteger(value.agent_pid_before) && Number.isSafeInteger(value.agent_pid_after) &&
    (value.error_code === undefined || typeof value.error_code === 'string');
}

async function controllerUpload<T>(path: string, file: File, accepts: (v: unknown) => v is T, status: number, signal?: AbortSignal, previousInstanceStopped = false): Promise<Result<T>> {
  // Adapted from MHSanaei/3x-ui, GPL-3.0, commit
  // 2730e4d071ae7d05225d44930463fccfa89b630e,
  // frontend/src/pages/index/BackupModal.tsx importDb: original File -> FormData.
  // XUI has one exact file field and explicit preview/confirmation/Task, so
  // it does not import 3x-ui's keepHostSettings or restartPanel operations.
  const formData = new FormData();
  formData.append('file', file);
  if (previousInstanceStopped) formData.append('previous_instance_stopped', 'true');
  let response: Response;
  try { response = await fetch(path, { method: 'POST', cache: 'no-store', body: formData, signal }); }
  catch { return err('network', signal?.aborted ? 'aborted' : 'unreachable', 'Recovery response unavailable; an import may have an unknown result.'); }
  let body: unknown;
  try { body = await response.json(); }
  catch { return err('fetch', 'invalid_response', 'Recovery response is invalid; check original Tasks before another import.'); }
  const backendError = parseBackendError(body);
  if (backendError) return { ok: false, error: backendError };
  return response.status === status && isObject(body) && body.ok === true && isNonEmptyString(body.request_id) && accepts(body.data)
    ? ok(body.data) : err('fetch', 'invalid_response', 'Recovery response is invalid; check original Tasks before another import.');
}

class RestApiClient implements ApiClient {
  listRelays(): Promise<Result<RelayView[]>> { return onboardingRequest('/api/v1/relays','GET',(v): v is RelayView[] => Array.isArray(v) && v.every(isRelayView)); }
  createRelay(input: RelayCreate): Promise<Result<RelayMutation>> { return onboardingRequest('/api/v1/relays','POST',isRelayMutation,input); }
  updateRelay(id: string, patch: Partial<RelayConnection>): Promise<Result<RelayMutation>> { return onboardingRequest('/api/v1/relays/'+encodeURIComponent(id),'PATCH',isRelayMutation,patch); }
  deleteRelay(id: string): Promise<Result<RelayMutation>> { return onboardingRequest('/api/v1/relays/'+encodeURIComponent(id),'DELETE',isRelayMutation); }
  deployRelay(id: string): Promise<Result<TaskRecord[]>> { return onboardingRequest('/api/v1/relays/'+encodeURIComponent(id)+'/deploy','POST',(v): v is TaskRecord[] => Array.isArray(v) && v.length===2 && v.every(t=>parseTaskRecord(t)!==null),{}); }

  // Reuses backupNode's same-origin fetch/error/raw Blob attachment flow.
  async exportNodeDraft(nodeId: string, signal?: AbortSignal, format: DraftExportFormat = 'json'): Promise<Result<DraftExportAttachment>> {
    const filename = format === 'yaml' ? 'xui-node-draft.yaml' : 'xui-node-draft.json';
    const mime = format === 'yaml' ? 'application/yaml' : 'application/json';
    const query = format === 'yaml' ? '?format=yaml' : '';
    let response: Response;
    try { response = await fetch(`/api/v1/nodes/${encodeURIComponent(nodeId)}/draft/export${query}`, { method: 'GET', cache: 'no-store', signal }); }
    catch { return err('network', signal?.aborted ? 'aborted' : 'unreachable', 'Saved Draft download unavailable.'); }
    if (response.status !== 200) {
      try { const error = parseBackendError(await response.json()); if (error) return { ok: false, error }; } catch { /* invalid response below */ }
      return err('fetch', 'invalid_response', 'Saved Draft export response is invalid.');
    }
    if (response.headers.get('Content-Type')?.split(';')[0] !== mime ||
        response.headers.get('Content-Disposition') !== `attachment; filename=${filename}`) {
      return err('fetch', 'invalid_response', 'Saved Draft export attachment format is invalid.');
    }
    try {
      const blob = await response.blob();
      return blob.size > 0 ? ok({ blob, filename }) : err('fetch', 'invalid_response', 'Saved Draft download is incomplete.');
    } catch { return err('network', signal?.aborted ? 'aborted' : 'unreachable', 'Saved Draft download interrupted.'); }
  }
  async backupNode(nodeId: string, signal?: AbortSignal): Promise<Result<NodeBackup>> {
    let response: Response;
    try { response = await fetch(`/api/v1/nodes/${encodeURIComponent(nodeId)}/backup`, { method: 'POST', cache: 'no-store', signal }); }
    catch { return err('network', signal?.aborted ? 'aborted' : 'unreachable', 'Node backup download unavailable.'); }
    if (response.status !== 200) {
      try { const error = parseBackendError(await response.json()); if (error) return { ok: false, error }; } catch { /* invalid response below */ }
      return err('fetch', 'invalid_response', 'Node backup response is invalid.');
    }
    if (response.headers.get('Content-Type')?.split(';')[0] !== 'application/gzip') return err('fetch', 'invalid_response', 'Node backup is not a package.');
    try {
      const blob = await response.blob();
      const filename = /filename=([A-Za-z0-9._-]+)(?:;|$)/.exec(response.headers.get('Content-Disposition') ?? '')?.[1];
      return filename && blob.size > 0 ? ok({ blob, filename }) : err('fetch', 'invalid_response', 'Node backup download is incomplete.');
    } catch { return err('network', signal?.aborted ? 'aborted' : 'unreachable', 'Node backup download interrupted.'); }
  }
  previewNodeRestore(nodeId: string, file: File, signal?: AbortSignal): Promise<Result<NodeRestorePreview>> {
    return controllerUpload(`/api/v1/nodes/${encodeURIComponent(nodeId)}/restore/preview`, file, (v): v is NodeRestorePreview => isNodeRestorePreview(v) && v.target_node_id === nodeId, 200, signal);
  }
  restoreNode(nodeId: string, file: File): Promise<Result<TaskRecord>> {
    return controllerUpload(`/api/v1/nodes/${encodeURIComponent(nodeId)}/restore`, file, (v): v is TaskRecord => {
      const task = parseTaskRecord(v);
      return task !== null && task.kind === 'node.restore' && task.node_id === nodeId && task.status === 'queued';
    }, 202, undefined, true);
  }
  readNodeRestoreState(nodeId: string, taskId: string): Promise<Result<NodeRestoreReceipt>> {
    return onboardingRequest(`/api/v1/nodes/${encodeURIComponent(nodeId)}/restore/${encodeURIComponent(taskId)}/state`, 'GET', (v): v is NodeRestoreReceipt => isNodeRestoreReceipt(v) && v.node_id === nodeId && v.restore_id === taskId);
  }
  async backupController(signal?: AbortSignal): Promise<Result<ControllerBackup>> {
    let response: Response;
    try { response = await fetch('/api/v1/backup/controller', { method: 'POST', cache: 'no-store', signal }); }
    catch { return err('network', signal?.aborted ? 'aborted' : 'unreachable', 'Controller backup download unavailable.'); }
    if (response.status !== 200) {
      try { const error = parseBackendError(await response.json()); if (error) return { ok: false, error }; } catch { /* report the actual invalid response below */ }
      return err('fetch', 'invalid_response', 'Controller backup response is invalid.');
    }
    if (response.headers.get('Content-Type')?.split(';')[0] !== 'application/gzip') return err('fetch', 'invalid_response', 'Controller backup is not a package.');
    try {
      const blob = await response.blob();
      const filename = /filename=([A-Za-z0-9._-]+)(?:;|$)/.exec(response.headers.get('Content-Disposition') ?? '')?.[1];
      return filename && blob.size > 0 ? ok({ blob, filename }) : err('fetch', 'invalid_response', 'Controller backup download is incomplete.');
    } catch { return err('network', signal?.aborted ? 'aborted' : 'unreachable', 'Controller backup download interrupted.'); }
  }
  previewControllerRestore(file: File, signal?: AbortSignal): Promise<Result<ControllerRestorePreview>> {
    return controllerUpload('/api/v1/restore/controller/preview', file, isControllerRestorePreview, 200, signal);
  }
  restoreController(file: File): Promise<Result<TaskRecord>> {
    return controllerUpload('/api/v1/restore/controller', file, (value): value is TaskRecord => {
      const task = parseTaskRecord(value);
      return task !== null && task.kind === 'controller.restore' && task.node_id === null && task.status === 'queued';
    }, 202);
  }
  listCloudflareProviders() { return certificateRequest('/api/v1/cloudflare/providers', 'GET', (v): v is CloudflareProvider[] => Array.isArray(v) && v.every(isCertificateProvider)); }
  getDNSRecords(hostnameId: string) {
    return certificateRequest(`/api/v1/hostnames/${encodeURIComponent(hostnameId)}/dns-records`, 'GET', (v): v is DNSRecords => {
      if (!isObject(v) || v.hostname_id !== hostnameId || !['node_id','provider_id','fqdn','zone_id','zone_name'].every(k => isNonEmptyString(v[k])) || !isTimestamp(v.read_at) || !Array.isArray(v.records)) return false;
      return v.records.every(r => {
        if (!isObject(r) || !['id','name','type'].every(k => isNonEmptyString(r[k])) || typeof r.content !== 'string' || typeof r.proxied !== 'boolean' || typeof r.proxiable !== 'boolean') return false;
        if (isLosslessNumber(r.ttl)) r.ttl = Number(String(r.ttl));
        return typeof r.ttl === 'number' && Number.isSafeInteger(r.ttl) && r.ttl >= 1;
      });
    });
  }
  upsertDNSRecord(hostnameId: string, input: DNSUpsertInput) { return dnsTask(hostnameId, 'upsert', input); }
  setDNSProxy(hostnameId: string, recordId: string, proxied: boolean) { return dnsTask(hostnameId, 'proxy', {proxied}, recordId); }
  createCloudflareProvider(input: CreateCloudflareProvider) { return certificateRequest('/api/v1/cloudflare/providers', 'POST', isCertificateProvider, input); }
  listCertificateHostnames(nodeId = '', providerId = '') {
    return certificateRequest(`/api/v1/hostnames?${new URLSearchParams({node_id: nodeId, provider_id: providerId})}`, 'GET', (v): v is CertificateHostname[] => Array.isArray(v) && v.every(isCertificateHostname));
  }
  createCertificateHostname(input: CreateCertificateHostname) { return certificateRequest('/api/v1/hostnames', 'POST', isCertificateHostname, input); }
  listCertificateProfiles(nodeId = '') {
    return certificateRequest(`/api/v1/certificate-profiles?${new URLSearchParams({node_id: nodeId})}`, 'GET', (v): v is CertificateProfile[] => Array.isArray(v) && v.every(isCertificateProfile));
  }
  createCertificateProfile(input: CreateCertificateProfile) { return certificateRequest('/api/v1/certificate-profiles', 'POST', isCertificateProfile, input); }
  getCertificateStatus(nodeId: string) {
    return certificateRequest(`/api/v1/nodes/${encodeURIComponent(nodeId)}/certificates`, 'GET', (v): v is CertificateStatus =>
      isObject(v) && v.node_id === nodeId && Array.isArray(v.saved_profiles) && v.saved_profiles.every(isCertificateProfile) &&
      (v.installations === null || Array.isArray(v.installations)) &&
      (v.autonomy === null || isObject(v.autonomy) && v.autonomy.node_id === nodeId && Array.isArray(v.autonomy.profiles)) && isTimestamp(v.read_at));
  }
  issueCertificate(nodeId: string, profileId: string) { return certificateTask(nodeId, profileId, 'issue'); }
  renewCertificate(nodeId: string, profileId: string) { return certificateTask(nodeId, profileId, 'renew'); }

  watchTaskRecordEvents(taskId: string, after: string, observer: TaskRecordObserver): () => void {
    return watchTaskRecordEvents(taskId, after, observer, parseTaskRecord);
  }
  async cloneNode(sourceId: string, input: CloneNodeInput): Promise<Result<CloneNodeResult>> {
    const result = await templateRequest(`/api/v1/nodes/${encodeURIComponent(sourceId)}/clone`, 'POST',
      (v): v is CloneNodeResult => isObject(v) && Object.keys(v).length === 4 && isObject(v.node) &&
        isCreatedNode({ ...v.node, SSHPort: Number(String(v.node.SSHPort)) }) &&
        v.node.ID !== sourceId && v.node.Alias === input.alias && v.node.Host === input.host &&
        String(v.node.SSHPort) === String(input.port) && v.node.CredentialID === input.credential &&
        isNodeDraft(v.draft) && v.draft.node_id === v.node.ID && String(v.draft.draft_version) === '2' &&
        v.draft.last_applied_revision === '' && v.draft.document.core.api_address === input.api_address &&
        isObject(v.source) && Object.keys(v.source).length === 3 && v.source.node_id === sourceId &&
        isDiffVersion(v.source.draft_version) && isTimestamp(v.source.saved_at) &&
        (v.node_policy === null || isNodeQuota(v.node_policy) && Object.keys(v.node_policy).length === 4 && v.node_policy.reset_policy === null && v.node_policy.node_id === v.node.ID), input);
    return result.ok ? ok({ ...result.value, node: { ...result.value.node, SSHPort: Number(String(result.value.node.SSHPort)) } }) : result;
  }
 createTemplate(input: TemplateInput) { return templateRequest('/api/v1/templates', 'POST', isTemplateView, input); }
 updateTemplate(id: string, input: TemplateInput) { return templateRequest(`/api/v1/templates/${encodeURIComponent(id)}`, 'PATCH', isTemplateView, input); }
 deleteTemplate(id: string) { return templateRequest(`/api/v1/templates/${encodeURIComponent(id)}`, 'DELETE', (v): v is TemplateDeleteReport => isObject(v) && v.template_id === id); }
 getTemplate(id: string) { return templateRequest(`/api/v1/templates/${encodeURIComponent(id)}`, 'GET', isTemplateView); }
 listTemplates() { return templateRequest('/api/v1/templates', 'GET', (v): v is TemplateView[] => Array.isArray(v) && v.every(isTemplateView)); }
 instantiateTemplate(id: string, input: TemplateInstantiateInput) { return templateRequest(`/api/v1/templates/${encodeURIComponent(id)}/instantiate`, 'POST', (v): v is TemplateInstantiateResult => isObject(v) && Object.keys(v).length === 4 && v.template_id === id && isQuota(v.template_version) && (('type' in input && input.type === 'node') ? v.type === 'node' && !('inbound_id' in v) && !('outbound_id' in v) : ('type' in input && input.type === 'inbound') ? isNonEmptyString(v.inbound_id) && !('outbound_id' in v) : isNonEmptyString(v.outbound_id) && !('inbound_id' in v)) && isNodeDraft(v.draft) && v.draft.node_id === input.target_node_id, input); }

  exportAllClients(input: AllClientsExportRequest): Promise<Result<AllClientsExportResult>> {
    return staticExportRequest(input, isAllClientsExportResult, '/api/v1/subscriptions/export/all-clients');
  }
  exportStaticSubscription(input: StaticExportRequest): Promise<Result<StaticExportResult>> {
    return staticExportRequest(input, isStaticExportResult);
  }

  async getClientTrafficHistory(query: ClientTrafficHistoryQuery): Promise<Result<ClientTrafficHistory>> {
    const params = new URLSearchParams({from: query.from, to: query.to, limit: String(query.limit)});
    if (query.cursor !== undefined) params.set('cursor', query.cursor);
    let response: Response;
    try { response = await fetch(`/api/v1/traffic/client-history?${params}`, {method: 'GET', cache: 'no-store'}); }
    catch { return err('network', 'unreachable', 'Client traffic history is unreachable'); }
    let body: unknown;
    try { body = await response.json(); } catch { return err('fetch', 'invalid_response', 'Invalid client traffic history response'); }
    const failure = parseBackendError(body);
    if (failure) return {ok: false, error: failure};
    if (response.status !== 200 || !isObject(body) || body.ok !== true || !isNonEmptyString(body.request_id) || !isClientTrafficHistory(body.data, query))
      return err('fetch', 'invalid_response', 'Invalid client traffic history response');
    return ok(body.data);
  }
  async getNodeScopeHistory(id: string, query: NodeScopeHistoryQuery): Promise<Result<NodeScopeHistory>> {
    const params = new URLSearchParams({ scope: query.scope, from: query.from, to: query.to, limit: String(query.limit) });
    if (query.cursor !== undefined) params.set('cursor', query.cursor);
    let response: Response;
    try { response = await fetch(`${NODES_PATH}/${encodeURIComponent(id)}/scope-history?${params}`, { method: 'GET', cache: 'no-store' }); }
    catch { return err('network', 'unreachable', 'Scope history is unreachable'); }
    let body: unknown;
    try { body = await response.json(); } catch { return err('fetch', 'invalid_response', 'Invalid scope history response'); }
    const failure = parseBackendError(body);
    if (failure) return { ok: false, error: failure };
    if (response.status !== 200 || !isObject(body) || body.ok !== true || !isNonEmptyString(body.request_id) || !isNodeScopeHistory(body.data, id, query))
      return err('fetch', 'invalid_response', 'Invalid scope history response');
    return ok(body.data);
  }
  async getNodeResourceHistory(id: string, query: NodeResourceHistoryQuery): Promise<Result<NodeResourceHistory>> {
    const params = new URLSearchParams({ resource: query.resource, from: query.from, to: query.to, limit: String(query.limit) });
    if (query.cursor !== undefined) params.set('cursor', query.cursor);
    let response: Response;
    try { response = await fetch(`${NODES_PATH}/${encodeURIComponent(id)}/resource-history?${params}`, { method: 'GET', cache: 'no-store' }); }
    catch { return err('network', 'unreachable', 'Resource history is unreachable'); }
    let body: unknown;
    try { body = await response.json(); } catch { return err('fetch', 'invalid_response', 'Invalid resource history response'); }
    const failure = parseBackendError(body);
    if (failure) return { ok: false, error: failure };
    if (response.status !== 200 || !isObject(body) || body.ok !== true || !isNonEmptyString(body.request_id) || !isNodeResourceHistory(body.data, id, query))
      return err('fetch', 'invalid_response', 'Invalid resource history response');
    return ok(body.data);
  }
  async getNodeTrafficHistory(id: string, query: NodeTrafficHistoryQuery): Promise<Result<NodeTrafficHistory>> {
    const params = new URLSearchParams({ from: query.from, to: query.to, limit: String(query.limit) });
    if (query.cursor !== undefined) params.set('cursor', query.cursor);
    let response: Response;
    try { response = await fetch(`${NODES_PATH}/${encodeURIComponent(id)}/traffic-history?${params}`, { method: 'GET', cache: 'no-store' }); }
    catch { return err('network', 'unreachable', 'Traffic history is unreachable'); }
    let body: unknown;
    try { body = await response.json(); } catch { return err('fetch', 'invalid_response', 'Invalid traffic history response'); }
    const failure = parseBackendError(body);
    if (failure) return { ok: false, error: failure };
    if (response.status !== 200 || !isObject(body) || body.ok !== true || !isNonEmptyString(body.request_id) || !isNodeTrafficHistory(body.data, id))
      return err('fetch', 'invalid_response', 'Invalid traffic history response');
    return ok(body.data);
  }
  readonly kind = 'rest' as const;

  bindHostnameToInbound(nodeId: string, inboundId: string, input: HostnameBindingInput): Promise<Result<NodeDraft>> {
    return certificateRequest(`${NODES_PATH}/${encodeURIComponent(nodeId)}/inbounds/${encodeURIComponent(inboundId)}/hostname-binding`, 'POST', (v): v is NodeDraft => isNodeDraft(v) && v.node_id === nodeId, input);
  }
  buildCFXHTTPPreset(nodeId: string, input: CFXHTTPPresetInput, signal?: AbortSignal): Promise<Result<CFXHTTPPreset>> {
    return certificateRequest(`${NODES_PATH}/${encodeURIComponent(nodeId)}/cfxhttp-preset`, 'POST', (v): v is CFXHTTPPreset =>
      isObject(v) && Object.keys(v).length === 5 && v.node_id === nodeId && v.hostname_id === input.hostname_id &&
      v.profile_id === input.profile_id && isNonEmptyString(v.fqdn) && isObject(v.inbound) &&
      v.inbound.id === input.inbound_id && v.inbound.tag === input.tag && v.inbound.protocol === 'vless' &&
      isObject(v.inbound.protocol_config) && typeof v.inbound.protocol_config.decryption === 'string' &&
      isObject(v.inbound.transport) && v.inbound.transport.Kind === 'xhttp' && isObject(v.inbound.transport.XHTTP) &&
      isObject(v.inbound.security) && v.inbound.security.Kind === 'tls' && isObject(v.inbound.security.TLS) &&
      Array.isArray(v.inbound.security.TLS.Certificates), input, 200, signal);
  }

  generateWARPParameters(signal?: AbortSignal): Promise<Result<WARPParameters>> {
    return this.prepareWARP('generate', {}, signal);
  }
  importWARPParameters(input: WARPImportInput, signal?: AbortSignal): Promise<Result<WARPParameters>> {
    return this.prepareWARP('import', { device_id: input.device_id, access_token: input.access_token, private_key: input.private_key }, signal);
  }
  private async prepareWARP(source: 'generate' | 'import', input: object, signal?: AbortSignal): Promise<Result<WARPParameters>> {
    let response: Response;
    try {
      response = await fetch(`/api/v1/warp/${source}`, { method: 'POST', signal,
        headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(input) });
    } catch (cause) {
      return signal?.aborted || (cause instanceof Error && cause.name === 'AbortError') ?
        err('network', 'aborted', 'WARP request was cancelled; remote registration may still have occurred') :
        err('network', 'unreachable', 'WARP request is unreachable; operation result is unknown');
    }
    let body: unknown;
    try { body = await response.json(); }
    catch { return err('fetch', 'invalid_response', 'WARP response is invalid; operation result is unknown'); }
    const backend = parseBackendError(body);
    if (backend) return { ok: false, error: backend };
    if (response.status !== 200 || !isObject(body) || body.ok !== true || !isNonEmptyString(body.request_id) || !isWARPParameters(body.data)) {
      return err('fetch', 'invalid_response', 'WARP response is invalid; operation result is unknown');
    }
    return ok(body.data);
  }

  async generateRealityKeyPair(signal?: AbortSignal): Promise<Result<RealityKeyPair>> {
    let response: Response;
    try {
      response = await fetch('/api/v1/security/reality/keypair', { method: 'POST', signal });
    } catch (cause) {
      if (signal?.aborted || (cause instanceof Error && cause.name === 'AbortError')) {
        return err('network', 'aborted', 'REALITY key pair request was cancelled');
      }
      return err('network', 'unreachable', 'REALITY key pair request is unreachable');
    }
    let body: unknown;
    try { body = parse(await response.text()); }
    catch (cause) {
      return signal?.aborted || (cause instanceof Error && cause.name === 'AbortError') ? err('network', 'aborted', 'REALITY key pair request was cancelled') :
        err('fetch', 'invalid_response', 'REALITY key pair response is invalid');
    }
    const backend = parseBackendError(body);
    if (backend) return { ok: false, error: backend };
    if (response.status !== 200 || !isObject(body) || body.ok !== true || !isNonEmptyString(body.request_id) ||
        !isObject(body.data) || !isNonEmptyString(body.data.private_key) || !isNonEmptyString(body.data.public_key)) {
      return err('fetch', 'invalid_response', 'REALITY key pair response is invalid');
    }
    return ok({ private_key: body.data.private_key, public_key: body.data.public_key });
  }
  async generateRealityShortID(signal?: AbortSignal): Promise<Result<RealityShortID>> {
    let response: Response;
    try {
      response = await fetch('/api/v1/security/reality/short-id', { method: 'POST', signal });
    } catch (cause) {
      if (signal?.aborted || (cause instanceof Error && cause.name === 'AbortError')) {
        return err('network', 'aborted', 'REALITY short ID request was cancelled');
      }
      return err('network', 'unreachable', 'REALITY short ID request is unreachable');
    }
    let body: unknown;
    try { body = parse(await response.text()); }
    catch (cause) {
      return signal?.aborted || (cause instanceof Error && cause.name === 'AbortError') ? err('network', 'aborted', 'REALITY short ID request was cancelled') :
        err('fetch', 'invalid_response', 'REALITY short ID response is invalid');
    }
    const backend = parseBackendError(body);
    if (backend) return { ok: false, error: backend };
    if (response.status !== 200 || !isObject(body) || body.ok !== true || !isNonEmptyString(body.request_id) ||
        !isObject(body.data) || !isNonEmptyString(body.data.short_id)) {
      return err('fetch', 'invalid_response', 'REALITY short ID response is invalid');
    }
    return ok({ short_id: body.data.short_id });
  }
  listCredentials(): Promise<Result<CredentialView[]>> { return onboardingRequest('/api/v1/credentials', 'GET', (v): v is CredentialView[] => Array.isArray(v) && v.every(isCredentialView)); }
  createCredential(input: CreateCredentialInput): Promise<Result<CredentialView>> { return onboardingRequest('/api/v1/credentials', 'POST', isCredentialView, input); }
  deleteCredential(id: string): Promise<Result<CredentialDeleteReport>> {
    return onboardingRequest(`/api/v1/credentials/${encodeURIComponent(id)}`, 'DELETE',
      (v): v is CredentialDeleteReport => isObject(v) && Object.keys(v).length === 1 && v.id === id);
  }
  updateCredential(id: string, patch: CredentialUpdatePatch): Promise<Result<CredentialView>> {
    return onboardingRequest(`/api/v1/credentials/${encodeURIComponent(id)}`, 'PATCH', (v): v is CredentialView => isCredentialView(v) && v.id === id, patch);
  }
  updateNode(nodeId: string, patch: NodeUpdatePatch): Promise<Result<CreatedNode>> {
    return onboardingRequest(`${NODES_PATH}/${encodeURIComponent(nodeId)}`, 'PATCH',
      (value): value is CreatedNode => isCreatedNode(value) && value.ID === nodeId, patch);
  }
  deleteNode(nodeId: string): Promise<Result<NodeDeleteReport>> {
    return onboardingRequest(`${NODES_PATH}/${encodeURIComponent(nodeId)}`, 'DELETE',
      (value): value is NodeDeleteReport => isObject(value) && Object.keys(value).length === 1 && value.id === nodeId);
  }
  getPasswordPolicy(nodeId: string): Promise<Result<PasswordPolicyState>> {
    return onboardingRequest(`${NODES_PATH}/${encodeURIComponent(nodeId)}/onboarding/password-policy`, 'GET', (v): v is PasswordPolicyState => {
      if (!isObject(v) || typeof v.can_continue !== 'boolean' || (v.workspace !== undefined && typeof v.workspace !== 'boolean') || (v.reason !== undefined && typeof v.reason !== 'string')) return false;
      const matches = (value: unknown, kind: string) => {
        const task = parseTaskRecord(value);
        return task !== null && task.node_id === nodeId && task.kind === kind;
      };
      if (v.download !== undefined) {
        const d = v.download;
        if (!isObject(d) || (d.reason !== undefined && typeof d.reason !== 'string') ||
          (d.latest !== undefined && !matches(d.latest, 'node.onboard.download-recovery'))) return false;
        const t = d.target;
        if (t !== undefined && (!isObject(t) || !isNonEmptyString(t.host) || !Number.isInteger(t.ssh_port) ||
          !isNonEmptyString(t.credential_id) || !isTimestamp(t.credential_updated_at) || (t.login_method !== undefined && t.login_method !== 'publickey') || !isNonEmptyString(t.trust_version))) return false;
      }
      const dd = v.dd_installation;
      const recovered = parseTaskRecord(v.managed);
      if (dd !== undefined || recovered?.kind === 'node.dd') {
        if (!isObject(dd) || !recovered || recovered.kind !== 'node.dd' || recovered.node_id !== nodeId ||
          recovered.status !== 'success' || !isObject(recovered.payload) || recovered.payload.outcome !== 'complete' ||
          recovered.payload.node_id !== nodeId || dd.node_id !== nodeId || !isNonEmptyString(dd.attempt_task_id) || !isNonEmptyString(dd.task_id) || dd.task_id !== dd.root_task_id ||
          dd.root_task_id !== recovered.payload.root_task_id || dd.previous_task_id !== recovered.payload.previous_task_id ||
          (dd.previous_task_id !== undefined && !isNonEmptyString(dd.previous_task_id)) || !isNonEmptyString(dd.plan_id)) return false;
      }
      return (v.managed === undefined || recovered?.kind === 'node.dd' || matches(v.managed, 'node.bootstrap') || matches(v.managed, 'node.onboard.download-recovery')) &&
        (v.original === null || matches(v.original, 'node.onboard')) &&
        (v.latest === null || matches(v.latest, 'node.onboard.password-policy'));
    });
  }
  continueDownload(nodeId: string, after: string, target: RecoveryTarget, password: string): Promise<Result<TaskRecord>> {
    return onboardingRequest(`${NODES_PATH}/${encodeURIComponent(nodeId)}/onboarding/download-recovery`, 'POST', (v): v is TaskRecord => {
      const task = parseTaskRecord(v);
      return task !== null && task.node_id === nodeId && task.kind === 'node.onboard.download-recovery' && isObject(task.payload) &&
        task.payload.after_task === after && task.payload.source_task === after;
    }, {after_task_id: after, target, password}, 202, undefined, '继续安装', 'error');
  }
  continuePasswordPolicy(nodeId: string, afterTaskId: string): Promise<Result<TaskRecord>> {
    return onboardingRequest(`${NODES_PATH}/${encodeURIComponent(nodeId)}/onboarding/password-policy`, 'POST', (v): v is TaskRecord => {
      const task = parseTaskRecord(v);
      return task !== null && task.node_id === nodeId && task.kind === 'node.onboard.password-policy' && isObject(task.payload) && task.payload.after_task === afterTaskId;
    }, {after_task_id: afterTaskId}, 202);
  }
  onboardNode(input: OnboardNodeInput): Promise<Result<TaskRecord>> {
    return onboardingRequest(`${NODES_PATH}/onboard`, 'POST', (value): value is TaskRecord => {
      const task = parseTaskRecord(value);
      return task !== null && task.kind === 'node.onboard' && !!task.node_id && (!input.node_id || task.node_id === input.node_id);
    }, input, 202);
  }
  createNode(input: CreateNodeInput): Promise<Result<CreatedNode>> { return onboardingRequest(NODES_PATH, 'POST', isCreatedNode, input); }
  verifyNodeAuth(nodeId: string, input: EditAuthInput): Promise<Result<EditAuthCheck[]>> {
    return onboardingRequest(`${NODES_PATH}/${encodeURIComponent(nodeId)}/verify-auth`, 'POST', isEditAuthChecks, input, 200, undefined, 'SSH 认证复核', 'error');
  }
  testNodeSSH(nodeId: string): Promise<Result<SSHTestResult>> { return onboardingRequest(`${NODES_PATH}/${encodeURIComponent(nodeId)}/test-ssh`, 'POST', isSSHTestResult); }
  confirmHostKey(nodeId: string, input: ConfirmHostKeyInput): Promise<Result<HostKeyConfirmation>> {
    return onboardingRequest(`${NODES_PATH}/${encodeURIComponent(nodeId)}/ssh-host-key/confirm`, 'POST', (v): v is HostKeyConfirmation => isObject(v) && v.node_id === nodeId && isSSHTrust(v.trusted) && v.trusted.confirmed, input);
  }
  getCoreVersions(core?: VersionedCore, purpose?: 'bootstrap'): Promise<Result<CoreVersions>> {
    const query = new URLSearchParams();
    if (core !== undefined) query.set('core', core);
    if (purpose === 'bootstrap') query.set('bootstrap', 'true');
    return onboardingRequest(`/api/v1/core/versions${query.size ? '?' + query.toString() : ''}`, 'GET', (v): v is CoreVersions => {
      if (!isObject(v) || !isTimestamp(v.read_at) || !Array.isArray(v.versions) || !v.versions.length) return false;
      const versions = v.versions;
      if (!versions.every(r => isObject(r) && isBareCoreVersion(r.version) &&
        r.tag === `v${r.version}` && isNonEmptyString(r.source_commit) && typeof r.prerelease === 'boolean' &&
        typeof r.release_id === 'number' && Number.isSafeInteger(r.release_id) && r.release_id > 0)) return false;
      if (v.management_update !== undefined && (core !== 'sing-box' || !isObject(v.management_update) ||
        !isNonEmptyString(v.management_update.node_release) || !isNonEmptyString(v.management_update.source_node_release))) return false;
      const known = new Set(versions.map(r => r.version));
      return known.size === versions.length && (v.bootstrap === undefined || (isObject(v.bootstrap) &&
        Object.entries(v.bootstrap).every(([version, entry]) => known.has(version) && isObject(entry) &&
          typeof entry.available === 'boolean' && typeof entry.node_release === 'string' &&
          (entry.node_release === '' || /^v[0-9]+\.[0-9]+\.[0-9]+(?:[-.][A-Za-z0-9.-]+)?$/.test(entry.node_release) ||
            (core === 'sing-box' && version === '1.14.6' && /^bootstrap-v0\.1\.7-pm07\.[0-9]+$/.test(entry.node_release))))));
    });
  }
  getOfficialCoreVersions(core?: VersionedCore): Promise<Result<OfficialCoreVersions>> {
    const query = core === undefined ? '' : `?core=${encodeURIComponent(core)}`;
    const repository = core === 'sing-box' ? 'SagerNet/sing-box' : 'XTLS/Xray-core';
    return onboardingRequest(`/api/v1/core/versions/official${query}`, 'GET', (v): v is OfficialCoreVersions =>
      isObject(v) && v.repository === repository && isTimestamp(v.read_at) && Array.isArray(v.versions) &&
      v.versions.every(r => isObject(r) && isNonEmptyString(r.tag) && typeof r.prerelease === 'boolean' &&
        isTimestamp(r.published_at) && typeof r.supported === 'boolean'));
  }
  async getInstalledCoreFiles(nodeId: string, core: VersionedCore): Promise<Result<InstalledCoreFiles>> {
    let response: Response;
    try {
      response = await fetch(`${NODES_PATH}/${encodeURIComponent(nodeId)}/core/installed?core=${encodeURIComponent(core)}`, { method: 'GET', cache: 'no-store' });
    } catch {
      return err('network', 'unreachable', '所选节点已安装文件请求不可达。');
    }
    let body: unknown;
    try { body = await response.json(); }
    catch { return err('fetch', 'invalid_response', '所选节点已安装文件响应无效。'); }
    const failure = parseBackendError(body);
    if (failure) return { ok: false, error: failure };
    if (response.status !== 200 || !isObject(body) || body.ok !== true || !isNonEmptyString(body.request_id) ||
        !isInstalledCoreFiles(body.data, nodeId, core)) return err('fetch', 'invalid_response', '所选节点已安装文件响应无效。');
    return ok(body.data);
  }
  installCore(nodeId: string, version: string, core?: VersionedCore): Promise<Result<TaskRecord>> {
    const query = core === 'sing-box' ? '?core=sing-box' : '';
    return onboardingRequest(`${NODES_PATH}/${encodeURIComponent(nodeId)}/core/install${query}`, 'POST', (v): v is TaskRecord => { const t = parseTaskRecord(v); return t !== null && t.node_id === nodeId && t.kind === 'node.core.install' && t.status === 'queued'; }, { version }, 202);
  }
  updateNodeManagement(nodeId: string, nodeRelease: string): Promise<Result<TaskRecord>> {
    return onboardingRequest(`${NODES_PATH}/${encodeURIComponent(nodeId)}/management/update`, 'POST', (v): v is TaskRecord => {
      const task = parseTaskRecord(v);
      return task !== null && task.node_id === nodeId && task.kind === 'node.management.update' && task.status === 'queued';
    }, { node_release: nodeRelease }, 202);
  }
  bootstrapNode(nodeId: string, input: BootstrapInput): Promise<Result<TaskRecord>> {
    return onboardingRequest(`${NODES_PATH}/${encodeURIComponent(nodeId)}/bootstrap`, 'POST', (v): v is TaskRecord => { const task = parseTaskRecord(v); return task !== null && task.node_id === nodeId && task.status === 'queued'; }, input, 202);
  }
  ddNode(nodeId: string, input: NodeDDInput): Promise<Result<TaskRecord>> {
    return onboardingRequest(`${NODES_PATH}/${encodeURIComponent(nodeId)}/dd`, 'POST', (v): v is TaskRecord => {
      if (!isObject(v) || Object.keys(v).length !== 9) return false;
      const task = parseTaskRecord(v);
      if (!task || task.kind !== 'node.dd' || task.node_id !== nodeId || task.status !== 'queued' || !isObject(task.payload)) return false;
      const p = task.payload, o = p.options;
      return p.node_id === nodeId && p.root_task_id === task.id && isNonEmptyString(p.installation_id) && isObject(o) && o.confirm === true && o.os_version === input.os_version && o.target_disk === input.target_disk && isObject(o.bootstrap) && o.bootstrap.node_release === input.bootstrap.node_release && isObject(o.bootstrap.core) && o.bootstrap.core.type === input.bootstrap.core.type && o.bootstrap.core.version === input.bootstrap.core.version && o.bootstrap.core.api_address === input.bootstrap.core.api_address;
    }, input, 202);
  }
  resumeNodeDD(taskId: string, input: NodeDDResumeInput): Promise<Result<TaskRecord>> {
    return onboardingRequest(`/api/v1/tasks/${encodeURIComponent(taskId)}/dd/resume`, 'POST', (v): v is TaskRecord => {
      if (!isObject(v) || Object.keys(v).length !== 9) return false;
      const task = parseTaskRecord(v);
      return task !== null && task.kind === 'node.dd' && task.status === 'queued' && isObject(task.payload) && task.payload.node_id === task.node_id && task.payload.previous_task_id === taskId && isNonEmptyString(task.payload.root_task_id) && isNonEmptyString(task.payload.installation_id);
    }, input, 202);
  }

  getNodeQuota(id: string): Promise<Result<NodeQuotaPolicy>> { return policyRequest('nodes', id, isNodeQuota); }
  patchNodeQuota(id: string, patch: NodeQuotaPatch): Promise<Result<NodeQuotaSave>> { return policyRequest('nodes', id, isNodeQuotaSave, patch); }
  getClientTrafficPolicy(id: string): Promise<Result<ClientTrafficPolicy>> { return policyRequest('clients', id, isClientTraffic); }
  patchClientTrafficPolicy(id: string, patch: ClientTrafficPatch): Promise<Result<ClientTrafficSave>> { return policyRequest('clients', id, isClientTrafficSave, patch); }


  getNodeHealthCards(): Promise<Result<NodeHealthCard[]>> {
    return onboardingRequest('/api/v1/dashboard/nodes', 'GET', (v): v is NodeHealthCard[] => Array.isArray(v) && v.every(c => isObject(c) && typeof c.node_id === 'string' && isObject(c.management) && Array.isArray(c.candidates) && Array.isArray(c.selections)));
  }
  getProbeSelections(nodeId: string): Promise<Result<ProbeRecord[]>> {
    return onboardingRequest(`${NODES_PATH}/${encodeURIComponent(nodeId)}/probe-selections`, 'GET', (v): v is ProbeRecord[] => Array.isArray(v));
  }
  putProbeSelections(nodeId: string, selections: ProbeSelection[]): Promise<Result<ProbeRecord[]>> {
    return onboardingRequest(`${NODES_PATH}/${encodeURIComponent(nodeId)}/probe-selections`, 'PUT', (v): v is ProbeRecord[] => Array.isArray(v), { selections });
  }
  probeNode(nodeId: string): Promise<Result<TaskRecord>> {
    return onboardingRequest(`${NODES_PATH}/${encodeURIComponent(nodeId)}/probe`, 'POST', (v): v is TaskRecord => { const task = parseTaskRecord(v); return task !== null && task.node_id === nodeId && task.kind === 'node.probe'; }, undefined, 202);
  }
  async getDashboardSummary(): Promise<Result<DashboardSummary>> {
    let response: Response;
    try {
      response = await fetch(DASHBOARD_SUMMARY_PATH, { method: 'GET' });
    } catch {
      return dashboardUnavailable('unreachable');
    }

    let body: unknown;
    try {
      body = await response.json();
    } catch {
      return dashboardUnavailable('invalid_response');
    }

    if (response.status === 200) {
      const summary = parseDashboardSummary(body);
      return summary ? ok(summary) : dashboardUnavailable('invalid_response');
    }

    if (response.status === 503) {
      return parseUnavailableEnvelope(body)
        ? dashboardUnavailable('unreachable')
        : dashboardUnavailable('invalid_response');
    }

    return dashboardUnavailable('invalid_response');
  }

  async getNodeDetail(id: string): Promise<Result<SavedNodeDetail>> {
    let response: Response;
    try { response = await fetch('/api/v1/nodes/' + encodeURIComponent(id), { method: 'GET', cache: 'no-store' }); }
    catch { return err('network', 'unreachable', 'Node detail request is unreachable'); }
    let body: unknown;
    try { body = await response.json(); } catch { return nodeListInvalidResponse(); }
    const failure = parseBackendError(body);
    if (failure) return { ok: false, error: failure };
    if (response.status !== 200 || !isObject(body) || body.ok !== true || !isNonEmptyString(body.request_id) || !isObject(body.data)) return nodeListInvalidResponse();
    const data = body.data; const node = parseNodeSummary(data.node);
    if (!node || node.id !== id || !isTimestamp(data.read_at) || !(data.observation === null || isSavedObservation(data.observation, id))) return nodeListInvalidResponse();
    return ok({ node, observation: data.observation, read_at: data.read_at });
  }

  async listNodes(): Promise<Result<NodeSummary[]>> {
    let response: Response;
    try {
      response = await fetch(NODES_PATH, { method: 'GET' });
    } catch {
      return err('network', 'unreachable', 'Node list request is unreachable');
    }

    let body: unknown;
    try {
      body = await response.json();
    } catch {
      return nodeListInvalidResponse();
    }

    const backendError = parseBackendError(body);
    if (backendError) return { ok: false, error: backendError };

    if (response.status !== 200) return nodeListInvalidResponse();
    const nodes = parseNodeList(body);
    return nodes ? ok(nodes) : nodeListInvalidResponse();
  }

  installKernel(nodeId: string, selection: KernelPackage): Promise<Result<TaskRecord>> {
    return onboardingRequest(`${NODES_PATH}/${encodeURIComponent(nodeId)}/system/kernel/install`, 'POST', (v): v is TaskRecord => {
      const task = parseTaskRecord(v);
      return isObject(v) && Object.keys(v).length === 9 && task !== null && task.kind === 'node.kernel.install' && task.node_id === nodeId && task.status === 'queued';
    }, { name: selection.name, version: selection.version, architecture: selection.architecture }, 202);
  }

  getKernelDefault(nodeId: string): Promise<Result<KernelDefaultState>> {
    return onboardingRequest(`${NODES_PATH}/${encodeURIComponent(nodeId)}/system/kernel/default`, 'GET',
      (v): v is KernelDefaultState => isKernelDefaultState(v) && v.node_id === nodeId);
  }

  getCoreServiceLogs(nodeId: string, core: VersionedCore): Promise<Result<CoreServiceLogs>> {
    return onboardingRequest(`${NODES_PATH}/${encodeURIComponent(nodeId)}/system/core-logs?core=${encodeURIComponent(core)}`, 'GET',
      (v): v is CoreServiceLogs => isObject(v) && v.node_id === nodeId && v.core === core && v.unit === `${core}.service` &&
        isTimestamp(v.read_at) && v.read_at.endsWith('Z') && typeof v.content === 'string');
  }

  setDefaultKernel(nodeId: string, selection: KernelDefaultSelection): Promise<Result<TaskRecord>> {
    return onboardingRequest(`${NODES_PATH}/${encodeURIComponent(nodeId)}/system/kernel/default`, 'POST', (v): v is TaskRecord => {
      const task = parseTaskRecord(v);
      return isObject(v) && Object.keys(v).length === 9 && task !== null && task.kind === 'node.kernel.default' && task.node_id === nodeId && task.status === 'queued';
    }, { entry_id: selection.entry_id, snapshot: selection.snapshot }, 202);
  }

  applyNetworkTuning(nodeId: string, preset: NetworkTuningPreset): Promise<Result<TaskRecord>> {
    return onboardingRequest(`${NODES_PATH}/${encodeURIComponent(nodeId)}/system/tuning`, 'POST', (v): v is TaskRecord => {
      const task = parseTaskRecord(v);
      return isObject(v) && Object.keys(v).length === 9 && task !== null && task.kind === 'node.network.tuning' && task.node_id === nodeId && task.status === 'queued' && task.phase === '' && task.progress === 0;
    }, { preset }, 202);
  }

  previewRouteTuning(input: RouteTuningInput, signal?: AbortSignal): Promise<Result<RouteTuningPlan>> {
    return onboardingRequest('/api/v1/system/route-tuning/preview', 'POST',
      (v): v is RouteTuningPlan => isRouteTuningPlan(v, input), input, 200, signal, 'TCP 线路预览');
  }

  applyRouteTuning(nodeId: string, input: RouteTuningInput, previewId: string): Promise<Result<TaskRecord>> {
    return onboardingRequest(routeTuningNodePath(nodeId), 'POST',
      (v): v is TaskRecord => isRouteTuningAccepted(v, nodeId, 'apply'), { input, preview_id: previewId }, 202);
  }

  previewRouteRestore(nodeId: string, taskId: string, signal?: AbortSignal): Promise<Result<RouteTuningRestorePlan>> {
    return onboardingRequest(routeTuningRestorePath(nodeId, taskId), 'GET',
      (v): v is RouteTuningRestorePlan => isObject(v) && v.node_id === nodeId && v.original_task_id === taskId &&
        [v.preview_id, v.alias, v.address, v.original_address, v.persistence_path].every(isNonEmptyString) &&
        isRouteTuningSettings(v.settings) && isObject(v.original_file) &&
        (v.original_file.state === 'absent' && v.original_file.content_base64 === null ||
          v.original_file.state === 'owned' && isNonEmptyString(v.original_file.content_base64)),
      undefined, 200, signal, 'TCP 恢复预览');
  }

  restoreRouteTuning(nodeId: string, taskId: string, previewId: string): Promise<Result<TaskRecord>> {
    return onboardingRequest(routeTuningRestorePath(nodeId, taskId), 'POST',
      (v): v is TaskRecord => isRouteTuningAccepted(v, nodeId, 'restore', taskId), { preview_id: previewId }, 202);
  }

  prepareProviderCleanup(nodeId: string, selection: CleanupSelection, signal?: AbortSignal): Promise<Result<CleanupPlan>> {
    const query = new URLSearchParams();
    selection.services.forEach(service => query.append('service', service));
    selection.packages.forEach(p => query.append('package', `${p.name}:${p.architecture}`));
    return onboardingRequest(`${NODES_PATH}/${encodeURIComponent(nodeId)}/system/services/remove?${query}`, 'GET',
      (v): v is CleanupPlan => isCleanupPlan(v) && v.node_id === nodeId && JSON.stringify(v.selection) === JSON.stringify(selection), undefined, 200, signal);
  }

  removeProviderBloat(nodeId: string, request: CleanupRequest): Promise<Result<TaskRecord>> {
    return onboardingRequest(`${NODES_PATH}/${encodeURIComponent(nodeId)}/system/services/remove`, 'POST', (v): v is TaskRecord => {
      const task = parseTaskRecord(v);
      return isObject(v) && Object.keys(v).length === 9 && task !== null && task.kind === 'node.provider.cleanup' && task.node_id === nodeId && task.status === 'queued' && task.phase === '' && task.progress === 0;
    }, { services: request.services, packages: request.packages, snapshot: request.snapshot }, 202);
  }

  async listCommandTemplates(): Promise<Result<CommandTemplate[]>> {
    const result = await onboardingRequest('/api/v1/system/command-templates', 'GET',
      (v): v is { templates: CommandTemplate[] } => isObject(v) && Object.keys(v).length === 1 && Array.isArray(v.templates) && v.templates.length === 2 && v.templates.every(isCommandTemplate) && v.templates[0].id === 'journal-unit' && v.templates[1].id === 'https-basic-status', undefined, 200, undefined, 'Command templates');
    return result.ok ? ok(result.value.templates) : result;
  }
  previewCommandTemplate(nodeId: string, templateId: string, input: CommandTemplateInput): Promise<Result<CommandTemplatePreview>> {
    return onboardingRequest(`${NODES_PATH}/${encodeURIComponent(nodeId)}/command-templates/${encodeURIComponent(templateId)}/preview`, 'POST',
      (v): v is CommandTemplatePreview => isCommandTemplatePreview(v, nodeId, templateId, input.template_version, input.params), { template_version: input.template_version, params: input.params }, 200, undefined, 'Command template preview');
  }
  runCommandTemplate(nodeId: string, templateId: string, input: CommandTemplateInput): Promise<Result<TaskRecord>> {
    return onboardingRequest(`${NODES_PATH}/${encodeURIComponent(nodeId)}/command-templates/${encodeURIComponent(templateId)}/run`, 'POST', (v): v is TaskRecord => {
      const task = parseTaskRecord(v);
      return isObject(v) && Object.keys(v).length === 9 && task !== null && task.kind === 'node.command.template' && task.node_id === nodeId && task.status === 'queued' && task.phase === '' && task.progress === 0;
    }, { template_version: input.template_version, params: input.params }, 202, undefined, 'Command template');
  }

  listCommandPresets(): Promise<Result<CommandPreset[]>> {
    return onboardingRequest(COMMAND_PRESETS_PATH, 'GET',
      (v): v is CommandPreset[] => Array.isArray(v) && v.every(isCommandPreset), undefined, 200, undefined, 'Command preset library');
  }

  createCommandPreset({ name, command }: CommandPresetInput): Promise<Result<CommandPreset>> {
    return onboardingRequest(COMMAND_PRESETS_PATH, 'POST', isCommandPreset, { name, command }, 201, undefined, 'Command preset library');
  }

  updateCommandPreset(id: string, { name, command }: CommandPresetInput): Promise<Result<CommandPreset>> {
    return onboardingRequest(`${COMMAND_PRESETS_PATH}/${encodeURIComponent(id)}`, 'PUT',
      (v): v is CommandPreset => isCommandPreset(v) && v.id === id, { name, command }, 200, undefined, 'Command preset library');
  }

  deleteCommandPreset(id: string): Promise<Result<CommandPresetDelete>> {
    return onboardingRequest(`${COMMAND_PRESETS_PATH}/${encodeURIComponent(id)}`, 'DELETE',
      (v): v is CommandPresetDelete => isObject(v) && Object.keys(v).length === 1 && v.preset_id === id, undefined, 200, undefined, 'Command preset library');
  }

  runCustomCommand(nodeId: string, command: string): Promise<Result<TaskRecord>> {
    return onboardingRequest(`${NODES_PATH}/${encodeURIComponent(nodeId)}/commands`, 'POST', (v): v is TaskRecord => {
      const task = parseTaskRecord(v);
      return isObject(v) && Object.keys(v).length === 9 && task !== null && task.kind === 'node.custom.command' && task.node_id === nodeId && task.status === 'queued' && task.phase === '' && task.progress === 0;
    }, { command }, 202);
  }

  runSystemUpgrade(nodeId: string, mode: SystemUpgradeMode): Promise<Result<TaskRecord>> {
    return onboardingRequest(`${NODES_PATH}/${encodeURIComponent(nodeId)}/system/upgrade`, 'POST', (v): v is TaskRecord => {
      const task = parseTaskRecord(v);
      return isObject(v) && Object.keys(v).length === 9 && task !== null && task.kind === 'node.system.upgrade' && task.node_id === nodeId && task.status === 'queued' && task.phase === '' && task.progress === 0;
    }, { mode }, 202);
  }

  runAptUpdate(nodeId: string): Promise<Result<TaskRecord>> {
    return onboardingRequest(`${NODES_PATH}/${encodeURIComponent(nodeId)}/system/apt-update`, 'POST', (v): v is TaskRecord => {
      const task = parseTaskRecord(v);
      return isObject(v) && Object.keys(v).length === 9 && task !== null && task.kind === 'node.apt.update' && task.node_id === nodeId && task.status === 'queued';
    }, undefined, 202);
  }

  rebootNode(nodeId: string): Promise<Result<TaskRecord>> {
    return onboardingRequest(`${NODES_PATH}/${encodeURIComponent(nodeId)}/system/reboot`, 'POST', (v): v is TaskRecord => {
      const task = parseTaskRecord(v);
      return isObject(v) && Object.keys(v).length === 9 && task !== null && task.kind === 'node.reboot' && task.node_id === nodeId && task.status === 'queued';
    }, undefined, 202);
  }

  async listAvailableKernels(nodeId: string): Promise<Result<KernelPackage[]>> {
    let response: Response;
    try {
      response = await fetch(KERNELS_PATH(nodeId), { method: 'GET' });
    } catch {
      return err('network', 'unreachable', 'Kernel list request is unreachable');
    }

    let body: unknown;
    try {
      body = await response.json();
    } catch {
      return kernelListInvalidResponse();
    }

    const backendError = parseBackendError(body);
    if (backendError) return { ok: false, error: backendError };

    if (response.status !== 200) return kernelListInvalidResponse();
    const kernels = parseKernelList(body);
    return kernels ? ok(kernels) : kernelListInvalidResponse();
  }

  async listTaskRecords(): Promise<Result<TaskRecord[]>> {
    let response: Response;
    try {
      response = await fetch(TASKS_PATH, { method: 'GET' });
    } catch {
      return err('network', 'unreachable', 'Task list request is unreachable');
    }

    let body: unknown;
    try {
      body = await response.json();
    } catch {
      return taskListInvalidResponse();
    }

    const backendError = parseBackendError(body);
    if (backendError) return { ok: false, error: backendError };

    if (response.status !== 200) return taskListInvalidResponse();
    const tasks = parseTaskList(body);
    return tasks ? ok(tasks) : taskListInvalidResponse();
  }

  reviewPush(nodeId: string): Promise<Result<PushReview>> {
    return draftRequest(nodeId, '/push/review', 'GET', (v): v is PushReview =>
      isObject(v) && v.node_id === nodeId && typeof v.core_type === 'string' && typeof v.target_version === 'string' &&
      typeof v.digest === 'string' && /^[0-9a-f]{64}$/.test(v.digest) && isObject(v.json));
  }

  async pushNodeConfig(nodeId: string, digest?: string): Promise<Result<TaskRecord>> {
    let response: Response;
    try {
      response = await fetch(`/api/v1/nodes/${encodeURIComponent(nodeId)}/push${digest === undefined ? '' : '/confirm'}`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: digest === undefined ? '{}' : JSON.stringify({ digest }),
      });
    } catch {
      return err('network', 'unreachable', 'Push response is unreachable; application result is unknown');
    }

    let body: unknown;
    try {
      body = await response.json();
    } catch {
      return err('fetch', 'invalid_response', 'Push response is invalid; application result is unknown');
    }

    const backendError = parseBackendError(body);
    if (backendError) return { ok: false, error: backendError };

    const task = response.status === 202 && isObject(body) && body.ok === true &&
      isNonEmptyString(body.request_id) ? parseTaskRecord(body.data) : null;
    return task && task.status === 'queued' && (digest === undefined || (task.node_id === nodeId && task.kind === 'node.push'))
      ? ok(task)
      : err('fetch', 'invalid_response', 'Push response is invalid; application result is unknown');
  }

  async getTaskRecord(taskId: string): Promise<Result<TaskRecord>> {
    let response: Response;
    try {
      response = await fetch(`/api/v1/tasks/${encodeURIComponent(taskId)}`, { method: 'GET' });
    } catch {
      return err('network', 'unreachable', 'Task request is unreachable');
    }

    let body: unknown;
    try {
      body = await response.json();
    } catch {
      return err('fetch', 'invalid_response', 'Task response is invalid');
    }

    const backendError = parseBackendError(body);
    if (backendError) return { ok: false, error: backendError };

    const task = response.status === 200 && isObject(body) && body.ok === true &&
      isNonEmptyString(body.request_id) ? parseTaskRecord(body.data) : null;
    return task && task.id === taskId
      ? ok(task)
      : err('fetch', 'invalid_response', 'Task response is invalid');
  }

  listRevisions(nodeId: string): Promise<Result<RevisionSummary[]>> {
    return draftRequest(nodeId, '/revisions', 'GET', (value): value is RevisionSummary[] =>
      Array.isArray(value) && value.every((entry) => isObject(entry) &&
        typeof entry.revision_id === 'string' && entry.node_id === nodeId &&
        (typeof entry.draft_version === 'number' || isLosslessNumber(entry.draft_version)) && isTimestamp(entry.created_at)));
  }

  restoreDraft(nodeId: string, revisionId: string): Promise<Result<NodeDraft>> {
    return draftRequest(nodeId, '/draft/restore', 'POST', isNodeDraft, { revision_id: revisionId });
  }

  copyOutbound(sourceNodeId: string, outboundId: string, input: CopyOutboundInput): Promise<Result<CopyOutboundResult>> {
    return draftRequest(sourceNodeId, `/outbounds/${encodeURIComponent(outboundId)}/copy`, 'POST',
      (value): value is CopyOutboundResult => isObject(value) && isNodeDraft(value.draft) &&
        value.draft.node_id === input.target_node_id && isNonEmptyString(value.outbound_id), input);
  }

  copyInbound(sourceNodeId: string, inboundId: string, input: CopyInboundInput): Promise<Result<CopyInboundResult>> {
    return draftRequest(sourceNodeId, `/inbounds/${encodeURIComponent(inboundId)}/copy`, 'POST',
      (value): value is CopyInboundResult => isObject(value) && isNodeDraft(value.draft) &&
        value.draft.node_id === input.target_node_id && isNonEmptyString(value.inbound_id) &&
        Array.isArray(value.bindings) && value.bindings.every((binding) =>
          isNodeClientBinding(binding) && binding.node_id === input.target_node_id), input);
  }

  importNodeDraft(nodeId: string, file: File, signal?: AbortSignal, format?: DraftImportFormat): Promise<Result<NodeDraft>> {
    return draftRequest(nodeId, '/draft/import', 'POST', (value): value is NodeDraft => isNodeDraft(value) && value.node_id === nodeId, file, signal, format);
  }

  getDraft(nodeId: string): Promise<Result<DraftView>> {
    return draftRequest(nodeId, '/draft', 'GET', isDraftView);
  }

  patchDraft(nodeId: string, patch: DraftPatch): Promise<Result<NodeDraft>> {
    return draftRequest(nodeId, '/draft', 'PATCH', isNodeDraft, patch);
  }

  validateDraft(nodeId: string): Promise<Result<DraftValidation>> {
    return draftRequest(nodeId, '/draft/validate', 'POST', isDraftValidation);
  }

  compileDraft(nodeId: string): Promise<Result<DraftCompilation>> {
    return draftRequest(nodeId, '/draft/compile', 'POST', isDraftCompilation);
  }

  diffDraft(nodeId: string): Promise<Result<DraftDiff>> {
    return draftRequest(nodeId, '/draft/diff', 'GET', (value): value is DraftDiff => isDraftDiff(value, nodeId));
  }

  async resetClientTraffic(clientId: string): Promise<Result<TaskRecord>> {
    let response: Response;
    try {
      response = await fetch(`/api/v1/clients/${encodeURIComponent(clientId)}/traffic/reset`, { method: 'POST' });
    } catch { return err('network', 'unreachable', 'Reset response lost; acceptance and commit are unknown.'); }
    let body: unknown;
    try { body = parse(await response.text()); }
    catch { return err('fetch', 'invalid_response', 'Reset response is invalid; acceptance and commit are unknown.'); }
    const backendError = parseBackendError(body);
    if (backendError) return { ok: false, error: backendError };
    // The Task progress is an ordinary integer; leave its opaque payload lossless.
    if (isObject(body) && isObject(body.data) && isLosslessNumber(body.data.progress)) body.data.progress = Number(String(body.data.progress));
    const task = response.status === 202 && isObject(body) && body.ok === true && isNonEmptyString(body.request_id)
      ? parseTaskRecord(body.data) : null;
    const result = task ? clientResetResult(task, clientId) : null;
    return task && task.status === 'queued' && result?.outcome === 'queued' && result.reset_committed === null && result.usage_present === null && result.sync === null
      ? ok(task) : err('fetch', 'invalid_response', 'Reset response is invalid; acceptance and commit are unknown.');
  }

  async getClientSync(clientId: string): Promise<Result<ClientSync>> {
    let response: Response;
    try { response = await fetch(`/api/v1/clients/${encodeURIComponent(clientId)}/traffic/sync`, {method: 'GET', cache: 'no-store'}); }
    catch { return err('network','unreachable','Client B synchronization is unavailable'); }
    let body: unknown;
    try { body = parse(await response.text()); } catch { return err('fetch','invalid_response','Client B synchronization response is invalid'); }
    const backendError = parseBackendError(body);
    if (backendError) return {ok: false, error: backendError};
    return response.status === 200 && isObject(body) && body.ok === true && isNonEmptyString(body.request_id) && isClientSync(body.data,clientId)
      ? ok(body.data) : err('fetch','invalid_response','Client B synchronization response is invalid');
  }

  async getClientCycle(clientId: string): Promise<Result<ClientCycle>> {
    let response: Response;
    try { response = await fetch(`/api/v1/clients/${encodeURIComponent(clientId)}/traffic/cycle`, {method: 'GET', cache: 'no-store'}); }
    catch { return err('network','unreachable','Client B cycle is unavailable'); }
    let body: unknown;
    try { body = parse(await response.text()); } catch { return err('fetch','invalid_response','Client B cycle response is invalid'); }
    const backendError = parseBackendError(body);
    if (backendError) return {ok: false, error: backendError};
    return response.status === 200 && isObject(body) && body.ok === true && isNonEmptyString(body.request_id) && isClientCycle(body.data,clientId)
      ? ok(body.data) : err('fetch','invalid_response','Client B cycle response is invalid');
  }

  async getClientObservation(clientId: string): Promise<Result<ClientObservation>> {
    let response: Response;
    try { response = await fetch(`/api/v1/clients/${encodeURIComponent(clientId)}/observation`, { method: 'GET', cache: 'no-store' }); }
    catch { return err('network', 'unreachable', 'Client B observation is unavailable'); }
    let body: unknown;
    try { body = JSON.parse(await response.text()); }
    catch { return err('fetch', 'invalid_response', 'Client B observation response is invalid'); }
    const backendError = parseBackendError(body);
    if (backendError) return { ok: false, error: backendError };
    return response.status === 200 && isObject(body) && body.ok === true && isNonEmptyString(body.request_id) && isClientObservation(body.data, clientId)
      ? ok(body.data) : err('fetch', 'invalid_response', 'Client B observation response is invalid');
  }

  getClientTraffic(clientId: string): Promise<Result<ClientTraffic>> {
    return clientTrafficRequest(clientId);
  }
  async getNodeTraffic(nodeId: string): Promise<Result<NodeTraffic>> {
    let response: Response;
    try { response = await fetch(`/api/v1/nodes/${encodeURIComponent(nodeId)}/traffic`, { method: 'GET' }); }
    catch { return err('network', 'unreachable', 'Node traffic observation is unavailable'); }
    let body: unknown;
    try { body = parse(await response.text()); }
    catch { return err('fetch', 'invalid_response', 'Node traffic observation is invalid'); }
    const backendError = parseBackendError(body);
    if (backendError) return { ok: false, error: backendError };
    return response.status === 200 && isObject(body) && body.ok === true && isNonEmptyString(body.request_id) &&
      isNodeTraffic(body.data) && body.data.node_id === nodeId ? ok(body.data) : err('fetch', 'invalid_response', 'Node traffic observation is invalid');
  }
  async resetNodeTraffic(nodeId: string): Promise<Result<TaskRecord>> {
    let response: Response;
    try { response = await fetch(`/api/v1/nodes/${encodeURIComponent(nodeId)}/traffic/reset`, { method: 'POST' }); }
    catch { return err('network', 'unreachable', 'Reset response lost; acceptance and commit are unknown.'); }
    let body: unknown;
    try { body = parse(await response.text()); }
    catch { return err('fetch', 'invalid_response', 'Reset response is invalid; acceptance and commit are unknown.'); }
    const backendError = parseBackendError(body);
    if (backendError) return { ok: false, error: backendError };
    if (isObject(body) && isObject(body.data) && isLosslessNumber(body.data.progress)) body.data.progress = Number(String(body.data.progress));
    const task = response.status === 202 && isObject(body) && body.ok === true && isNonEmptyString(body.request_id) ? parseTaskRecord(body.data) : null;
    const result = task ? nodeResetResult(task, nodeId) : null;
    return task && task.status === 'queued' && result?.outcome === 'queued' && result.received === null ? ok(task) :
      err('fetch', 'invalid_response', 'Reset response is invalid; acceptance and commit are unknown.');
  }
  listClients(): Promise<Result<GlobalClient[]>> {
    return clientRequest('/api/v1/clients', (value): value is GlobalClient[] => Array.isArray(value) && value.every(isGlobalClient));
  }
  createClient(input: CreateClientInput): Promise<Result<GlobalClient>> {
    const { id, name, email, vless_uuid, hy2_auth, xray_user_stat_identity } = input;
    return clientRequest('/api/v1/clients', isGlobalClient, { id, name, email, vless_uuid, hy2_auth, xray_user_stat_identity });
  }
  getClient(clientId: string): Promise<Result<GlobalClient>> {
    return clientRequest(`/api/v1/clients/${encodeURIComponent(clientId)}`,
      (value): value is GlobalClient => isGlobalClient(value) && value.id === clientId);
  }
  updateClient(clientId: string, patch: ClientPatch): Promise<Result<ClientUpdate>> {
    const { name, email, vless_uuid, hy2_auth } = patch;
    return clientRequest(`/api/v1/clients/${encodeURIComponent(clientId)}`,
      (value): value is ClientUpdate => isObject(value) && isGlobalClient(value.client) && value.client.id === clientId &&
        Array.isArray(value.affected_node_ids) && value.affected_node_ids.every((id) => typeof id === 'string'),
      { name, email, vless_uuid, hy2_auth }, 'PATCH');
  }
  deleteClient(clientId: string): Promise<Result<ClientDeleteReport>> {
    return clientRequest(`/api/v1/clients/${encodeURIComponent(clientId)}`,
      (value): value is ClientDeleteReport => isObject(value) && Object.keys(value).length === 2 && value.client_id === clientId &&
        Array.isArray(value.affected_node_ids) && value.affected_node_ids.every((id) => typeof id === 'string'),
      undefined, 'DELETE');
  }
  unassignClient(clientId: string, nodeId: string): Promise<Result<ClientDeleteReport>> {
    return clientRequest(`/api/v1/clients/${encodeURIComponent(clientId)}/bindings/${encodeURIComponent(nodeId)}`,
      (value): value is ClientDeleteReport => isObject(value) && Object.keys(value).length === 2 && value.client_id === clientId &&
        Array.isArray(value.affected_node_ids) && value.affected_node_ids.length === 1 && value.affected_node_ids[0] === nodeId,
      undefined, 'DELETE');
  }
  updateNodeClientBinding(nodeId: string, clientId: string, patch: NodeClientBindingPatch): Promise<Result<NodeClientBinding>> {
    const { inbound_ids, enabled } = patch;
    return clientRequest(`/api/v1/nodes/${encodeURIComponent(nodeId)}/clients/${encodeURIComponent(clientId)}`,
      (value): value is NodeClientBinding => isNodeClientBinding(value) && value.node_id === nodeId && value.client_id === clientId,
      { inbound_ids, enabled }, 'PATCH');
  }
  assignClient(clientId: string, input: AssignClientInput): Promise<Result<NodeClientBinding>> {
    const { node_id, inbound_ids, enabled } = input;
    return clientRequest(`/api/v1/clients/${encodeURIComponent(clientId)}/assign`,
      (value): value is NodeClientBinding => isNodeClientBinding(value) && value.client_id === clientId && value.node_id === node_id,
      { node_id, inbound_ids, enabled });
  }

  getNode(id: string): Promise<Result<NodeDetail>> {
    return unavailableApiClient.getNode(id);
  }

  getXrayConfig(nodeId: string): Promise<Result<XrayConfigSnapshot>> {
    return unavailableApiClient.getXrayConfig(nodeId);
  }

  listTasks(): Promise<Result<Task[]>> {
    return unavailableApiClient.listTasks();
  }

  getTask(id: string): Promise<Result<Task>> {
    return unavailableApiClient.getTask(id);
  }

  watchTask(id: string, observer: TaskObserver): () => void {
    return unavailableApiClient.watchTask(id, observer);
  }
}

export const restApiClient: ApiClient = new RestApiClient();

function isQuota(value: unknown): boolean {
  const raw = isLosslessNumber(value) ? value.value : typeof value === 'number' && Number.isSafeInteger(value) ? String(value) : '';
  return /^\d+$/.test(raw) && BigInt(raw) <= 9223372036854775807n;
}
function isFixedReset(value: unknown): boolean {
 if (!isObject(value) || !isTimestamp(value.first_reset_at) || !/(?:Z|\+00:00)$/.test(value.first_reset_at)) return false;
 if (['daily', 'weekly', 'monthly'].includes(String(value.kind))) return Object.keys(value).length === 2 && Object.hasOwn(value, 'kind') && Object.hasOwn(value, 'first_reset_at');
 return Object.keys(value).length === 3 && value.kind === 'fixed' && (isQuota(value.interval_seconds) || typeof value.interval_seconds === 'string' && /^[1-9]\d*$/.test(value.interval_seconds) && BigInt(value.interval_seconds) <= 9223372036854775807n) && BigInt(String(value.interval_seconds)) > 0n;
}
function isNodeQuota(value: unknown): value is NodeQuotaPolicy {
  return isObject(value) && isNonEmptyString(value.node_id) && isQuota(value.quota_bytes) &&
    ['sum_in_out', 'max_in_out', 'outbound_only'].includes(String(value.node_usage_mode)) && (value.reset_policy === undefined || value.reset_policy === null || isFixedReset(value.reset_policy));
}
function isClientTraffic(value: unknown): value is ClientTrafficPolicy {
  return isObject(value) && isNonEmptyString(value.client_id) && isQuota(value.quota_bytes) &&
    typeof value.enabled === 'boolean' && (value.expires_at === null || isTimestamp(value.expires_at)) && (value.reset_policy === null || isClientFixedReset(value.reset_policy));
}
function isTrafficCoreType(value: unknown): value is 'xray' | 'sing-box' {
  return value === 'xray' || value === 'sing-box';
}
function isPolicyEnforcement(value: unknown): boolean {
  return value === null || isObject(value) && ['node_id', 'revision_id', 'core_type', 'core_boot_id'].every((k) => typeof value[k] === 'string') &&
    ['complete', 'core_rebuilt', 'config_replaced'].every((k) => typeof value[k] === 'boolean') && Array.isArray(value.actions) && Array.isArray(value.recorded);
}
function isPolicyNode(value: unknown): boolean {
  if (!isObject(value) || !isNonEmptyString(value.node_id) || value.transport_error !== undefined && typeof value.transport_error !== 'string') return false;
  const r = value.received;
  return r === null || isObject(r) && r.node_id === value.node_id && typeof r.policy_id === 'string' && typeof r.saved === 'boolean' &&
    ['applicable', 'not_applicable', 'unknown'].includes(String(r.applicability)) &&
    ['complete', 'not_applicable', 'unavailable', 'partial', 'error'].includes(String(r.execution)) && typeof r.failure_phase === 'string' &&
    isPolicyEnforcement(r.enforcement) && (r.recovery === null || isObject(r.recovery) && typeof r.recovery.restored === 'boolean' && typeof r.recovery.failure_phase === 'string' && isPolicyEnforcement(r.recovery.enforcement));
}
function isNodeQuotaSave(value: unknown): value is NodeQuotaSave {
  return isObject(value) && value.saved === true && isNodeQuota(value.policy) && isObject(value.sync) &&
    typeof value.sync.policy_id === 'string' && value.sync.node_id === value.policy.node_id && isPolicyNode(value.sync);
}
function isClientTrafficSave(value: unknown): value is ClientTrafficSave {
  return isObject(value) && value.saved === true && isClientTraffic(value.policy) && isObject(value.sync) &&
    value.sync.client_id === value.policy.client_id && typeof value.sync.policy_id === 'string' && Array.isArray(value.sync.nodes) && value.sync.nodes.every(isPolicyNode);
}
async function policyRequest<T>(kind: 'nodes' | 'clients', id: string, accepts: (value: unknown) => value is T, patch?: NodeQuotaPatch | ClientTrafficPatch): Promise<Result<T>> {
  let response: Response;
  try {
    response = await fetch(`/api/v1/${kind}/${encodeURIComponent(id)}/traffic-policy`, patch === undefined ? { method: 'GET' } : {
      method: 'PATCH', headers: { 'Content-Type': 'application/json' }, body: stringify(patch),
    });
  } catch { return err('network', 'unreachable', 'Policy response lost; central save and node execution are unknown. Reload central policy before retrying.'); }
  let body: unknown;
  try { body = parse(await response.text()); } catch { return err('fetch', 'invalid_response', 'Policy response is invalid; execution is unknown.'); }
  const backendError = parseBackendError(body);
  if (backendError) return { ok: false, error: backendError };
  if (response.status !== 200 || !isObject(body) || body.ok !== true || !isNonEmptyString(body.request_id) || !accepts(body.data)) {
    return err('fetch', 'invalid_response', 'Policy response is invalid; execution is unknown.');
  }
  return ok(body.data);
}

function isCredentialView(value: unknown): value is CredentialView {
  return isObject(value) && Object.keys(value).length === 4 && isNonEmptyString(value.id) && typeof value.name === 'string' &&
    (value.type === 'password' || value.type === 'private_key') && isTimestamp(value.updated_at);
}
function isCreatedNode(value: unknown): value is CreatedNode {
  return isObject(value) && ['ID', 'Alias', 'Host', 'CredentialID'].every((key) => isNonEmptyString(value[key])) &&
    isPort(value.SSHPort) && isTimestamp(value.CreatedAt) && isTimestamp(value.UpdatedAt);
}
function isSSHTestResult(value: unknown): value is SSHTestResult {
  return isObject(value) && ['dns', 'connect', 'auth', 'command'].every((key) => typeof value[key] === 'boolean') &&
    typeof value.uname === 'string' && typeof value.os_release === 'string';
}
export function isEditAuthChecks(value: unknown): value is EditAuthCheck[] {
  return Array.isArray(value) && value.every(item => isObject(item) &&
    (item.source === 'saved' || item.source === 'provided') && (item.method === 'password' || item.method === 'publickey') &&
    typeof item.status === 'string' && ['verified', 'unreachable', 'not_offered', 'rejected', 'additional_auth_required', 'handshake_failed', 'not_required', 'command_failed'].includes(item.status));
}
function isSSHTrust(value: unknown): value is SSHTrust {
  return isObject(value) && (value.endpoint === null || isNonEmptyString(value.endpoint)) &&
    isNonEmptyString(value.algorithm) && isNonEmptyString(value.fingerprint) &&
    typeof value.version === 'string' && /^[1-9][0-9]*$/.test(value.version) && typeof value.confirmed === 'boolean';
}
export function sshTrustChallenge(error: ApiError, nodeId: string): SSHTrustRequired | null {
  const v = error.details;
  if (error.code !== 'CONFLICT' || !isObject(v) || v.type !== 'ssh_trust_confirmation_required' ||
      v.node_id !== nodeId || !isSSHTrust(v.trusted) || !isObject(v.observed) ||
      !['endpoint', 'algorithm', 'fingerprint'].every((key) => isNonEmptyString((v.observed as JsonObject)[key]))) return null;
  return v as unknown as SSHTrustRequired;
}
function isStaticExportResult(v: unknown): v is StaticExportResult {
  if (!isObject(v) || !Array.isArray(v.rows)) return false;
  const nullableString = (x: unknown) => x === null || typeof x === 'string';
  const nullableBoolean = (x: unknown) => x === null || typeof x === 'boolean';
  const rowsValid = v.rows.every(row => {
    if (!isObject(row) || !['node_id', 'inbound_id', 'protocol', 'label'].every(k => typeof row[k] === 'string') ||
        !['exportable', 'blocked', 'unsupported'].includes(String(row.status)) || !nullableString(row.uri) || !Array.isArray(row.reasons) ||
        !row.reasons.every(r => isObject(r) && typeof r.code === 'string' && typeof r.message === 'string' && (r.path === undefined || typeof r.path === 'string'))) return false;
    const s = row.source, i = row.identity, b = row.binding, cb = row.center_b, ca = row.center_a, rt = row.runtime, ep = row.endpoint;
    return (s === null || isObject(s) && ['applied', 'saved_draft'].includes(String(s.kind)) && nullableString(s.revision_id) && isQuota(s.draft_version) && isTimestamp(s.recorded_at) && isTimestamp(s.read_at) && typeof s.unapplied === 'boolean') &&
      isObject(i) && nullableBoolean(i.changed_since_source) && isTimestamp(i.read_at) &&
      isObject(b) && ['present', 'enabled', 'selected'].every(k => typeof b[k] === 'boolean') && isTimestamp(b.read_at) &&
      isObject(cb) && nullableBoolean(cb.eligible) && typeof cb.reason === 'string' && nullableString(cb.expires_at) && isTimestamp(cb.read_at) &&
      (ca === null || isObject(ca) && isQuota(ca.quota_bytes) && typeof ca.usage_mode === 'string' && isTimestamp(ca.read_at)) &&
      isObject(ep) && typeof ep.advertised_host === 'string' && isQuota(ep.advertised_port) && nullableString(ep.listen) && (ep.listen_port === null || isQuota(ep.listen_port)) &&
      isObject(rt) && ['unknown', 'observed_allow', 'observed_block', 'source_mismatch', 'unapplied'].includes(String(rt.state)) &&
      ['revision_id', 'core_type', 'core_version', 'observed_at'].every(k => nullableString(rt[k])) && isTimestamp(rt.read_at) &&
      (rt.node_a === null || isObject(rt.node_a) && isQuota(rt.node_a.quota_bytes) && isQuota(rt.node_a.cycle_usage) && typeof rt.node_a.usage_mode === 'string' && typeof rt.node_a.allowed === 'boolean') &&
      (rt.client_b === null || isObject(rt.client_b) && typeof rt.client_b.eligible === 'boolean' && typeof rt.client_b.reason === 'string' && nullableString(rt.client_b.expires_at)) &&
      (rt.decision === null || isObject(rt.decision) && typeof rt.decision.inbound_allowed === 'boolean' && typeof rt.decision.client_allowed === 'boolean' && typeof rt.decision.reason === 'string');
  });
  return rowsValid && (v.artifact === null || isObject(v.artifact) && typeof v.artifact.content === 'string' && ((v.artifact.filename === 'xui-links.txt' || v.artifact.filename === 'xui-subscription-base64.txt') && v.artifact.media_type === 'text/plain; charset=utf-8' || v.artifact.filename === 'xui-xray-client.json' && v.artifact.media_type === 'application/json'));
}
function isAllClientsExportResult(v: unknown): v is AllClientsExportResult {
  if (!isObject(v) || !Array.isArray(v.clients) || !v.clients.every(c => isObject(c) && typeof c.client_id === 'string' && (c.entry_name === null || typeof c.entry_name === 'string') && isStaticExportResult(c.result))) return false;
  return v.artifact === null || isObject(v.artifact) && v.artifact.filename === 'xui-all-clients.zip' && v.artifact.media_type === 'application/zip' && v.artifact.encoding === 'base64' && typeof v.artifact.content === 'string';
}
async function staticExportRequest<T>(input: StaticExportRequest | AllClientsExportRequest, accepts: (v: unknown) => v is T, path = '/api/v1/subscriptions/export'): Promise<Result<T>> {
  let response: Response;
  try { response = await fetch(path, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(input) }); }
  catch { return err('network', 'unreachable', 'Static export response is unreachable'); }
  let body: unknown;
  try { body = parse(await response.text()); }
  catch { return err('fetch', 'invalid_response', 'Static export response is invalid'); }
  const backendError = parseBackendError(body);
  if (backendError) return { ok: false, error: backendError };
  if (response.status !== 200 || !isObject(body) || body.ok !== true || !isNonEmptyString(body.request_id) || !accepts(body.data)) return err('fetch', 'invalid_response', 'Static export response is invalid');
  return ok(body.data);
}

async function onboardingRequest<T>(path: string, method: 'GET' | 'POST' | 'PATCH' | 'PUT' | 'DELETE', accepts: (v: unknown) => v is T, input?: unknown, status = 200, signal?: AbortSignal, subject = 'Node management', redirect?: RequestRedirect): Promise<Result<T>> {
  let response: Response;
  try { response = await fetch(path, { method, ...(redirect ? { redirect } : {}), ...(signal ? { signal } : {}), ...(input === undefined ? {} : { headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(input) }) }); }
  catch { return err('network', 'unreachable', `${subject} response is unreachable; operation result is unknown`); }
  let body: unknown;
  try { body = await response.json(); }
  catch { return err('fetch', 'invalid_response', `${subject} response is invalid; operation result is unknown`); }
  const backendError = parseBackendError(body);
  if (backendError) return { ok: false, error: backendError };
  if (response.status !== status || !isObject(body) || body.ok !== true || !isNonEmptyString(body.request_id) || !accepts(body.data))
    return err('fetch', 'invalid_response', `${subject} response is invalid; operation result is unknown`);
  return ok(body.data);
}

function isClientLedger(value: unknown): value is ClientTraffic {
  if (!isObject(value) || typeof value.client_id !== 'string' || !Array.isArray(value.watermarks)) return false;
  const utcTime = (v: unknown) => isTimestamp(v) && v.endsWith('Z');
  const u = value.usage;
  if (u !== null && (!isObject(u) || !['lifetime_uplink', 'lifetime_downlink', 'cycle_uplink', 'cycle_downlink'].every((k) => isQuota(u[k])) || !utcTime(u.received_at))) return false;
  return value.watermarks.every((w) => isObject(w) && typeof w.node_id === 'string' && w.node_id !== '' &&
    isQuota(w.uplink_high_watermark) && isQuota(w.downlink_high_watermark) && typeof w.source === 'string' && w.source !== '' &&
    utcTime(w.source_updated_at) && utcTime(w.received_at));
}

async function clientTrafficRequest(clientId: string): Promise<Result<ClientTraffic>> {
  let response: Response;
  try {
    response = await fetch(`/api/v1/clients/${encodeURIComponent(clientId)}/traffic`, { method: 'GET' });
  } catch { return err('network', 'unreachable', 'Client ledger request is unreachable'); }
  let body: unknown;
  try { body = parse(await response.text()); }
  catch { return err('fetch', 'invalid_response', 'Client ledger response is invalid'); }
  const backendError = parseBackendError(body);
  if (backendError) return { ok: false, error: backendError };
  if (response.status !== 200 || !isObject(body) || body.ok !== true || !isNonEmptyString(body.request_id) ||
      !isClientLedger(body.data) || body.data.client_id !== clientId) {
    return err('fetch', 'invalid_response', 'Client ledger response is invalid');
  }
  return ok(body.data);
}


// Only this domain associates and interprets reset payloads. Generic Tasks stay opaque.
export function clientResetResult(task: TaskRecord, clientId: string): ClientResetResult | null {
  const v = task.payload;
  if (task.kind !== 'client.traffic.reset' || task.node_id !== null || !isObject(v) || v.client_id !== clientId ||
      Object.keys(v).some((key) => !['client_id', 'outcome', 'reset_committed', 'usage_present', 'sync', 'error_code'].includes(key)) ||
      !['queued', 'resetting', 'synchronizing', 'completed', 'reset_failed', 'sync_failed', 'cancelled', 'unknown'].includes(String(v.outcome)) ||
      v.reset_committed !== null && typeof v.reset_committed !== 'boolean' ||
      v.usage_present !== null && typeof v.usage_present !== 'boolean' ||
      v.error_code !== undefined && typeof v.error_code !== 'string') return null;
  if (v.sync !== null) {
    const sync = v.sync;
    if (!isObject(sync) || sync.client_id !== clientId || typeof sync.policy_id !== 'string' ||
        sync.failure_phase !== undefined && typeof sync.failure_phase !== 'string' || !Array.isArray(sync.nodes) ||
        !sync.nodes.every((node) => isPolicyNode(node) && isObject(node) && (node.received === null ||
          isObject(node.received) && node.received.client_id === clientId && node.received.policy_id === sync.policy_id))) return null;
  }
  return v as unknown as ClientResetResult;
}

function isNodeTraffic(v: unknown): v is NodeTraffic {
  if (!isObject(v) || !isNonEmptyString(v.node_id) || v.source !== 'persisted_node_counters' || !isTimestamp(v.read_at)) return false;
  const node = v.node;
  if (node !== null && (!isObject(node) || !['inbound_total', 'outbound_total', 'cycle_usage'].every((k) => isQuota(node[k])) || !isTimestamp(node.updated_at))) return false;
  return ['clients', 'inbounds', 'outbounds'].every((k) => Array.isArray(v[k]) && (v[k] as unknown[]).every((r) =>
    isObject(r) && isNonEmptyString(r.scope_id) && ['uplink_total', 'downlink_total', 'cycle_usage'].every((lane) => isQuota(r[lane])) && isTimestamp(r.updated_at)));
}
function isNodeResetReceipt(v: unknown, nodeId: string): v is NodeResetReceipt {
  if (!isObject(v) || Object.keys(v).length !== 8 || v.node_id !== nodeId || v.reset_committed !== null && typeof v.reset_committed !== 'boolean' ||
      !['not_started', 'complete', 'unavailable', 'partial', 'error'].includes(String(v.execution)) || typeof v.failure_phase !== 'string' || !isPolicyEnforcement(v.enforcement)) return false;
  if (v.reset_committed === true) {
    if (!isTimestamp(v.reset_epoch) || !v.reset_epoch.endsWith('Z') || !isQuota(v.node_cycle_usage) || BigInt(String(v.node_cycle_usage)) !== 0n) return false;
  } else if (v.reset_epoch !== null || v.node_cycle_usage !== null || v.enforcement !== null || v.recovery !== null) return false;
  const matches = (r: unknown) => r === null || isObject(r) && isPolicyEnforcement(r) && r.node_id === nodeId && isTrafficCoreType(r.core_type) && isNonEmptyString(r.revision_id) && (r.complete !== true || isNonEmptyString(r.core_boot_id));
  if (!matches(v.enforcement)) return false;
  if (v.recovery !== null && (!isObject(v.recovery) || typeof v.recovery.restored !== 'boolean' || typeof v.recovery.failure_phase !== 'string' || !matches(v.recovery.enforcement) ||
      v.recovery.restored && (!isObject(v.recovery.enforcement) || v.recovery.enforcement.complete !== true || v.recovery.failure_phase !== ''))) return false;
  if (v.execution === 'not_started' && v.reset_committed !== false || v.execution === 'complete' && (v.reset_committed !== true || !isObject(v.enforcement) || v.enforcement.complete !== true || v.failure_phase !== '') ||
      v.execution === 'unavailable' && (v.reset_committed !== true || v.enforcement !== null || v.recovery !== null) ||
      v.execution === 'partial' && (v.reset_committed !== true || v.enforcement === null && v.recovery === null)) return false;
  return v.execution === 'complete' || v.failure_phase !== '';
}
// Interpretation is limited to this Task kind and its original Node target.
export function nodeResetResult(task: TaskRecord, nodeId: string): NodeResetResult | null {
  const v = task.payload;
  if (task.kind !== 'node.traffic.reset' || task.node_id !== nodeId || !isObject(v) || v.node_id !== nodeId ||
      Object.keys(v).some((k) => !['node_id', 'outcome', 'received', 'transport_error'].includes(k)) ||
      !['queued', 'resetting', 'completed', 'reset_failed', 'enforcement_failed', 'cancelled', 'unknown'].includes(String(v.outcome)) ||
      v.transport_error !== undefined && !['traffic.reset_protocol_failed', 'traffic.reset_transport_failed'].includes(String(v.transport_error)) ||
      v.received !== null && !isNodeResetReceipt(v.received, nodeId)) return null;
  if (v.outcome === 'completed' && (!isObject(v.received) || v.received.execution !== 'complete' || v.transport_error !== undefined)) return null;
  return v as unknown as NodeResetResult;
}

function isTemplateView(v: unknown): v is TemplateView {
 if (isObject(v) && v.type === 'node') {
  const s = v.source, c = v.counts;
  return Object.keys(v).length === 10 && !('protocol' in v) && !('references' in v) && !('document' in v) && !('payload' in v) &&
   typeof v.id === 'string' && typeof v.name === 'string' && v.schema_version === 'xui-node-template/v1' && isQuota(v.version) && isTimestamp(v.created_at) && isTimestamp(v.updated_at) &&
   isObject(s) && Object.keys(s).length === 3 && typeof s.node_id === 'string' && isQuota(s.draft_version) && isTimestamp(s.saved_at) &&
   isObject(c) && Object.keys(c).length === 2 && isQuota(c.inbounds) && isQuota(c.outbounds) &&
   Array.isArray(v.environment) && v.environment.every(x => isObject(x) && Object.keys(x).length === 2 && typeof x.name === 'string' && typeof x.value === 'string');
 }
 if (!isObject(v) || Object.keys(v).length !== 11 || typeof v.id !== 'string' || typeof v.name !== 'string' || !isQuota(v.version) || !isTimestamp(v.created_at) || !isTimestamp(v.updated_at)) return false;
 const s = v.source, r = v.references;
 if (!isObject(s) || Object.keys(s).length !== 4 || typeof s.node_id !== 'string' || !isQuota(s.draft_version) || !isTimestamp(s.saved_at) || !isObject(r) || typeof r.dialer_proxy_required !== 'boolean' || !Array.isArray(v.environment) || !v.environment.every(x => isObject(x) && typeof x.name === 'string' && typeof x.value === 'string')) return false;
 if (v.type === 'outbound') return v.schema_version === 'xui-outbound-template/v1' && ['freedom', 'blackhole', 'socks', 'http', 'hysteria2', 'wireguard', 'vless'].includes(String(v.protocol)) && typeof s.outbound_id === 'string' && !('inbound_id' in s) && Object.keys(r).length === 3 && typeof r.dependency_required === 'boolean' && typeof r.download_dialer_proxy_required === 'boolean';
 return v.type === 'inbound' && v.schema_version === 'xui-inbound-template/v1' && ['vless', 'hysteria2'].includes(String(v.protocol)) && typeof s.inbound_id === 'string' && !('outbound_id' in s) && Object.keys(r).length === 1 && !('dependency_required' in r);
}
async function templateRequest<T>(path: string, method: 'GET' | 'POST' | 'PATCH' | 'PUT' | 'DELETE', accepts: (v: unknown) => v is T, input?: TemplateInput | TemplateInstantiateInput | CloneNodeInput): Promise<Result<T>> {
 let response: Response;
 try { response = await fetch(path, { method, ...(input === undefined ? {} : { headers: { 'Content-Type': 'application/json' }, body: stringify(input) }) }); }
 catch { return err('network', 'unreachable', 'Template response is unreachable; operation result is unknown'); }
 let body: unknown;
 try { body = parse(await response.text()); } catch { return err('fetch', 'invalid_response', 'Template response is invalid'); }
 const backend = parseBackendError(body); if (backend) return { ok: false, error: backend };
 if (response.status !== 200 || !isObject(body) || body.ok !== true || !isNonEmptyString(body.request_id) || !accepts(body.data)) return err('fetch', 'invalid_response', 'Template response is invalid');
 return ok(body.data);
}

function isClientObservation(value: unknown, id: string): value is ClientObservation {
  const utc = (v: unknown) => isTimestamp(v) && v.endsWith('Z');
  const nullableTime = (v: unknown) => v === null || utc(v);
  const b = (v: unknown) => v === null || isObject(v) && typeof v.eligible === 'boolean' && typeof v.reason === 'string' &&
    (v.eligible ? v.reason === '' : ['disabled', 'expired', 'quota_exhausted'].includes(String(v.reason))) && nullableTime(v.expires_at);
  if (!isObject(value) || value.client_id !== id || !isObject(value.center_b) || !Array.isArray(value.nodes)) return false;
  const center = value.center_b;
  if (!b(center.value) || !utc(center.read_at) || (center.value === null ? center.unknown_reason !== 'client_policy_missing' : center.unknown_reason !== null)) return false;
  const ids = new Set<string>();
  return value.nodes.every(n => {
    if (!isObject(n) || !isNonEmptyString(n.node_id) || ids.has(n.node_id) || typeof n.node_alias !== 'string' || typeof n.binding_enabled !== 'boolean' ||
      !b(n.value) || !nullableTime(n.observed_at) || !nullableTime(n.received_at) || !utc(n.read_at) || typeof n.comparison !== 'string' || !['same', 'different', 'unknown'].includes(n.comparison)) return false;
    ids.add(n.node_id);
    if (n.value === null) {
      if (typeof n.unknown_reason !== 'string' || !['observation_missing', 'confirmation_missing', 'confirmation_unavailable', 'no_live_window', 'window_invalid', 'limits_unconfirmed', 'client_missing'].includes(String(n.unknown_reason))) return false;
    } else if (n.unknown_reason !== null || n.observed_at === null || n.received_at === null) return false;
    return (n.value === null || center.value === null) ? n.comparison === 'unknown' : n.comparison !== 'unknown';
  });
}

function isClientFixedReset(v: unknown): boolean {
 if (!isObject(v) || !isTimestamp(v.first_reset_at) || !/(?:Z|\+00:00)$/.test(v.first_reset_at)) return false;
 if (['daily', 'weekly', 'monthly'].includes(String(v.kind))) return Object.keys(v).length === 2 && Object.hasOwn(v, 'kind') && Object.hasOwn(v, 'first_reset_at');
 return Object.keys(v).length === 3 && v.kind === 'fixed' && isQuota(v.interval_seconds) && BigInt(String(v.interval_seconds)) > 0n;
}
function isClientCycle(v: unknown, id: string): v is ClientCycle {
 const time = (t: unknown) => isTimestamp(t) && t.endsWith('Z');
 const nullableTime = (t: unknown) => t === null || time(t);
 const plan = (p: unknown) => typeof p === 'string' && /^[a-f0-9]{64}$/.test(p);
 const exact = (o: unknown, fields: string[]) => isObject(o) && Object.keys(o).length === fields.length && fields.every(k => Object.hasOwn(o,k));
 if (!exact(v,['client_id','reset_policy','plan_id','recent_plan_id','next_reset_at','last_reset_at','last_committed_at','last_cycle','last_failure','read_at']) || !isObject(v) || v.client_id !== id || !time(v.read_at) ||
   !(v.reset_policy === null || isClientFixedReset(v.reset_policy)) || !(v.plan_id === null || plan(v.plan_id)) || !(v.recent_plan_id === null || plan(v.recent_plan_id)) ||
   !['next_reset_at','last_reset_at','last_committed_at'].every(k => nullableTime(v[k])) ||
   (v.reset_policy === null ? v.plan_id !== null || v.next_reset_at !== null : v.plan_id === null || v.plan_id !== v.recent_plan_id || v.next_reset_at === null) ||
   ((v.last_reset_at === null) !== (v.last_committed_at === null))) return false;
 const c=v.last_cycle;
 if (c !== null) {
  if (!exact(c,['client_id','plan_id','reset_at','committed_at','usage_present','sync','sync_recorded_at','sync_error']) || !isObject(c) || c.client_id !== id || !plan(c.plan_id) || !time(c.reset_at) || !time(c.committed_at) || typeof c.usage_present !== 'boolean' || !nullableTime(c.sync_recorded_at)) return false;
  if (c.sync === null) { if (c.sync_recorded_at !== null || c.sync_error !== null) return false; }
  else {
   const s=c.sync;
   if (!isObject(s) || s.client_id !== id || typeof s.policy_id !== 'string' || s.failure_phase !== undefined && !['eligibility','bindings','synchronize'].includes(String(s.failure_phase)) || !Array.isArray(s.nodes) || c.sync_recorded_at === null ||
    !s.nodes.every(n => isPolicyNode(n) && isObject(n) && (n.received === null || isObject(n.received) && n.received.client_id === id && n.received.policy_id === s.policy_id &&
     [n.received.enforcement, isObject(n.received.recovery) ? n.received.recovery.enforcement : null].every(e => e === null || isObject(e) && e.node_id === n.node_id && isTrafficCoreType(e.core_type) && isNonEmptyString(e.revision_id)) &&
     ['','owner','save','source','unavailable','collection','pairing','evaluate','enforcement','recovery'].includes(String(n.received.failure_phase)) &&
     (n.received.recovery === null || isObject(n.received.recovery) && ['','input','source','evaluate','install','enforcement'].includes(String(n.received.recovery.failure_phase)))))) return false;
   if (!(c.sync_error === null || exact(c.sync_error,['code','message']) && isObject(c.sync_error) && c.sync_error.code === 'traffic.client_cycle_sync_failed' && c.sync_error.message === 'client cycle synchronization failed')) return false;
  }
 }
 const f=v.last_failure;
 if (f !== null && (!exact(f,['client_id','plan_id','reset_at','attempted_at','reset_committed','phase','code']) || !isObject(f) || f.client_id !== id || !plan(f.plan_id) || !time(f.reset_at) || !time(f.attempted_at) || !(f.reset_committed === null || typeof f.reset_committed === 'boolean') ||
  !['reset','sync','receipt'].includes(String(f.phase)) || f.code !== `traffic.client_cycle_${f.phase === 'reset' ? 'reset' : f.phase}_failed`)) return false;
 return true;
}

function isNodeTrafficHistory(value: unknown, id: string): value is NodeTrafficHistory {
 const utc = (v: unknown) => isTimestamp(v) && v.endsWith('Z');
 const integer = (v: unknown) => typeof v === 'string' && /^-?\d+$/.test(v) && BigInt(v) >= -9223372036854775808n && BigInt(v) <= 9223372036854775807n;
 if (!isObject(value) || value.node_id !== id || !utc(value.from) || !utc(value.to) || !utc(value.read_at) || !Array.isArray(value.items) || !(value.next_cursor === null || isNonEmptyString(value.next_cursor))) return false;
 return value.items.every((i) => {
  if (!isObject(i) || !integer(i.sample_id) || BigInt(String(i.sample_id)) < 1n || !utc(i.received_at)) return false;
  if (i.state === 'available') return i.source === 'persisted_node_counters' && isObject(i.node) && ['inbound_total', 'outbound_total', 'cycle_usage'].every(k => integer((i.node as JsonObject)[k])) && utc(i.node.updated_at);
  if (i.state === 'node_missing') return i.source === 'persisted_node_counters' && i.node === null;
  return (i.state === 'traffic_error' || i.state === 'source_mismatch') && i.source === null && i.node === null;
 });
}

// Nanoseconds preserve sub-millisecond range boundaries and offset equivalence.
function resourceTime(at: string): bigint {
 const m = RFC3339.exec(at)!;
 const whole = at.replace(/\.\d+(?=Z|[+-]\d{2}:\d{2}$)/, '');
 return BigInt(Date.parse(whole)) * 1000000n + BigInt((m[7] ?? '').padEnd(9, '0'));
}
function isNodeResourceHistory(value: unknown, id: string, query: NodeResourceHistoryQuery): value is NodeResourceHistory {
 const utc = (v: unknown): v is string => isTimestamp(v) && v.endsWith('Z');
 const exact = (v: unknown, unsigned = true) => typeof v === 'string' && (unsigned ? /^\d+$/ : /^-?\d+$/).test(v) && BigInt(v) >= (unsigned ? 0n : -9223372036854775808n) && BigInt(v) <= (unsigned ? 18446744073709551615n : 9223372036854775807n);
 const number = (v: unknown) => typeof v === 'number' && Number.isFinite(v);
 const int = (v: unknown) => number(v) && Number.isSafeInteger(v);
 const nullable = (v: unknown, fields: Record<string, (v: unknown) => boolean>) => v === null || isObject(v) && Object.entries(fields).every(([k, check]) => check(v[k]));
 const bytes = (fields: string[]) => Object.fromEntries(fields.map(k => [k, (v: unknown) => exact(v)]));
 const unavailable = (v: unknown) => v === null || isObject(v) && Object.values(v).every(x => x === 'unavailable');
 if (!isObject(value) || value.node_id !== id || value.resource !== query.resource || !utc(value.from) || !utc(value.to) || !utc(value.read_at) || !isTimestamp(query.from) || !isTimestamp(query.to) || resourceTime(value.from) !== resourceTime(query.from) || resourceTime(value.to) !== resourceTime(query.to) || resourceTime(value.from) >= resourceTime(value.to) || !Array.isArray(value.items) || value.items.length > query.limit || !(value.next_cursor === null || isNonEmptyString(value.next_cursor))) return false;
 return value.items.every(i => {
  if (!isObject(i) || !exact(i.sample_id, false) || BigInt(String(i.sample_id)) < 1n || !utc(i.received_at) || resourceTime(i.received_at) < resourceTime(value.from as string) || resourceTime(i.received_at) >= resourceTime(value.to as string)) return false;
  if (query.resource === 'xray_online') return i.section === null || isObject(i.section) && exact(i.section.duration_ns, false) && isSavedXrayOnlineSection(i.section, id);
  if (!isObject(i.section)) return false;
  const section = i.section, v = section.value;
  if (!exact(section.duration_ns, false) || !(section.error === null || section.error === 'section_failed') || !isObject(v) || !unavailable(v.unavailable)) return false;
  if (query.resource === 'system') return nullable(v.cpu, {usage_percent: number, sample_interval_ms: int}) && nullable(v.load, {load1:number, load5:number, load15:number}) && nullable(v.memory, bytes(['total_bytes','available_bytes','used_bytes'])) && nullable(v.swap, bytes(['total_bytes','free_bytes','used_bytes'])) && nullable(v.disk, {...bytes(['total_bytes','free_bytes','used_bytes']), path:x => typeof x === 'string'}) && (v.network === null || Array.isArray(v.network) && v.network.every(n => isObject(n) && typeof n.name === 'string' && exact(n.received_bytes) && exact(n.sent_bytes))) && nullable(v.uptime, bytes(['seconds'])) && nullable(v.kernel, {release:x => typeof x === 'string'});
  return nullable(v.runtime, {pid:int, rss_bytes:x => exact(x), started_at:isTimestamp, exit_status:int}) && (v.version === null || typeof v.version === 'string') && (v.automatic_restart_count === null || exact(v.automatic_restart_count)) && (v.listeners === null || Array.isArray(v.listeners) && v.listeners.every(l => isObject(l) && typeof l.protocol === 'string' && typeof l.address === 'string' && int(l.port) && Number(l.port) >= 0 && Number(l.port) <= 65535));
 });
}

function isNodeScopeHistory(value: unknown, id: string, query: NodeScopeHistoryQuery): value is NodeScopeHistory {
 const utc = (v: unknown): v is string => isTimestamp(v) && v.endsWith('Z');
 const integer = (v: unknown) => typeof v === 'string' && /^-?\d+$/.test(v) && BigInt(v) >= -9223372036854775808n && BigInt(v) <= 9223372036854775807n;
 if (!isObject(value) || value.node_id !== id || value.scope !== query.scope || !utc(value.from) || !utc(value.to) || !utc(value.read_at) || !isTimestamp(query.from) || !isTimestamp(query.to) || resourceTime(value.from) !== resourceTime(query.from) || resourceTime(value.to) !== resourceTime(query.to) || resourceTime(value.from) >= resourceTime(value.to) || !Array.isArray(value.items) || value.items.length > query.limit || !(value.next_cursor === null || isNonEmptyString(value.next_cursor))) return false;
 return value.items.every(i => {
  if (!isObject(i) || !integer(i.sample_id) || BigInt(String(i.sample_id)) < 1n || !utc(i.received_at) || resourceTime(i.received_at) < resourceTime(value.from as string) || resourceTime(i.received_at) >= resourceTime(value.to as string)) return false;
  if (i.state === 'available') return i.source === 'persisted_node_counters' && Array.isArray(i.rows) && i.rows.every(r => isObject(r) && typeof r.scope_id === 'string' && ['uplink_total','downlink_total','cycle_usage'].every(k => integer(r[k])) && utc(r.updated_at));
  if (i.state === 'scope_unavailable') return i.source === 'persisted_node_counters' && i.rows === null;
  return (i.state === 'traffic_error' || i.state === 'source_mismatch') && i.source === null && i.rows === null;
 });
}

function isClientTrafficHistory(value: unknown, query: ClientTrafficHistoryQuery): value is ClientTrafficHistory {
 const utc = (v: unknown): v is string => isTimestamp(v) && v.endsWith('Z');
 const integer = isNonNegativeInt64String;
 const text = (v: unknown) => typeof v === 'string' && v.length > 0;
 if (!isObject(value) || !utc(value.from) || !utc(value.to) || !utc(value.read_at) || !utc(value.history_migration_at) || !isTimestamp(query.from) || !isTimestamp(query.to) || resourceTime(value.from) !== resourceTime(query.from) || resourceTime(value.to) !== resourceTime(query.to) || resourceTime(value.from) >= resourceTime(value.to) || !Array.isArray(value.items) || value.items.length > query.limit || !(value.next_cursor === null || isNonEmptyString(value.next_cursor))) return false;
 return value.items.every(i => isObject(i) && integer(i.event_id) && BigInt(i.event_id) > 0n && text(i.client_id) && text(i.node_id) && text(i.source) && integer(i.uplink_delta) && integer(i.downlink_delta) && (BigInt(i.uplink_delta) > 0n || BigInt(i.downlink_delta) > 0n) && utc(i.source_updated_at) && utc(i.received_at) && resourceTime(i.received_at) >= resourceTime(value.from as string) && resourceTime(i.received_at) < resourceTime(value.to as string));
}

function isCertificateProvider(v: unknown): v is CloudflareProvider {
  return isObject(v) && ['id', 'name', 'zone_id'].every(k => isNonEmptyString(v[k])) && typeof v.has_token === 'boolean' &&
    isTimestamp(v.created_at) && isTimestamp(v.updated_at) && !('token' in v) && !('encrypted_token' in v);
}
function isCertificateHostname(v: unknown): v is CertificateHostname {
  return isObject(v) && ['id', 'node_id', 'provider_id', 'fqdn'].every(k => isNonEmptyString(v[k])) && isTimestamp(v.created_at) && isTimestamp(v.updated_at);
}
function isCertificateProfile(v: unknown): v is CertificateProfile {
  return isObject(v) && ['id', 'name', 'hostname_id', 'node_id', 'ca_directory', 'certificate_path', 'private_key_path'].every(k => isNonEmptyString(v[k])) &&
    (v.account_email === null || typeof v.account_email === 'string') && isTimestamp(v.created_at) && isTimestamp(v.updated_at);
}
async function certificateRequest<T>(path: string, method: 'GET' | 'POST', accepts: (v: unknown) => v is T,
  input?: object, status = 200, signal?: AbortSignal): Promise<Result<T>> {
  let response: Response;
  try { response = await fetch(path, {method, cache: 'no-store', signal, ...(input === undefined ? {} : {headers: {'Content-Type': 'application/json'}, body: stringify(input)})}); }
  catch { return err('network', 'unreachable', 'Certificate response unavailable; any requested operation has an unknown result.'); }
  let body: unknown;
  try { body = parse(await response.text()); } catch { return err('fetch', 'invalid_response', 'Certificate response invalid; any requested operation has an unknown result.'); }
  const backend = parseBackendError(body); if (backend) return {ok: false, error: backend};
  if (status === 202 && isObject(body) && isObject(body.data) && isLosslessNumber(body.data.progress)) body.data.progress = Number(String(body.data.progress));
  return response.status === status && isObject(body) && body.ok === true && isNonEmptyString(body.request_id) && accepts(body.data)
    ? ok(body.data) : err('fetch', 'invalid_response', 'Certificate response invalid; any requested operation has an unknown result.');
}
function certificateTask(nodeId: string, profileId: string, operation: 'issue' | 'renew') {
  return certificateRequest(`/api/v1/nodes/${encodeURIComponent(nodeId)}/certificates/${operation}`, 'POST', (v): v is TaskRecord => {
    const task = parseTaskRecord(v);
    return task !== null && task.node_id === nodeId && task.kind === `certificate.${operation}` &&
      isObject(task.payload) && task.payload.profile_id === profileId;
  }, {profile_id: profileId}, 202);
}

function isRelayView(v: unknown): v is RelayView {
 if (!isObject(v) || v.mode!=='vless_raw_reality' || !['id','source_node_id','landing_node_id','source_outbound_id','landing_inbound_id','landing_outbound_id'].every(k=>isNonEmptyString(v[k])) || typeof v.version!=='number' || !Number.isInteger(v.version) || !Array.isArray(v.source_inbound_ids) || !v.source_inbound_ids.every(isNonEmptyString) || !isTimestamp(v.created_at) || !isTimestamp(v.updated_at) || !isObject(v.connection)) return false;
 const c=v.connection;
 return ['landing_address','landing_listen','reality_target','server_name','fingerprint','flow'].every(k=>typeof c[k]==='string') && typeof c.landing_port==='number' && Number.isInteger(c.landing_port);
}
function isRelayMutation(v: unknown): v is RelayMutation {
 return isObject(v) && isRelayView(v.link) && Array.isArray(v.saved) && v.saved.length===2 && v.saved.every(s=>isObject(s) && isNonEmptyString(s.node_id) && typeof s.draft_version==='number' && Number.isInteger(s.draft_version) && typeof s.last_applied_revision==='string' && typeof s.requires_push==='boolean');
}

function isClientSync(v: unknown, id: string): v is ClientSync {
  const exact = (o: unknown, keys: string[]) => isObject(o) && Object.keys(o).length === keys.length && keys.every(k => Object.hasOwn(o, k));
  const utc = (t: unknown): t is string => isTimestamp(t) && t.endsWith('Z');
  const nullableTime = (t: unknown) => t === null || utc(t);
  const content = (p: unknown) => typeof p === 'string' && /^[a-f0-9]{64}$/.test(p);
  const targets = (t: unknown): t is string[] => Array.isArray(t) && t.every(isNonEmptyString) && new Set(t).size === t.length;
  const b = (e: unknown) => isObject(e) && typeof e.eligible === 'boolean' && (e.eligible ? e.reason === '' : ['disabled','expired','quota_exhausted'].includes(String(e.reason))) && nullableTime(e.expires_at);
  const comparison = (c: unknown) => c === 'same' || c === 'different' || c === 'unknown';
  if (!isObject(v) || !exact(v,['client_id','center_b','current_target_node_ids','last_attempt','eligibility_comparison','targets_comparison','read_at']) || v.client_id !== id || !utc(v.read_at) || !targets(v.current_target_node_ids) || !comparison(v.eligibility_comparison) || !comparison(v.targets_comparison)) return false;
  const center=v.center_b;
  if (!isObject(center) || !exact(center,['value','unknown_reason','read_at']) || !utc(center.read_at) || (center.value === null ? center.unknown_reason !== 'client_policy_missing' : !exact(center.value,['eligible','reason','expires_at']) || !b(center.value) || center.unknown_reason !== null)) return false;
  const a=v.last_attempt;
  if (a === null) return v.eligibility_comparison === 'unknown' && v.targets_comparison === 'unknown';
  if (!isObject(a) || !exact(a,['attempt_id','attempted_at','eligibility','target_node_ids','sync','sync_recorded_at','sync_error']) || !isNonEmptyString(a.attempt_id) || !utc(a.attempted_at) || !nullableTime(a.sync_recorded_at) || !(a.target_node_ids === null || targets(a.target_node_ids))) return false;
  const e=a.eligibility;
  if (e !== null && (!isObject(e) || !exact(e,['client_id','policy_id','eligible','reason','expires_at']) || e.client_id !== id || !content(e.policy_id) || !b(e))) return false;
  if ((e === null || center.value === null) ? v.eligibility_comparison !== 'unknown' : v.eligibility_comparison === 'unknown') return false;
  if (a.target_node_ids === null ? v.targets_comparison !== 'unknown' : v.targets_comparison === 'unknown') return false;
  if (e === null && a.target_node_ids !== null) return false;
  if (a.sync === null) return a.sync_recorded_at === null && a.sync_error === null;
  const s=a.sync;
  if (!isObject(s) || !utc(a.sync_recorded_at) || resourceTime(a.sync_recorded_at) < resourceTime(a.attempted_at) || s.client_id !== id || !Array.isArray(s.nodes) || !Object.keys(s).every(k => ['client_id','policy_id','nodes','failure_phase'].includes(k)) || s.failure_phase !== undefined && !['eligibility','bindings','synchronize'].includes(String(s.failure_phase))) return false;
  if (e === null) {
    if (s.policy_id !== '' || s.failure_phase !== 'eligibility' || a.target_node_ids !== null || s.nodes.length) return false;
  } else {
    if (!isObject(e) || s.policy_id !== e.policy_id) return false;
    if (a.target_node_ids === null) { if (s.failure_phase !== 'bindings' || s.nodes.length) return false; }
    else if (s.failure_phase !== undefined && s.failure_phase !== 'synchronize' || !Array.isArray(a.target_node_ids) || s.nodes.length !== a.target_node_ids.length || !targets(s.nodes.map(n => isObject(n) ? n.node_id : null)) || !s.nodes.every(n => isObject(n) && (a.target_node_ids as string[]).includes(String(n.node_id)))) return false;
  }
  if (!(a.sync_error === null || isObject(a.sync_error) && exact(a.sync_error,['code','message']) && a.sync_error.code === 'traffic.policy_sync_failed' && a.sync_error.message === 'policy synchronization failed')) return false;
  return s.nodes.every(n => {
    if (!isObject(n) || !isPolicyNode(n) || !Object.hasOwn(n,'received') || !Object.keys(n).every(k => ['node_id','received','transport_error'].includes(k)) || n.transport_error !== undefined && !['eligibility.protocol_failed','eligibility.transport_failed'].includes(String(n.transport_error))) return false;
    const r=n.received;
    if (r === null) return n.transport_error !== undefined;
    if (!isObject(r) || !exact(r,['node_id','client_id','policy_id','saved','applicability','execution','enforcement','recovery','failure_phase']) || r.client_id !== id || r.policy_id !== s.policy_id || !['','owner','save','source','unavailable','collection','pairing','evaluate','enforcement','recovery'].includes(String(r.failure_phase))) return false;
    if (r.recovery !== null && (!isObject(r.recovery) || !exact(r.recovery,['restored','enforcement','failure_phase']) || !['','input','source','evaluate','install','enforcement'].includes(String(r.recovery.failure_phase)))) return false;
    if (![r.enforcement, isObject(r.recovery) ? r.recovery.enforcement : null].every(report => report === null || isObject(report) && exact(report,['node_id','revision_id','core_type','core_boot_id','complete','core_rebuilt','config_replaced','actions','recorded']) && report.node_id === n.node_id && isTrafficCoreType(report.core_type) && isNonEmptyString(report.revision_id))) return false;
    if (r.execution === 'complete' && (!r.saved || r.applicability !== 'applicable' || r.failure_phase !== '' || !isObject(r.enforcement) || !r.enforcement.complete || !isNonEmptyString(r.enforcement.core_boot_id))) return false;
    if (r.execution === 'not_applicable' && (!r.saved || r.applicability !== 'not_applicable' || r.enforcement !== null || r.failure_phase !== '')) return false;
    return true;
  });
}

function dnsTask(hostnameId: string, operation: 'upsert' | 'proxy', input: object, recordId?: string) {
  const path = `/api/v1/hostnames/${encodeURIComponent(hostnameId)}/dns-records` + (operation === 'proxy' ? `/${encodeURIComponent(recordId!)}/proxy` : '');
  return certificateRequest(path, 'POST', (v): v is TaskRecord => {
    const task = parseTaskRecord(v);
    return task !== null && task.kind === `cloudflare.dns.${operation}` && task.status === 'queued' && task.node_id !== null;
  }, input, 202);
}

function isCommandTemplate(v: unknown): v is CommandTemplate {
  if (!isObject(v) || Object.keys(v).length !== 6 || (v.id !== 'journal-unit' && v.id !== 'https-basic-status') || v.version !== (v.id === 'journal-unit' ? '1' : '2') || typeof v.name !== 'string' || typeof v.effect !== 'string' || typeof v.output_policy !== 'string' || !Array.isArray(v.parameters)) return false;
  const names = v.id === 'journal-unit' ? ['unit', 'lines'] : ['url', 'username', 'password'];
  return v.parameters.length === names.length && v.parameters.every((p, index) => isObject(p) && Object.keys(p).length === 6 && p.name === names[index] && typeof p.label === 'string' && p.type === (p.name === 'lines' ? 'integer' : 'string') && p.required === true && p.secret === (p.name === 'password') && typeof p.help === 'string');
}
function isCommandTemplatePreview(v: unknown, nodeId: string, templateId: string, version: string, input: Record<string, string>): v is CommandTemplatePreview {
  const names = templateId === 'journal-unit' ? ['unit', 'lines'] : ['url', 'username'];
  if (!isObject(v) || !isObject(v.params)) return false;
  const params = v.params;
  return Object.keys(v).length === 9 && v.node_id === nodeId && v.template_id === templateId && v.template_version === version && Object.keys(params).length === names.length && names.every(name => typeof params[name] === 'string' && params[name] === input[name]) && typeof v.ssh_username === 'string' && v.ssh_username !== '' && typeof v.display_command === 'string' && typeof v.display_stdin === 'string' && typeof v.effect === 'string' && typeof v.output_policy === 'string';
}

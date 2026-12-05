/**
 * REST DTO types consumed by the XUI web shell.
 *
 * These describe the shape of data the backend serves over REST. They are
 * intentionally backend-agnostic: explicit development/test/demo providers
 * can still use the same `ApiClient` boundary without changing the UI.
 *
 * Scope note: the UI never assembles Xray JSON. `XrayConfigSnapshot` is a
 * read-only view of the last applied config summary surfaced by the backend.
 */

/** A single phase a long-running Task may pass through. */
export type TaskPhaseStatus =
  | 'pending'
  | 'running'
  | 'succeeded'
  | 'failed'
  | 'skipped';

export interface TaskPhase {
  /** Stable identifier, e.g. "plan", "apply", "verify". */
  id: string;
  /** Human-readable label shown in the UI. */
  label: string;
  status: TaskPhaseStatus;
  /** ISO-8601 timestamp when the phase started, if it has. */
  startedAt?: string;
  /** ISO-8601 timestamp when the phase ended, if it has. */
  endedAt?: string;
  /** Short human note, e.g. an error summary for a failed phase. */
  message?: string;
}

/** Logical category of a Task, used for grouping in the Dashboard. */
export type TaskKind =
  | 'node_provision'
  | 'xray_apply'
  | 'xray_restart'
  | 'certificate_renew'
  | 'system_update';

/** Lifecycle state of a Task as a whole. */
export type TaskState = 'queued' | 'running' | 'succeeded' | 'failed' | 'canceled';

export interface TaskLogEntry {
  /** Monotonic sequence within the task. */
  seq: number;
  /** ISO-8601 timestamp. */
  at: string;
  level: 'debug' | 'info' | 'warn' | 'error';
  message: string;
}

export interface Task {
  id: string;
  kind: TaskKind;
  /** What the task operates on, e.g. a node id or "global". */
  target: string;
  state: TaskState;
  phases: TaskPhase[];
  /** Number of phases completed (status succeeded|failed|skipped). */
  progress: number;
  createdAt: string;
  updatedAt: string;
  logs: TaskLogEntry[];
}

/**
 * The nine-field wire record returned by the production recent-task route.
 * This deliberately remains separate from the rich Task used by the existing
 * mock, Dashboard, Deployments, and Xray views.
 */
export interface TaskRecord {
  id: string;
  kind: string;
  node_id: string | null;
  status: string;
  phase: string;
  progress: number;
  payload: unknown;
  created_at: string;
  updated_at: string;
}

export interface RecoveryTarget {
  login_method?: 'publickey';
  host: string;
  ssh_port: number;
  credential_id: string;
  credential_updated_at: string;
  trust_version: string;
}
export interface OnboardNodeInput {
  node_id?: string;
  after_task_id?: string;
  ip: string;
  alias?: string;
  ssh_port: number;
  password?: string;
  private_key?: string;
  credential_id?: string;
}

export interface PasswordPolicyState {
  workspace?: boolean;
  dd_installation?: { attempt_task_id: string; root_task_id: string; previous_task_id?: string; node_id: string; task_id: string; plan_id: string };
  managed?: TaskRecord;
  download?: { target?: RecoveryTarget; reason?: string; latest?: TaskRecord };
  original: TaskRecord | null;
  latest: TaskRecord | null;
  can_continue: boolean;
  reason?: string;
}

/** Production persistent log, with an exact decimal int64 cursor. */
export interface TaskLogRecord {
  task_id: string;
  sequence: string;
  stream: 'stdout' | 'stderr' | 'system';
  source: string;
  message: string;
  created_at: string;
}

/**
 * The seven persisted fields returned by the production node-list route.
 * Status, health, and Xray data belong to richer detail/mock views and are not
 * part of this list DTO.
 */
export interface NodeSummary {
  id: string;
  alias: string;
  host: string;
  sshPort: number;
  credentialId: string;
  createdAt: string;
  updatedAt: string;
}

/** Coarse-grained health rollup retained for the explicit detail/mock view. */
export type NodeHealth = 'healthy' | 'degraded' | 'offline';

/**
 * Rich node detail shape retained for the existing explicit mock/Xray view.
 * The production persisted list does not consume these status fields.
 */
export interface NodeDetail extends NodeSummary {
  name: string;
  address: string;
  region: string;
  online: boolean;
  health: NodeHealth;
  xrayVersion?: string;
  inboundCount: number;
  latencyMs?: number;
  lastTaskId?: string;
  notes?: string;
  lastSeenAt?: string;
}

export interface CommandPresetInput {
  name: string;
  command: string;
}

export interface CommandPreset extends CommandPresetInput {
  id: string;
  created_at: string;
  updated_at: string;
}

export interface CommandPresetDelete {
  preset_id: string;
}

/** Read-only kernel package available from a node's Debian package sources. */
export interface KernelPackage {
  name: string;
  version: string;
  architecture: string;
}

export interface InstalledKernel extends KernelPackage {
  status: string;
  release: string;
}

export interface KernelDefaultEntry {
  entry_id: string;
  title: string;
  release: string;
  package: KernelPackage;
}

export interface KernelDefaultObservation {
  selector: string;
  entry_id: string;
  title: string;
  release: string;
  mode: 'fixed' | 'saved' | 'once';
}

export interface KernelDefaultState {
  node_id: string;
  status: 'ready' | 'unsupported';
  reason?: string;
  snapshot: string | null;
  installed: InstalledKernel[];
  entries: KernelDefaultEntry[];
  default: KernelDefaultObservation | null;
  next_entry: KernelDefaultObservation | null;
  prev_saved_entry: string | null;
  save_default: boolean;
  observed_at: string;
}

export interface KernelDefaultSelection {
  entry_id: string;
  snapshot: string;
}

export interface InboundSummary {
  id: string;
  /** Protocol label, e.g. "vless", "vmess", "trojan". */
  protocol: string;
  /** Listening port. */
  port: number;
  /** Tag used inside the Xray config. */
  tag: string;
  enabled: boolean;
}

export interface OutboundSummary {
  id: string;
  tag: string;
  protocol: 'freedom' | 'blackhole' | 'vless' | 'vmess' | 'trojan' | 'wireguard';
  enabled: boolean;
}

/**
 * Read-only summary of the node's current Xray config. The UI never builds
 * this; it only displays what the backend reports.
 */
export interface XrayConfigSnapshot {
  nodeId: string;
  xrayVersion: string;
  inbounds: InboundSummary[];
  outbounds: OutboundSummary[];
  /** Routing rule count, for display only. */
  ruleCount: number;
  /** ISO-8601 timestamp the config was last applied. */
  appliedAt: string;
  /** Whether the reported config currently parses cleanly on the node. */
  valid: boolean;
}

/** Trusted readiness state exposed by the Dashboard summary contract. */
export type DashboardState = 'ready' | 'not_ready';

/** Provenance and conservative freshness for a Dashboard summary. */
export interface DashboardSource {
  kind: 'persisted_node_snapshots';
  observedAt: string;
}

/** Exact browser DTO mapped from the Dashboard summary REST response. */
export interface DashboardSummary {
  state: DashboardState;
  generatedAt: string;
  source: DashboardSource;
}

// Draft wire mirrors PM17 types.go and its referenced Go carriers. Numeric
// tokens stay lossless; JSON editors preserve whole groups, including new fields.
export type DraftNumber = number | import('lossless-json').LosslessNumber;
export type DraftJSONValue = null | boolean | string | DraftNumber | DraftJSONValue[] | DraftJSONObject;
export interface DraftJSONObject { [key: string]: DraftJSONValue }

export interface DraftTransport {
  Kind: string;
  Raw: DraftRawSettings | null;
  XHTTP: DraftXHTTPSettings | null;
  WS: DraftWSSettings | null;
  GRPC: DraftGRPCSettings | null;
  Hysteria: DraftHysteriaSettings | null;
}

export interface DraftRawSettings {
  AcceptProxyProtocol?: boolean | null;
  Header?: {
    Type?: string | null;
    Request?: { Version?: string | null; Method?: string | null; Path?: string[] | null; Headers?: Record<string, string[] | null> | null } | null;
    Response?: { Version?: string | null; Status?: string | null; Reason?: string | null; Headers?: Record<string, string[] | null> | null } | null;
  } | null;
}

export interface DraftXHTTPSettings {
  Host?: string | null;
  Path?: string | null;
  Mode: string;
  Headers?: Record<string, string> | null;
  XPaddingBytes?: DraftNumber | string | null;
  XPaddingObfsMode?: boolean | null;
  XPaddingKey?: string | null;
  XPaddingHeader?: string | null;
  XPaddingPlacement?: string | null;
  XPaddingMethod?: string | null;
  SessionIDPlacement?: string | null;
  SessionIDKey?: string | null;
  SessionIDTable?: string | null;
  SessionIDLength?: DraftNumber | string | null;
  SeqPlacement?: string | null;
  SeqKey?: string | null;
  UplinkDataPlacement?: string | null;
  UplinkDataKey?: string | null;
  UplinkHTTPMethod?: string | null;
  UplinkChunkSize?: DraftNumber | string | null;
  NoGRPCHeader?: boolean | null;
  NoSSEHeader?: boolean | null;
  ScMaxEachPostBytes?: DraftNumber | string | null;
  ScMinPostsIntervalMs?: DraftNumber | string | null;
  ScMaxBufferedPosts?: DraftNumber | null;
  ScStreamUpServerSecs?: DraftNumber | string | null;
  ServerMaxHeaderBytes?: DraftNumber | null;
}

export interface DraftWSSettings {
  Host: string;
  Path: string;
  Headers: Record<string, string> | null;
  AcceptProxyProtocol: boolean;
  HeartbeatPeriod: DraftNumber;
}

export interface DraftGRPCSettings {
  ServiceName: string;
  Authority: string;
  MultiMode: boolean;
  IdleTimeout: DraftNumber;
  HealthCheckTimeout: DraftNumber;
  PermitWithoutStream: boolean;
  InitialWindowsSize: DraftNumber;
  UserAgent: string;
}

export interface DraftHysteriaSettings {
  Auth?: string;
  Version: DraftNumber;
  UDPIdleTimeout: DraftNumber;
}

export interface DraftSecurityConfig {
  Kind: string;
  TLS: DraftTLSSettings | null;
  Reality: DraftRealitySettings | null;
}

export interface DraftTLSSettings {
  ServerName: string;
  ALPN: (string)[] | null;
  MinVersion: string;
  MaxVersion: string;
  CipherSuites: string;
  AllowInsecure: boolean;
  Fingerprint: string;
  RejectUnknownSNI: boolean;
  DisableSystemRoot: boolean;
  EnableSessionResumption: boolean;
  CurvePreferences: (string)[] | null;
  PinnedPeerCertSHA256: string;
  VerifyPeerCertByName: string;
  ECHServerKeys: string;
  ECHConfigList: string;
  Certificates: (DraftTLSCertificate)[] | null;
}

export interface DraftTLSCertificate {
  certificateFile?: string;
  keyFile?: string;
  usage?: string;
  ocspStapling?: DraftNumber;
  oneTimeLoading?: boolean;
  buildChain?: boolean;
}

export interface DraftRealitySettings {
  Target: string;
  ServerNames: (string)[] | null;
  PrivateKey: string;
  ShortIDs: (string)[] | null;
  Fingerprint: string;
  ServerName: string;
  PublicKey: string;
  ShortID: string;
  SpiderX: string;
}

export interface DraftSockoptConfig {
  mark: DraftNumber;
  tcpFastOpen: DraftJSONValue;
  tproxy: string;
  acceptProxyProtocol: boolean;
  domainStrategy: string;
  dialerProxy: string;
  tcpKeepAliveInterval: DraftNumber;
  tcpKeepAliveIdle: DraftNumber;
  tcpCongestion: string;
  tcpWindowClamp: DraftNumber;
  tcpMaxSeg: DraftNumber;
  penetrate: boolean;
  tcpUserTimeout: DraftNumber;
  v6only: boolean;
  interface: string;
  tcpMptcp: boolean;
  customSockopt: (DraftCustomSockoptConfig)[] | null;
  addressPortStrategy: string;
  happyEyeballs: DraftHappyEyeballsConfig | null;
  trustedXForwardedFor: (string)[] | null;
}

export interface DraftCustomSockoptConfig {
  system: string;
  network: string;
  level: string;
  opt: string;
  value: string;
  type: string;
}

export interface DraftHappyEyeballsConfig {
  prioritizeIPv6: boolean;
  tryDelayMs: DraftNumber;
  interleave: DraftNumber;
  maxConcurrentTry: DraftNumber;
}

export interface DraftFinalMaskConfig {
  tcp: (DraftMask)[] | null;
  udp: (DraftMask)[] | null;
  quicParams: DraftQuicParamsConfig | null;
}

export interface DraftMask {
  type: string;
  settings: DraftJSONValue | null;
}

export interface DraftQuicParamsConfig {
  congestion: string;
  debug: boolean;
  bbrProfile: string;
  brutalUp: string;
  brutalDown: string;
  udpHop: DraftUdpHop;
  initStreamReceiveWindow: DraftNumber;
  maxStreamReceiveWindow: DraftNumber;
  initConnectionReceiveWindow: DraftNumber;
  maxConnectionReceiveWindow: DraftNumber;
  maxIdleTimeout: DraftNumber;
  keepAlivePeriod: DraftNumber;
  disablePathMTUDiscovery: boolean;
  maxIncomingStreams: DraftNumber;
}

export interface DraftUdpHop {
  ports: DraftPortList;
  interval: DraftInt32Range;
}

export interface DraftPortList {
  range: (DraftPortRange)[] | null;
}

export interface DraftPortRange {
  from: DraftNumber;
  to: DraftNumber;
}

export interface DraftInt32Range {
  from: DraftNumber;
  to: DraftNumber;
}

export interface DraftXMUXConfig {
  maxConcurrency: string;
  maxConnections: string;
  cMaxReuseTimes: string;
  hMaxRequestTimes: string;
  hMaxReusableSecs: string;
  hKeepAlivePeriod: DraftNumber;
}

export interface DraftMuxConfig {
  enabled: boolean;
  concurrency: DraftNumber;
  xudpConcurrency: DraftNumber;
  xudpProxyUDP443: string;
}

export interface DraftFreedomConfig {
  domain_strategy?: string;
  redirect?: string;
  user_level?: DraftNumber;
  fragment?: DraftFreedomFragment | null;
  noises?: (DraftFreedomNoise)[] | null;
  proxy_protocol?: DraftNumber;
  final_rules?: (DraftFreedomFinalRule)[] | null;
}

export interface DraftFreedomFragment {
  packets: string;
  length?: DraftFreedomRange | null;
  interval?: DraftFreedomRange | null;
  max_split?: DraftFreedomRange | null;
}

export interface DraftFreedomRange {
  from: DraftNumber;
  to: DraftNumber;
}

export interface DraftFreedomNoise {
  type: string;
  packet: string;
  delay?: DraftFreedomRange | null;
  apply_to: string;
}

export interface DraftFreedomFinalRule {
  action: string;
  network?: (string)[] | null;
  port?: (DraftFreedomPortRange)[] | null;
  ip?: (string)[] | null;
  block_delay?: DraftFreedomRange | null;
}

export interface DraftFreedomPortRange {
  from: DraftNumber;
  to: DraftNumber;
}

export interface DraftXHTTPDownloadSettings {
 address: string;
 port: DraftNumber;
 transport: DraftTransport;
 security: DraftSecurityConfig;
 sockopt?: DraftSockoptConfig | null;
 final_mask?: DraftFinalMaskConfig | null;
 xmux?: DraftXMUXConfig | null;
}

export interface DraftVLESSConfig {
 download_settings?: DraftXHTTPDownloadSettings | null;
  id?: string | null;
  level?: DraftNumber | null;
  address: string;
  port: DraftNumber;
  service_uuid: string;
  encryption: string;
  flow?: string;
  transport: DraftTransport;
  security: DraftSecurityConfig;
  final_mask: DraftFinalMaskConfig;
}

export interface DraftHysteria2Config {
  version: DraftNumber;
  address: string;
  port: DraftNumber;
  transport: DraftTransport;
  security: DraftSecurityConfig;
  final_mask: DraftFinalMaskConfig;
}

export interface DraftWireGuardConfig {
  private_key: string;
  addresses: (string)[] | null;
  peers: (DraftWireGuardPeerConfig)[] | null;
  reserved?: string | null;
  interface?: string;
  mtu?: DraftNumber;
  workers?: DraftNumber;
  no_kernel_tun?: boolean;
  domain_strategy?: string;
}

export interface WARPImportInput {
  device_id: string;
  access_token: string;
  private_key: string;
}

export interface WARPAccount extends WARPImportInput {
  license_key: string;
  client_id: string;
}

export interface WARPParameters {
  account: WARPAccount;
  wireguard: DraftWireGuardConfig;
}

export interface DraftWireGuardPeerConfig {
  endpoint: string;
  public_key: string;
  pre_shared_key?: string;
}

export interface DraftSocksConfig {
  address: string;
  port: DraftNumber;
  username?: string;
  password?: string;
  user_level: DraftNumber;
}

export interface DraftHTTPConfig {
  address: string;
  port: DraftNumber;
  username?: string;
  password?: string;
  user_level: DraftNumber;
}

export interface DraftBlackholeConfig {
  response: DraftBlackholeResponse;
}

export interface DraftBlackholeResponse {
  type: string;
}

export interface DraftInbound {
  advertised_address?: string;
  id: string;
  tag: string;
  protocol: string;
  listen?: string;
  port: DraftNumber;
  profile_refs?: { profile_id: string }[] | null;
  default_outbound_id?: string;
  traffic_policy_ref?: string;
  protocol_config?: DraftJSONValue;
  ui_only_fields?: Record<string, string> | null;
  transport: DraftTransport;
  security: DraftSecurityConfig;
  sockopt: DraftSockoptConfig;
  final_mask: DraftFinalMaskConfig;
  xmux: DraftXMUXConfig;
}

export interface DraftOutbound {
  id: string;
  tag: string;
  protocol: string;
  send_through?: string;
  dependency_outbound_id?: string;
  protocol_config?: DraftJSONValue;
  ui_only_fields?: Record<string, string> | null;
  sockopt: DraftSockoptConfig;
  xmux: DraftXMUXConfig;
  mux: DraftMuxConfig;
  freedom: DraftFreedomConfig;
  vless: DraftVLESSConfig;
  hysteria2: DraftHysteria2Config;
  wireguard: DraftWireGuardConfig;
  socks: DraftSocksConfig;
  http: DraftHTTPConfig;
  blackhole: DraftBlackholeConfig;
}

export interface DraftCore {
  core_type: string;
  target_version: string;
  api_address: string;
}
export interface DraftRawPatch { present: boolean; value: DraftJSONValue }
export interface DraftDocument {
  schema_version: 'xui-draft/v1';
  inbounds: DraftInbound[] | null;
  outbounds: DraftOutbound[] | null;
  core: DraftCore;
  raw_patch: DraftRawPatch;
}
export interface DraftPatch {
  inbounds?: DraftInbound[];
  outbounds?: DraftOutbound[];
  core?: Partial<DraftCore>;
  raw_patch?: DraftRawPatch;
}
export interface NodeDraft {
  node_id: string;
  draft_version: DraftNumber;
  document: DraftDocument;
  created_at: string;
  updated_at: string;
  last_applied_revision: string;
}
export interface DraftNodeClient {
  ClientID: string;
  Binding: {
    NodeID: string;
    ClientID: string;
    InboundIDs: string[] | null;
    Enabled: boolean;
    CreatedAt: string;
    UpdatedAt: string;
  };
  XrayUserStatIdentity: string;
}
export interface RevisionSummary {
  revision_id: string;
  node_id: string;
  draft_version: DraftNumber;
  created_at: string;
}
export interface DraftView { draft: NodeDraft; node_clients: DraftNodeClient[] }
export type DraftChange = { path: string } & (
  | { operation: 'add'; before?: never; after: DraftJSONValue }
  | { operation: 'remove'; before: DraftJSONValue; after?: never }
  | { operation: 'replace'; before: DraftJSONValue; after: DraftJSONValue }
);
export type DraftBusinessChange = DraftChange & {
  section: 'core' | 'raw_patch' | 'inbounds' | 'outbounds' | 'bindings' | 'clients';
  object_id?: string;
};
export interface DraftDiffCurrent { node_id: string; draft_version: DraftNumber; updated_at: string }
export interface DraftDiffApplied { node_id: string; revision_id: string; draft_version: DraftNumber; created_at: string }
export type DraftDiff = {
  node_id: string;
  current: DraftDiffCurrent;
  business_changes: DraftBusinessChange[];
  json_changes: DraftChange[];
} & (
  | { status: 'compared'; applied: DraftDiffApplied; changed: boolean }
  | { status: 'no_applied_revision'; applied: null; changed: null }
);
export interface DraftFinding {
  severity: string;
  code: string;
  message: string;
  object_id?: string;
  object_type?: string;
  path?: string;
}
export interface DraftValidation { valid: boolean; findings: DraftFinding[] | null }
export type PushReview = Pick<DraftCompilation, 'node_id' | 'core_type' | 'target_version' | 'json'> & { digest: string };
export interface DraftCompilation {
  node_id: string;
  core_type: string;
  target_version: string;
  api_address: string;
  config: DraftJSONObject;
  json: DraftJSONObject;
  client_identities: { ClientID: string; CoreEmail: string }[] | null;
  service_identities: { ServiceID: string; LinkID: string; Version: number; CoreEmail: string }[] | null;
  relay_outbounds: { ServiceID: string; LinkID: string; Version: number; OutboundID: string }[] | null;
  inbound_bindings: { ServiceIDs?: string[] | null; InboundID: string; Tag: string; Protocol: string; ClientIDs: string[] | null }[] | null;
  outbound_identities: { OutboundID: string; Tag: string; Protocol: string }[] | null;
  warnings: { code: string; message: string; object_id?: string; path?: string }[] | null;
  validation: DraftValidation;
  trace: Record<string, Record<string, string[]>>;
}

/** Explicit global identity input; display, credentials and statistics stay separate. */
export interface CreateClientInput {
  id: string;
  name: string;
  email: string;
  vless_uuid: string;
  hy2_auth: string;
  xray_user_stat_identity: string;
}
export interface GlobalClient extends CreateClientInput {
  created_at: string;
  updated_at: string;
}
export interface AssignClientInput {
  node_id: string;
  inbound_ids: string[];
  enabled: boolean;
}
export interface NodeClientBinding extends AssignClientInput {
  client_id: string;
  created_at: string;
  updated_at: string;
}
export interface NodeClientBindingPatch {
  inbound_ids?: string[];
  enabled?: boolean;
}

export type NodeUsageMode = 'max_in_out' | 'sum_in_out' | 'outbound_only';
export type FixedResetPolicy = { kind: 'fixed'; first_reset_at: string; interval_seconds: DraftNumber } | { kind: 'daily' | 'weekly' | 'monthly'; first_reset_at: string };
export interface NodeQuotaPolicy { node_id: string; quota_bytes: DraftNumber; node_usage_mode: NodeUsageMode; reset_policy?: FixedResetPolicy | null }
export interface ClientTrafficPolicy { client_id: string; quota_bytes: DraftNumber; enabled: boolean; expires_at: string | null; reset_policy: FixedResetPolicy | null }
export interface NodeQuotaPatch { quota_bytes?: DraftNumber; node_usage_mode?: NodeUsageMode; reset_policy?: FixedResetPolicy | null }
export interface ClientTrafficPatch { quota_bytes?: DraftNumber; enabled?: boolean; expires_at?: string | null; reset_policy?: FixedResetPolicy | null }
export interface PolicyEnforcement {
  node_id: string; revision_id: string; core_type: string; core_boot_id: string; complete: boolean;
  core_rebuilt: boolean; config_replaced: boolean;
  actions: { kind: string; inbound_id: string; client_id: string }[];
  recorded: { scope: { type: string; id: string }; allowed: boolean; reason: string }[];
}
export interface PolicyReceipt {
  node_id: string; client_id?: string; policy_id: string; saved: boolean;
  applicability: 'applicable' | 'not_applicable' | 'unknown';
  execution: 'complete' | 'not_applicable' | 'unavailable' | 'partial' | 'error';
  enforcement: PolicyEnforcement | null;
  recovery: { restored: boolean; enforcement: PolicyEnforcement | null; failure_phase: string } | null;
  failure_phase: string;
}
export interface PolicyNodeResult { node_id: string; received: PolicyReceipt | null; transport_error?: string }
export interface NodeQuotaSave { saved: true; policy: NodeQuotaPolicy; sync: PolicyNodeResult & { policy_id: string }; sync_error?: { code: string; message: string } }
export interface ClientTrafficSave { saved: true; policy: ClientTrafficPolicy; sync: { client_id: string; policy_id: string; nodes: PolicyNodeResult[]; failure_phase?: string }; sync_error?: { code: string; message: string } }

// Node onboarding uses the existing REST wire, independently of rich Node/Task fixtures.
export interface CredentialView { id: string; name: string; type: 'password' | 'private_key'; updated_at: string }
export interface CredentialUpdatePatch { name?: string; type?: 'password' | 'private_key'; username?: string; secret?: string }
export interface CreateCredentialInput { name: string; type: 'password' | 'private_key'; username: string; secret: string }
export interface CreateNodeInput { alias: string; host: string; port: number; credential: string }
export interface NodeUpdatePatch { alias?: string; host?: string; ssh_port?: number; credential_id?: string }
export interface CreatedNode { ID: string; Alias: string; Host: string; SSHPort: number; CredentialID: string; CreatedAt: string; UpdatedAt: string }
export interface CloneNodeInput extends CreateNodeInput { api_address: string }
export interface CloneNodeResult {
  node: CreatedNode;
  draft: NodeDraft;
  source: { node_id: string; draft_version: DraftNumber; saved_at: string };
  node_policy: NodeQuotaPolicy | null;
}
export interface SSHTestResult { dns: boolean; connect: boolean; auth: boolean; command: boolean; uname: string; os_release: string }
export interface EditAuthInput { trust_version?: string; host: string; ssh_port: number; credential_id: string; credential_updated_at: string; password?: string }
export interface EditAuthCheck {
  source: 'saved' | 'provided';
  method: 'publickey' | 'password';
  status: 'verified' | 'unreachable' | 'not_offered' | 'rejected' | 'additional_auth_required' | 'handshake_failed' | 'not_required' | 'command_failed';
}
export interface HostKeyCandidate { endpoint: string; algorithm: string; fingerprint: string }
export interface SSHTrust { endpoint: string | null; algorithm: string; fingerprint: string; version: string; confirmed: boolean }
export interface SSHTrustRequired { type: 'ssh_trust_confirmation_required'; node_id: string; trusted: SSHTrust; observed: HostKeyCandidate }
export interface ConfirmHostKeyInput extends HostKeyCandidate { expected_version: string }
export interface HostKeyConfirmation { node_id: string; trusted: SSHTrust }
export interface BootstrapInput { node_release: string; core: { type: 'xray' | 'sing-box'; version: string; api_address: string }; retry_of?: string }

export type NodeDDCoreVersion = '26.7.28' | '26.9.9' | '26.11.9';
export interface NodeDDInput {
  os_version: '12' | '13';
  target_disk: string;
  bootstrap: { node_release: string; core: { type: 'xray'; version: NodeDDCoreVersion; api_address: string } };
  confirm: true;
}
export interface NodeDDResumeInput { confirm: true; continue_without_backup?: true }

/** Committed global B usage and every historical Node contribution; no execution claim. */
export interface ClientTraffic {
  client_id: string;
  usage: {
    lifetime_uplink: DraftNumber;
    lifetime_downlink: DraftNumber;
    cycle_uplink: DraftNumber;
    cycle_downlink: DraftNumber;
    received_at: string;
  } | null;
  watermarks: {
    node_id: string;
    uplink_high_watermark: DraftNumber;
    downlink_high_watermark: DraftNumber;
    source: string;
    source_updated_at: string;
    received_at: string;
  }[];
}

// Safe facts for one explicit B-cycle reset; these are not current Node state.
export interface ClientResetResult {
  client_id: string;
  outcome: 'queued' | 'resetting' | 'synchronizing' | 'completed' | 'reset_failed' | 'sync_failed' | 'cancelled' | 'unknown';
  reset_committed: boolean | null;
  usage_present: boolean | null;
  sync: ClientTrafficSave['sync'] | null;
  error_code?: string;
}

/** Committed Node counters. Row write times do not prove collection freshness. */
export interface NodeTraffic {
  node_id: string;
  source: 'persisted_node_counters';
  read_at: string;
  node: { inbound_total: DraftNumber; outbound_total: DraftNumber; cycle_usage: DraftNumber; updated_at: string } | null;
  clients: DirectionalTraffic[];
  inbounds: DirectionalTraffic[];
  outbounds: DirectionalTraffic[];
}
export interface DirectionalTraffic {
  scope_id: string; uplink_total: DraftNumber; downlink_total: DraftNumber; cycle_usage: DraftNumber; updated_at: string;
}
export interface NodeResetReceipt {
  node_id: string;
  reset_committed: boolean | null;
  reset_epoch: string | null;
  node_cycle_usage: DraftNumber | null;
  execution: 'not_started' | 'complete' | 'unavailable' | 'partial' | 'error';
  enforcement: PolicyEnforcement | null;
  recovery: PolicyReceipt['recovery'];
  failure_phase: string;
}
export interface NodeResetResult {
  node_id: string;
  outcome: 'queued' | 'resetting' | 'completed' | 'reset_failed' | 'enforcement_failed' | 'cancelled' | 'unknown';
  received: NodeResetReceipt | null;
  transport_error?: string;
}

/** Only explicitly supplied mutable identity fields are sent to PATCH. */
export interface ClientPatch {
  name?: string;
  email?: string;
  vless_uuid?: string;
  hy2_auth?: string;
}
export interface ClientUpdate {
  client: GlobalClient;
  affected_node_ids: string[];
}

/** Committed central deletion and its complete prior Binding scope. */
export interface ClientDeleteReport {
  client_id: string;
  affected_node_ids: string[];
}
/** Center-generated matching REALITY keys; generation does not save or apply. */
export interface RealityKeyPair {
  private_key: string;
  public_key: string;
}

export interface RealityShortID {
  short_id: string;
}

/** One saved inbound and its derived bindings, atomically saved to another node. */
export interface CopyInboundInput {
 target_node_id: string;
 tag: string;
 port: number;
 default_outbound_id: string;
 binding_defaults: Record<string, boolean>;
}
export interface CopyInboundResult {
 draft: NodeDraft;
 inbound_id: string;
 bindings: NodeClientBinding[];
}

/** Copy one saved non-Relay outbound to a different node and save centrally. */
export interface CopyOutboundInput {
  target_node_id: string;
  tag: string;
  dependency_outbound_id: string;
  dialer_proxy_outbound_id: string;
  download_dialer_proxy_outbound_id?: string;
}
export interface CopyOutboundResult { draft: NodeDraft; outbound_id: string }

export interface StaticExportRequest {
  client_id: string;
  source?: 'applied' | 'saved_draft';
  format: 'raw' | 'base64' | 'xray_json';
  local_socks_port?: number | null;
  selection: { node_id: string; inbound_id: string; endpoint_source?: 'manual' | 'hostname_binding'; advertised: { host: string; port: number };
    tls: { server_name: string; reality_short_id?: string; pin_sha256?: string } }[];
}
export interface StaticExportReason { code: string; path?: string; message: string }
export interface StaticExportRow {
  node_id: string; inbound_id: string; protocol: string; label: string;
  source: { kind: 'applied' | 'saved_draft'; revision_id: string | null; draft_version: DraftNumber; recorded_at: string; read_at: string; unapplied: boolean } | null;
  endpoint: { advertised_host: string; advertised_port: DraftNumber; listen: string | null; listen_port: DraftNumber | null };
  identity: { changed_since_source: boolean | null; read_at: string };
  binding: { present: boolean; enabled: boolean; selected: boolean; read_at: string };
  center_b: { eligible: boolean | null; reason: string; expires_at: string | null; read_at: string };
  center_a: { quota_bytes: DraftNumber; usage_mode: string; read_at: string } | null;
  runtime: { state: 'unknown' | 'observed_allow' | 'observed_block' | 'source_mismatch' | 'unapplied'; revision_id: string | null; core_type: string | null; core_version: string | null; observed_at: string | null; read_at: string;
    node_a: { quota_bytes: DraftNumber; usage_mode: string; cycle_usage: DraftNumber; allowed: boolean } | null;
    client_b: { eligible: boolean; reason: string; expires_at: string | null } | null;
    decision: { inbound_allowed: boolean; client_allowed: boolean; reason: string } | null };
  status: 'exportable' | 'blocked' | 'unsupported'; reasons: StaticExportReason[]; uri: string | null;
}
export interface StaticExportResult { rows: StaticExportRow[]; artifact: { filename: string; media_type: string; content: string } | null }

export interface AllClientsExportRequest { clients: StaticExportRequest[] }
export interface AllClientsExportResult {
  clients: { client_id: string; entry_name: string | null; result: StaticExportResult }[];
  artifact: { filename: 'xui-all-clients.zip'; media_type: 'application/zip'; encoding: 'base64'; content: string } | null;
}

export interface TemplateSource { node_id: string; outbound_id: string; draft_version: number; saved_at: string }
interface TemplateMetadata { id: string; name: string; version: number; created_at: string; updated_at: string; environment: {name: string; value: string}[] }
export type TemplateView = TemplateMetadata & (
 { type: 'outbound'; schema_version: 'xui-outbound-template/v1'; protocol: 'freedom' | 'blackhole' | 'socks' | 'http' | 'hysteria2' | 'wireguard' | 'vless'; source: TemplateSource; references: {dependency_required: boolean; dialer_proxy_required: boolean; download_dialer_proxy_required: boolean} } |
 { type: 'inbound'; schema_version: 'xui-inbound-template/v1'; protocol: 'vless' | 'hysteria2'; source: {node_id: string; inbound_id: string; draft_version: number; saved_at: string}; references: {dialer_proxy_required: boolean} } |
 { type: 'node'; schema_version: 'xui-node-template/v1'; source: {node_id: string; draft_version: number; saved_at: string}; counts: {inbounds: number; outbounds: number} }
);
export type TemplateInput = {type: 'outbound'; name: string; source_node_id: string; source_outbound_id: string} | {type: 'inbound'; name: string; source_node_id: string; source_inbound_id: string} | {type: 'node'; name: string; source_node_id: string};
export type TemplateInstantiateInput = {target_node_id: string; tag: string; dependency_outbound_id: string; dialer_proxy_outbound_id: string; download_dialer_proxy_outbound_id?: string} | {type: 'inbound'; target_node_id: string; tag: string; port: number; default_outbound_id: string; dialer_proxy_outbound_id: string} | {type: 'node'; target_node_id: string; api_address: string; replace_document?: true};
export type TemplateInstantiateResult = {template_id: string; template_version: number; draft: NodeDraft} & ({outbound_id: string; inbound_id?: never; type?: never} | {inbound_id: string; outbound_id?: never; type?: never} | {type: 'node'; inbound_id?: never; outbound_id?: never});
export interface TemplateDeleteReport { template_id: string }

/** Original single-credential committed DELETE report. */
export interface CredentialDeleteReport { id: string }
export interface NodeDeleteReport { id: string }

/** Saved observations from the center DB. These never imply current online state. */
export interface SavedSection<T> { value: T; duration_ns: string; error: string | null }
export interface SavedSystem {
 cpu: { usage_percent: number; sample_interval_ms: number } | null;
 load: { load1: number; load5: number; load15: number } | null;
 memory: { total_bytes: string; available_bytes: string; used_bytes: string } | null;
 swap: { total_bytes: string; free_bytes: string; used_bytes: string } | null;
 disk: { path: string; total_bytes: string; free_bytes: string; used_bytes: string } | null;
 network: { name: string; received_bytes: string; sent_bytes: string }[] | null;
 uptime: { seconds: string } | null;
 kernel: { release: string } | null;
 unavailable: Record<string, string> | null;
}
export interface SavedXray {
 runtime: { pid: number; rss_bytes: string; started_at: string; exit_status: number } | null;
 version: string | null; automatic_restart_count: string | null;
 listeners: { protocol: string; address: string; port: number }[] | null;
 unavailable: Record<string, string> | null;
}
export interface SavedRunningConfig { source_revision_id: string; requested_revision_id: string; running_revision_id: string; core_type: string; core_version: string; runtime_state: string; status: string }
export interface SavedDirection { scope_id: string; uplink_total: string; downlink_total: string; cycle_usage: string; updated_at: string }
export interface SavedTraffic {
 node_id: string; source: string;
 node: { inbound_total: string; outbound_total: string; cycle_usage: string; updated_at: string } | null;
 clients: SavedDirection[] | null; inbounds: SavedDirection[] | null; outbounds: SavedDirection[] | null;
}
export interface SavedCertificate { profile_id: string; dns_names: string[] | null; not_after: string; last_result: { stage: string; outcome: string; time: string; failure_step: string } }
export interface SavedConfirmation {
 node_id: string; revision_id: string; core_type: string; core_version: string; observed_at: string; confirmed: boolean; reason: string;
 limits: { node_usage_mode: string; node_quota_bytes: string; node_cycle_usage: string; client_eligibilities: { client_id: string; eligible: boolean; reason: string; expires_at: string | null }[]; decisions: { scope: { type: string; id: string }; allowed: boolean; reason: string }[] } | null;
}
export interface SavedNodeACycle {
 node_id: string; reset_policy: ({ kind: 'fixed'; first_reset_at: string; interval_seconds: string } | { kind: 'daily' | 'weekly' | 'monthly'; first_reset_at: string }) | null;
 plan_id: string | null; next_reset_at: string | null; last_reset_at: string | null; last_committed_at: string | null;
 execution: 'pending' | 'complete' | 'partial' | 'unavailable' | null; failure_phase: string | null; observed_at: string;
}
export interface SavedXrayOnline {
 node_id: string; source: 'xray.stats.GetAllOnlineUsers'; revision_id: string;
 core_type: 'xray'; core_version: string; observed_at: string; client_ids: string[];
}
export interface SavedSingBoxInstanceTraffic {
 node_id: string; source: 'sing-box.clash.connections'; core_version: string; observed_at: string;
 upload_bytes: string; download_bytes: string;
}
export interface SavedSingBoxRuntime {
 node_id: string; source: 'sing_box'; core_version: string;
}
export interface SavedObservation {
 sing_box_instance_traffic?: SavedSection<SavedSingBoxInstanceTraffic | null> | null;
 sing_box_runtime?: SavedSection<SavedSingBoxRuntime | null>;
 xray_online?: SavedSection<SavedXrayOnline | null> | null;
 node_id: string; received_at: string; schema_version: string; request_id: string;
 system: SavedSection<SavedSystem>; xray: SavedSection<SavedXray>;
 running_config: SavedSection<SavedRunningConfig | null>; traffic: SavedSection<SavedTraffic>;
 certificates: SavedSection<SavedCertificate[] | null>;
 runtime_confirmation: SavedSection<SavedConfirmation | null> | null;
 node_a_cycle?: SavedSection<SavedNodeACycle | null> | null;
}
export interface SavedNodeDetail { node: NodeSummary; observation: SavedObservation | null; read_at: string }

export interface ObservedClientB { eligible: boolean; reason: '' | 'disabled' | 'expired' | 'quota_exhausted'; expires_at: string | null }
export interface ClientObservation {
  client_id: string;
  center_b: { value: ObservedClientB | null; unknown_reason: 'client_policy_missing' | null; read_at: string };
  nodes: Array<{
    node_id: string; node_alias: string; binding_enabled: boolean; value: ObservedClientB | null;
    unknown_reason: 'observation_missing' | 'confirmation_missing' | 'confirmation_unavailable' | 'no_live_window' | 'window_invalid' | 'limits_unconfirmed' | 'client_missing' | null;
    observed_at: string | null; received_at: string | null; read_at: string; comparison: 'same' | 'different' | 'unknown';
  }>;
}

export type SystemUpgradeMode = 'upgrade' | 'dist-upgrade';

export type NetworkTuningPreset = 'bbr-fq-tfo';

export const routeTuningKeys = [
  'net.core.default_qdisc', 'net.ipv4.tcp_congestion_control',
  'net.ipv4.tcp_wmem', 'net.ipv4.tcp_rmem', 'net.core.wmem_max', 'net.core.rmem_max',
  'net.ipv4.tcp_notsent_lowat', 'net.ipv4.tcp_mtu_probing', 'net.ipv4.tcp_slow_start_after_idle',
] as const;
export type RouteTuningSettings = Record<typeof routeTuningKeys[number], string>;
export type RouteTuningMode = 'direct' | 'proxy' | 'dnat';
export type RouteTuningWindow = { kind: 'small' | 'large' | 'unlimited' | 'unknown' } | { kind: 'exact'; bytes: number };
export interface RouteTuningHop { rtt_ms: number; loss_percent: number }
export interface RouteTuningNode { node_id: string; port_mbps: number; memory_mib: number; congestion: 'bbr' | 'cubic' }
export interface RouteTuningInput {
  mode: RouteTuningMode;
  client_mbps: number;
  client_window: RouteTuningWindow;
  first_hop: RouteTuningHop;
  server: RouteTuningNode;
  second_hop?: RouteTuningHop;
  relay?: RouteTuningNode;
}

export type RouteTuningDirection = 'client_to_server' | 'client_to_relay' | 'relay_to_server' | 'end_to_end';
export type RouteTuningRateSource = 'client' | 'relay' | 'server';
export interface RouteTuningLink extends RouteTuningHop {
  direction: RouteTuningDirection;
  mbps: number;
  bandwidth_limits: RouteTuningRateSource[];
  bdp_bytes: number;
}
export interface RouteTuningBuffer {
  link: RouteTuningDirection;
  bdp_bytes: number;
  max_bytes: number;
  limit: 'bdp' | 'memory' | 'maximum' | 'minimum';
}
export interface RouteTuningTarget {
  node_id: string;
  alias: string;
  address: string;
  role: 'relay' | 'server';
  send: RouteTuningBuffer | null;
  receive: RouteTuningBuffer | null;
  settings: RouteTuningSettings | null;
}
export interface RouteTuningFile {
  state: string;
  content_base64: string | null;
}
export interface RouteTuningRestorePlan {
  preview_id: string;
  original_task_id: string;
  node_id: string;
  alias: string;
  address: string;
  original_address: string;
  settings: RouteTuningSettings;
  persistence_path: string;
  original_file: RouteTuningFile;
}
export interface RouteTuningObservation {
  observed_at: string;
  kernel_release: string | null;
  values: Record<typeof routeTuningKeys[number], string | null>;
  complete: boolean;
}
export interface RouteTuningResult {
  node_id: string;
  alias: string;
  address: string;
  original_task_id?: string;
  settings: RouteTuningSettings;
  outcome: 'queued' | 'applied' | 'restored' | 'failed' | 'partial' | 'unknown';
  exit_code: number | null;
  before: RouteTuningObservation | null;
  after: RouteTuningObservation | null;
  persistence: { path: string; status: string; before: RouteTuningFile | null; after: RouteTuningFile | null };
  error_code?: string;
}
export interface RouteTuningPlan {
  preview_id: string;
  mode: RouteTuningMode;
  client_window: RouteTuningWindow;
  window_max_mbps: number | null;
  links: RouteTuningLink[];
  targets: RouteTuningTarget[];
  persistence_path: string;
}


export interface CleanupPackageID { name: string; architecture: string }
export interface CleanupSelection { services: string[]; packages: CleanupPackageID[] }
export interface CleanupRequest extends CleanupSelection { snapshot: string }
export interface CleanupPackage extends CleanupPackageID { version: string; status: string }
export interface CleanupService {
  id: string;
  load_state: string | null;
  active_state: string | null;
  sub_state: string | null;
  main_pid: number | null;
  result: string | null;
  unit_file_state: string | null;
  fragment_path: string | null;
  unit_file_exists: boolean | null;
  provided_by: CleanupPackage | null;
  stop_targets: string[];
}
export interface CleanupAction extends CleanupPackageID { action: 'remove' | 'install' | 'configure'; version: string }
export interface CleanupObservation {
  observed_at: string;
  source: 'systemctl/dpkg-query';
  complete: boolean;
  services: CleanupService[];
  packages: CleanupPackage[];
}
export interface CleanupPlan {
  node_id: string;
  selection: CleanupSelection;
  status: 'ready' | 'blocked' | 'unsupported';
  reasons: string[];
  before: CleanupObservation | null;
  apt_actions: CleanupAction[];
  snapshot: string | null;
}
export type TuningValues = Record<'net.core.default_qdisc' | 'net.ipv4.tcp_congestion_control' | 'net.ipv4.tcp_fastopen', string | null>;
export interface TuningObservation {
  observed_at: string;
  source: 'sysctl';
  kernel_release: string | null;
  values: TuningValues;
  complete: boolean;
}
export interface TuningPayload {
  node_id: string;
  preset: NetworkTuningPreset;
  settings: TuningValues;
  outcome: 'queued' | 'applied' | 'failed' | 'partial' | 'unknown';
  exit_code: number | null;
  before: TuningObservation | null;
  after: TuningObservation | null;
  persistence: {
    path: '/etc/sysctl.d/99-xui-network-tuning.conf';
    status: 'not_attempted' | 'verified' | 'failed' | 'unknown';
    before_content: string | null;
    after_content: string | null;
  };
  stages: Array<{ name: 'observe_before' | 'apply_runtime' | 'observe_after' | 'write_persistence' | 'read_persistence'; exit_code: number | null }>;
  error_code?: string;
}

export interface ClientCycle {
 client_id: string; reset_policy: FixedResetPolicy | null; plan_id: string | null; recent_plan_id: string | null;
 next_reset_at: string | null; last_reset_at: string | null; last_committed_at: string | null;
 last_cycle: { client_id: string; plan_id: string; reset_at: string; committed_at: string; usage_present: boolean;
   sync: ClientTrafficSave['sync'] | null; sync_recorded_at: string | null; sync_error: {code: string; message: string} | null } | null;
 last_failure: { client_id: string; plan_id: string; reset_at: string; attempted_at: string; reset_committed: boolean | null;
   phase: 'reset' | 'sync' | 'receipt'; code: string } | null;
 read_at: string;
}

export interface ProbeSelection {
  node_id: string; inbound_id: string; client_id: string;
  advertised: { host: string; port: number };
  tls: { server_name: string; reality_short_id?: string; pin_sha256?: string };
}
export interface ProbeResult {
  selection_version: string; node_id: string; inbound_id: string; client_id: string;
  advertised: { host: string; port: number }; revision_id: string; vantage: string;
  attempt_at: string; observed_at: string;
  state: 'success' | 'failed' | 'unavailable' | 'unsupported' | 'blocked' | 'stale'; reason: string;
}
export interface ProbeRecord { selection: ProbeSelection; version: string; next_due: string; attempt_at: string | null; result: ProbeResult | null }
export interface NodeHealthCard {
  node_id: string; alias: string; management: { state: string; observed_at: string | null };
  candidates: { inbound_id: string; label: string; client_ids: string[] }[];
  selections: ProbeRecord[];
}

/** Node counter receptions; each value is an exact persisted integer in B. */
export interface NodeTrafficHistoryQuery { from: string; to: string; limit: number; cursor?: string }
export interface NodeTrafficHistoryItem {
 sample_id: string;
 received_at: string;
 source: 'persisted_node_counters' | null;
 state: 'available' | 'traffic_error' | 'source_mismatch' | 'node_missing';
 node: { inbound_total: string; outbound_total: string; cycle_usage: string; updated_at: string } | null;
}
export interface NodeTrafficHistory {
 node_id: string; from: string; to: string; read_at: string;
 items: NodeTrafficHistoryItem[]; next_cursor: string | null;
}

/** Resource sections use the same safe saved-observation DTOs. */
export type HistoryResource = 'system' | 'xray' | 'xray_online';
export interface NodeResourceHistoryQuery extends NodeTrafficHistoryQuery { resource: HistoryResource }
export interface NodeResourceHistoryItem { sample_id: string; received_at: string; section: SavedSection<SavedSystem> | SavedSection<SavedXray> | SavedSection<SavedXrayOnline | null> | null }
export interface NodeResourceHistory {
 node_id: string; resource: HistoryResource; from: string; to: string; read_at: string;
 items: NodeResourceHistoryItem[]; next_cursor: string | null;
}

/** Original directional counters from persisted complete receptions. */
export type HistoryScope = 'client' | 'inbound' | 'outbound';
export interface NodeScopeHistoryQuery extends NodeTrafficHistoryQuery { scope: HistoryScope }
export interface ScopeHistoryRow { scope_id: string; uplink_total: string; downlink_total: string; cycle_usage: string; updated_at: string }
export interface NodeScopeHistoryItem {
 sample_id: string; received_at: string; source: 'persisted_node_counters' | null;
 state: 'available' | 'scope_unavailable' | 'traffic_error' | 'source_mismatch';
 rows: ScopeHistoryRow[] | null;
}
export interface NodeScopeHistory {
 node_id: string; scope: HistoryScope; from: string; to: string; read_at: string;
 items: NodeScopeHistoryItem[]; next_cursor: string | null;
}

/** Committed positive central B contributions, independent of current identity. */
export interface ClientTrafficHistoryQuery { from: string; to: string; limit: number; cursor?: string }
export interface ClientTrafficHistoryItem {
 event_id: string; client_id: string; node_id: string;
 uplink_delta: string; downlink_delta: string; source: string;
 source_updated_at: string; received_at: string;
}
export interface ClientTrafficHistory {
 from: string; to: string; history_migration_at: string; read_at: string;
 items: ClientTrafficHistoryItem[]; next_cursor: string | null;
}

export type { CloudflareProvider, CreateCloudflareProvider, CertificateHostname, CreateCertificateHostname, CertificateProfile, CreateCertificateProfile, CertificateStatus } from '../features/certificates/types';

/** Safe deployment information; the SecretCodec key and PEM contents are external. */
export interface ControllerEffectiveConfig {
  database_path: string;
  database_busy_timeout: string;
  http_enabled: boolean;
  http_bind_address: string;
  http_port: number;
  https_enabled: boolean;
  https_bind_address: string;
  https_port: number;
  https_certificate_file: string;
  https_private_key_file: string;
}
export interface ControllerRestorePreview {
  manifest: {
    format: 'xui-controller-v1';
    created_at: string;
    source_version: string;
    database_sha256: string;
    contains_sensitive_data: true;
    external_dependencies: string[];
  };
  source_config: ControllerEffectiveConfig;
  target_config: ControllerEffectiveConfig;
  compatible: true;
  key_check: string;
  verified_encrypted_rows: number;
}
export interface ControllerBackup { blob: Blob; filename: string }

export interface NodeBackup { blob: Blob; filename: string }
export interface NodeRestorePreview {
  target_node_id: string;
  package_sha256: string;
  compatible: true;
  members_verified: number;
  missing_interval_disclosure: string;
  manifest: {
    format: 'xui-node-v1'; node_id: string; created_at: string; cut_at: string; core_stopped_at: string;
    architecture: string; core_version: string; agent_version: string; cli_version: string; revision_id: string;
    contains_sensitive_data: true;
    entries: Array<{ name: string; path: string; purpose: string; mode: number; size: number; sha256: string }>;
    members: Array<{ client_id: string; inbound_id: string; protocol: string; stat_identity: string; authentication_sha256: string }>;
    layout: Record<string, unknown>;
  };
}
export interface NodeRestoreReceipt {
  restore_id: string; node_id: string; package_sha256: string; outcome: string; phase: string;
  database_installed: boolean; alignment_installed: boolean; agent_stopped: boolean;
  handlers_drained: boolean; owner_drained: boolean; database_closed: boolean;
  agent_pid_before: number; agent_pid_after: number; revision_id: string; core_boot_id: string;
  enforcement_complete: boolean; current_preserved: boolean; gap_after: string; original_directory: string;
  error_code?: string;
}

/** Safe Relay association; internal authentication and REALITY keys are omitted. */
export interface RelayConnection {
 landing_address: string; landing_listen: string; landing_port: number;
 reality_target: string; server_name: string; fingerprint: string; flow: string;
}
export interface RelayCreate extends RelayConnection {
 source_node_id: string; landing_node_id: string; source_inbound_ids: string[];
 mode: 'vless_raw_reality';
}
export interface RelayView {
 id: string; source_node_id: string; landing_node_id: string;
 mode: 'vless_raw_reality'; version: number; source_inbound_ids: string[];
 source_outbound_id: string; landing_inbound_id: string; landing_outbound_id: string;
 connection: RelayConnection; created_at: string; updated_at: string;
}
export interface RelayMutation {
 link: RelayView;
 saved: { node_id: string; draft_version: number; last_applied_revision: string; requires_push: boolean }[];
}

export interface CoreVersion { version: string; tag: string; source_commit: string; prerelease: boolean; release_id: number }
export type VersionedCore = 'xray' | 'sing-box';
export interface InstalledCoreFile {
  path: string;
  source: 'versioned' | 'loaded_xray';
  expected_version: string | null;
  actual_version: string | null;
  state: 'verified' | 'missing' | 'unconfirmed';
  sha256: string | null;
}
export interface InstalledCoreFiles {
  node_id: string;
  core: VersionedCore;
  architecture: 'amd64' | 'arm64';
  read_at: string;
  files: InstalledCoreFile[];
  legacy_xray_path: { state: 'resolved'; path: string } | { state: 'unconfirmed'; path: null } | null;
}
export interface CoreServiceLogs {
  node_id: string;
  core: VersionedCore;
  unit: 'xray.service' | 'sing-box.service';
  read_at: string;
  content: string;
}
export interface CoreVersions {
  versions: CoreVersion[];
  read_at: string;
  bootstrap?: Record<string, { node_release: string; available: boolean }>;
  management_update?: { node_release: string; source_node_release: string };
  management_updates?: { node_release: string; source_node_release: string; core_version: string }[];
}
export interface OfficialCoreVersions { repository: 'XTLS/Xray-core' | 'SagerNet/sing-box'; versions: { tag: string; prerelease: boolean; published_at: string; supported: boolean }[]; read_at: string }

/** Latest successfully registered central attempt; historical facts, not current execution. */
export interface ClientSync {
 client_id: string;
 center_b: ClientObservation['center_b'];
 current_target_node_ids: string[];
 last_attempt: {
  attempt_id: string; attempted_at: string;
  eligibility: {client_id: string; policy_id: string; eligible: boolean; reason: string; expires_at: string | null} | null;
  target_node_ids: string[] | null;
  sync: ClientTrafficSave['sync'] | null;
  sync_recorded_at: string | null;
  sync_error: {code: 'traffic.policy_sync_failed'; message: 'policy synchronization failed'} | null;
 } | null;
 eligibility_comparison: 'same' | 'different' | 'unknown';
 targets_comparison: 'same' | 'different' | 'unknown';
 read_at: string;
}

export type { DNSRecord, DNSRecords, DNSUpsertInput } from '../features/certificates/types';

/** The original HTTP response Blob; consumers save it without decoding JSON. */
export type DraftExportFormat = 'json' | 'yaml';
export type DraftImportFormat = 'json' | 'yaml';
export interface DraftExportAttachment { blob: Blob; filename: 'xui-node-draft.json' | 'xui-node-draft.yaml'; }
export interface CommandTemplateParameter {
  name: string; label: string; type: 'string' | 'integer'; required: boolean; secret: boolean; help: string;
}
export interface CommandTemplate {
  id: 'journal-unit' | 'https-basic-status'; version: '1' | '2'; name: string;
  parameters: CommandTemplateParameter[]; effect: string; output_policy: string;
}
export interface CommandTemplateInput { template_version: string; params: Record<string, string>; }
export interface CommandTemplatePreview {
  node_id: string; template_id: string; template_version: string; params: Record<string, string>;
  display_command: string; display_stdin: string; effect: string; output_policy: string;
  ssh_username: string;
}

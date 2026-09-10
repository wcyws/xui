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

/** Read-only kernel package available from a node's Debian package sources. */
export interface KernelPackage {
  name: string;
  version: string;
  architecture: string;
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

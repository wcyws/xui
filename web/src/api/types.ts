/**
 * REST DTO types consumed by the XUI web shell.
 *
 * These describe the shape of data the real backend will eventually serve over
 * REST. They are intentionally backend-agnostic: the mock layer
 * (`mockApiClient`) implements the `ApiClient` interface against in-memory
 * fixtures that conform to these types, and a real REST client can be dropped
 * in later behind the same interface without touching the UI.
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

/** coarse-grained health rollup shown on the Dashboard. */
export type NodeHealth = 'healthy' | 'degraded' | 'offline';

export interface NodeSummary {
  id: string;
  name: string;
  address: string;
  /** Region/zone label, opaque to the UI. */
  region: string;
  online: boolean;
  health: NodeHealth;
  /** Xray version string reported by the node, if any. */
  xrayVersion?: string;
  /** Active inbound count for quick display. */
  inboundCount: number;
  /** Most recent round-trip latency in ms, if measured. */
  latencyMs?: number;
  /** id of the most recent task touching this node, if any. */
  lastTaskId?: string;
}

export interface NodeDetail extends NodeSummary {
  /** Free-form notes, optional. */
  notes?: string;
  /** ISO-8601 timestamp of last successful contact, if any. */
  lastSeenAt?: string;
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

/** Aggregate counts for the Dashboard header. */
export interface DashboardSummary {
  nodeTotal: number;
  nodeOnline: number;
  nodeDegraded: number;
  nodeOffline: number;
  inboundTotal: number;
  runningTasks: number;
  /** Tasks that ended in failure within the recent window. */
  recentFailures: number;
  /** ISO-8601 timestamp this summary was generated. */
  generatedAt: string;
}

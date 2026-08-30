/**
 * In-memory fixtures for the mock ApiClient.
 *
 * These are static snapshots used to seed the mock store. The mock client
 * (`mockApiClient`) owns mutation + streaming behavior on top of these.
 */

import type {
  DashboardSummary,
  NodeDetail,
  NodeSummary,
  Task,
  TaskLogEntry,
  XrayConfigSnapshot,
} from './types';

/** Fixed "now" so fixtures are deterministic regardless of when tests read them. */
export const MOCK_NOW = '2026-08-07T09:00:00.000Z';

export const mockNodes: NodeSummary[] = [
  {
    id: 'node-sgp-01',
    alias: 'sgp-01',
    host: '203.0.113.10',
    sshPort: 22,
    credentialId: 'credential-sgp-01',
    createdAt: '2026-08-01T08:00:00.000Z',
    updatedAt: '2026-08-07T08:59:55.000Z',
  },
  {
    id: 'node-deu-02',
    alias: 'deu-02',
    host: '198.51.100.22',
    sshPort: 2222,
    credentialId: 'credential-deu-02',
    createdAt: '2026-08-02T08:00:00.000Z',
    updatedAt: '2026-08-07T08:58:10.000Z',
  },
  {
    id: 'node-use-03',
    alias: 'use-03',
    host: '192.0.2.50',
    sshPort: 2200,
    credentialId: 'credential-use-03',
    createdAt: '2026-08-03T08:00:00.000Z',
    updatedAt: '2026-08-07T07:12:44.000Z',
  },
];

/** Status-rich fixtures remain only for explicit mock detail/demo consumers. */
export const mockNodeDetails: Record<string, NodeDetail> = {
  'node-sgp-01': {
    ...mockNodes[0],
    name: 'sgp-01',
    address: '203.0.113.10',
    region: 'ap-southeast-1',
    online: true,
    health: 'healthy',
    xrayVersion: '1.8.24',
    inboundCount: 4,
    latencyMs: 38,
    lastTaskId: 'task-1001',
    notes: 'Primary egress for APAC.',
    lastSeenAt: '2026-08-07T08:59:55.000Z',
  },
  'node-deu-02': {
    ...mockNodes[1],
    name: 'deu-02',
    address: '198.51.100.22',
    region: 'eu-central-1',
    online: true,
    health: 'degraded',
    xrayVersion: '1.8.24',
    inboundCount: 3,
    latencyMs: 142,
    lastTaskId: 'task-1002',
    notes: 'Latency elevated; under investigation.',
    lastSeenAt: '2026-08-07T08:58:10.000Z',
  },
  'node-use-03': {
    ...mockNodes[2],
    name: 'use-03',
    address: '192.0.2.50',
    region: 'us-east-1',
    online: false,
    health: 'offline',
    xrayVersion: '1.8.23',
    inboundCount: 2,
    lastTaskId: 'task-1003',
    notes: 'Unreachable since last deploy.',
    lastSeenAt: '2026-08-07T07:12:44.000Z',
  },
};

export const mockXrayConfigs: Record<string, XrayConfigSnapshot> = {
  'node-sgp-01': {
    nodeId: 'node-sgp-01',
    xrayVersion: '1.8.24',
    inbounds: [
      { id: 'ib-1', protocol: 'vless', port: 443, tag: 'vless-in', enabled: true },
      { id: 'ib-2', protocol: 'vmess', port: 8443, tag: 'vmess-in', enabled: true },
      { id: 'ib-3', protocol: 'trojan', port: 8388, tag: 'trojan-in', enabled: false },
    ],
    outbounds: [
      { id: 'ob-1', tag: 'direct', protocol: 'freedom', enabled: true },
      { id: 'ob-2', tag: 'block', protocol: 'blackhole', enabled: true },
    ],
    ruleCount: 12,
    appliedAt: '2026-08-07T08:30:00.000Z',
    valid: true,
  },
  'node-deu-02': {
    nodeId: 'node-deu-02',
    xrayVersion: '1.8.24',
    inbounds: [
      { id: 'ib-1', protocol: 'vless', port: 443, tag: 'vless-in', enabled: true },
      { id: 'ib-2', protocol: 'vmess', port: 8443, tag: 'vmess-in', enabled: true },
    ],
    outbounds: [{ id: 'ob-1', tag: 'direct', protocol: 'freedom', enabled: true }],
    ruleCount: 8,
    appliedAt: '2026-08-07T08:10:00.000Z',
    valid: true,
  },
  'node-use-03': {
    nodeId: 'node-use-03',
    xrayVersion: '1.8.23',
    inbounds: [{ id: 'ib-1', protocol: 'vless', port: 443, tag: 'vless-in', enabled: true }],
    outbounds: [{ id: 'ob-1', tag: 'direct', protocol: 'freedom', enabled: true }],
    ruleCount: 5,
    appliedAt: '2026-08-07T06:45:00.000Z',
    valid: false,
  },
};

/** Helper to build a log entry quickly. */
const log = (
  seq: number,
  at: string,
  level: TaskLogEntry['level'],
  message: string,
): TaskLogEntry => ({ seq, at, level, message });

/**
 * A "live" task that the mock advances through phases for observers.
 * Starts mid-flight (running, 1 phase done) so the UI shows progress.
 */
export const mockRunningTask: Task = {
  id: 'task-1002',
  kind: 'xray_apply',
  target: 'node-deu-02',
  state: 'running',
  progress: 1,
  createdAt: '2026-08-07T08:57:00.000Z',
  updatedAt: '2026-08-07T08:59:30.000Z',
  phases: [
    {
      id: 'plan',
      label: 'Plan',
      status: 'succeeded',
      startedAt: '2026-08-07T08:57:05.000Z',
      endedAt: '2026-08-07T08:57:20.000Z',
    },
    {
      id: 'stage',
      label: 'Stage config',
      status: 'running',
      startedAt: '2026-08-07T08:59:30.000Z',
    },
    { id: 'apply', label: 'Apply', status: 'pending' },
    { id: 'verify', label: 'Verify', status: 'pending' },
  ],
  logs: [
    log(1, '2026-08-07T08:57:00.000Z', 'info', 'Task created for node-deu-02'),
    log(2, '2026-08-07T08:57:05.000Z', 'info', 'Planning config changes'),
    log(3, '2026-08-07T08:57:20.000Z', 'info', 'Plan complete: 1 inbound changed'),
    log(4, '2026-08-07T08:59:30.000Z', 'info', 'Staging new config on node'),
    log(5, '2026-08-07T08:59:31.000Z', 'warn', 'Node reported elevated latency (142ms)'),
  ],
};

/** A completed task used to demonstrate a finished/succeeded phase set. */
export const mockSucceededTask: Task = {
  id: 'task-1001',
  kind: 'xray_restart',
  target: 'node-sgp-01',
  state: 'succeeded',
  progress: 3,
  createdAt: '2026-08-07T08:20:00.000Z',
  updatedAt: '2026-08-07T08:25:00.000Z',
  phases: [
    {
      id: 'plan',
      label: 'Plan',
      status: 'succeeded',
      startedAt: '2026-08-07T08:20:05.000Z',
      endedAt: '2026-08-07T08:20:10.000Z',
    },
    {
      id: 'apply',
      label: 'Apply',
      status: 'succeeded',
      startedAt: '2026-08-07T08:21:00.000Z',
      endedAt: '2026-08-07T08:23:00.000Z',
    },
    {
      id: 'verify',
      label: 'Verify',
      status: 'succeeded',
      startedAt: '2026-08-07T08:23:05.000Z',
      endedAt: '2026-08-07T08:25:00.000Z',
    },
  ],
  logs: [
    log(1, '2026-08-07T08:20:00.000Z', 'info', 'Restart requested'),
    log(2, '2026-08-07T08:20:05.000Z', 'info', 'Planning'),
    log(3, '2026-08-07T08:21:00.000Z', 'info', 'Applying restart'),
    log(4, '2026-08-07T08:23:00.000Z', 'info', 'Restart applied'),
    log(5, '2026-08-07T08:23:05.000Z', 'info', 'Verifying health'),
    log(6, '2026-08-07T08:25:00.000Z', 'info', 'Health check passed'),
  ],
};

/** A failed task used to demonstrate the error presentation components. */
export const mockFailedTask: Task = {
  id: 'task-1003',
  kind: 'node_provision',
  target: 'node-use-03',
  state: 'failed',
  progress: 2,
  createdAt: '2026-08-07T07:00:00.000Z',
  updatedAt: '2026-08-07T07:12:44.000Z',
  phases: [
    {
      id: 'plan',
      label: 'Plan',
      status: 'succeeded',
      startedAt: '2026-08-07T07:00:05.000Z',
      endedAt: '2026-08-07T07:00:30.000Z',
    },
    {
      id: 'provision',
      label: 'Provision',
      status: 'failed',
      startedAt: '2026-08-07T07:05:00.000Z',
      endedAt: '2026-08-07T07:12:44.000Z',
      message: 'SSH handshake timed out after 3 attempts',
    },
    { id: 'verify', label: 'Verify', status: 'skipped' },
  ],
  logs: [
    log(1, '2026-08-07T07:00:00.000Z', 'info', 'Provision started'),
    log(2, '2026-08-07T07:05:00.000Z', 'info', 'Establishing SSH connection'),
    log(3, '2026-08-07T07:08:00.000Z', 'warn', 'First SSH attempt timed out, retrying'),
    log(4, '2026-08-07T07:10:30.000Z', 'warn', 'Second SSH attempt timed out, retrying'),
    log(5, '2026-08-07T07:12:44.000Z', 'error', 'SSH handshake timed out after 3 attempts'),
  ],
};

export const mockTasks: Task[] = [mockRunningTask, mockSucceededTask, mockFailedTask];

export const mockDashboardSummary: DashboardSummary = {
  state: 'ready',
  generatedAt: MOCK_NOW,
  source: {
    kind: 'persisted_node_snapshots',
    observedAt: MOCK_NOW,
  },
};

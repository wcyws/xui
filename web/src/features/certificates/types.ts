export interface CloudflareProvider {
  id: string; name: string; zone_id: string; has_token: boolean;
  created_at: string; updated_at: string;
}
export interface CreateCloudflareProvider { name: string; zone_id: string; token: string }
export interface CertificateHostname {
  id: string; node_id: string; provider_id: string; fqdn: string;
  created_at: string; updated_at: string;
}
export interface CreateCertificateHostname { node_id: string; provider_id: string; fqdn: string }
export interface CertificateProfile {
  id: string; name: string; hostname_id: string; node_id: string;
  ca_directory: string; account_email: string | null;
  certificate_path: string; private_key_path: string;
  created_at: string; updated_at: string;
}
export interface CreateCertificateProfile {
  name: string; hostname_id: string; ca_directory: string; account_email?: string;
  certificate_path: string; private_key_path: string;
}
export interface CertificateOperation {
  profile_id: string; node_id: string; policy_received_at: string;
  operation: string; trigger: string; started_at: string; ended_at: string | null;
  outcome: string; failure_phase?: string; failure_code?: string;
  acme_exit_code: unknown; skip_reason?: string;
  commit: null | {
    install_attempted: boolean; installed: boolean; files_restored: boolean | null;
    load_requested: boolean; loaded: boolean; revision_id?: string; core_boot_id?: string;
    failure_phase?: string; enforcement: unknown; runtime_recovery: unknown; file_recovery: unknown;
  };
}
export interface CertificateProfileObservation {
  profile_id: string; node_id: string; hostname: string; provider_id: string;
  ca_directory: string; certificate_path: string; private_key_path: string; received_at: string;
  last_operation: CertificateOperation | null; current_operation: CertificateOperation | null;
  last_check: CertificateOperation | null;
}
export interface CertificateStatus {
  node_id: string; saved_profiles: CertificateProfile[];
  installations: Array<{ profile_id: string; certificate_path: string; dns_names: string[] | null; not_after: string;
    last_result: { stage: string; outcome: string; time: string; failure_step: string } }> | null;
  installation_error: string | null;
  autonomy: { node_id: string; observed_at: string; profiles: CertificateProfileObservation[] } | null;
  autonomy_error: string | null; received_at: string | null; read_at: string; error_code: string | null;
}

export interface DNSRecord {
  id: string; name: string; type: string; content: string; ttl: number; proxied: boolean; proxiable: boolean;
}
export interface DNSRecords {
  node_id: string; provider_id: string; hostname_id: string; fqdn: string; zone_id: string; zone_name: string;
  records: DNSRecord[]; read_at: string;
}
export interface DNSUpsertInput {
  record_id?: string; type: 'A' | 'AAAA'; content: string; ttl: number; proxied: boolean;
}

export interface CFXHTTPPresetInput {
  hostname_id: string; profile_id: string; inbound_id: string; tag: string; listen: string; port: number;
  default_outbound_id: string; decryption: string; flow: string; path: string;
  mode: 'auto' | 'packet-up' | 'stream-up' | 'stream-one';
  alpn: string[]; min_version: string; max_version: string;
}
export interface CFXHTTPPreset {
  node_id: string; hostname_id: string; profile_id: string; fqdn: string;
  inbound: Record<string, unknown> & { id: string; tag: string; protocol: 'vless'; transport: Record<string, unknown> };
}

export interface HostnameBindingInput {
  hostname_id: string; profile_id: string; certificate_index: number;
}

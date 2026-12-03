import { useRef, useState } from 'react';
import { useApiClient } from '../api';
import { CertificatesManager } from '../features/certificates/CertificatesManager';

export function CertificatesPage() {
  const client = useApiClient();
  const [dnsRequestPending, setDNSRequestPending] = useState(false);
  const [bindingRequestPending, setBindingRequestPending] = useState(false);
  const [actionPending, setActionPending] = useState(false);
  const identity = useRef({client, key: 0});
  if (identity.current.client !== client) identity.current = {client, key: identity.current.key + 1};
  return <CertificatesManager key={identity.current.key} client={client}
    dnsRequestPending={dnsRequestPending} onDNSRequestPending={setDNSRequestPending}
    bindingRequestPending={bindingRequestPending} onBindingRequestPending={setBindingRequestPending}
    actionPending={actionPending} onActionPending={setActionPending} />;
}

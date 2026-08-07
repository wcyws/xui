/**
 * React binding for the ApiClient boundary.
 *
 * Components consume the client via `useApiClient()` and the data hooks in
 * `src/hooks`. The default provider is the mock client; swapping to a real
 * REST client is a one-line change at the provider site.
 */

import { createContext, useContext, useMemo, type ReactNode } from 'react';
import type { ApiClient } from './ApiClient';
import { mockApiClient } from './mockApiClient';

const ApiClientContext = createContext<ApiClient | null>(null);

export interface ApiProviderProps {
  children: ReactNode;
  /**
   * Optional override. Defaults to the mock client so the shell works
   * standalone. Real REST wiring passes a `restApiClient` here later.
   */
  client?: ApiClient;
}

export function ApiProvider({ children, client = mockApiClient }: ApiProviderProps) {
  const value = useMemo(() => client, [client]);
  return <ApiClientContext.Provider value={value}>{children}</ApiClientContext.Provider>;
}

export function useApiClient(): ApiClient {
  const client = useContext(ApiClientContext);
  if (!client) {
    throw new Error('useApiClient must be used within an <ApiProvider>');
  }
  return client;
}

/**
 * React binding for the ApiClient boundary.
 *
 * Components consume the client via `useApiClient()` and the data hooks in
 * `src/hooks`. The production default is an honest unavailable client until a
 * real REST client exists. Development, test, and demo callers can explicitly
 * pass another client.
 */

import { createContext, useContext, useMemo, type ReactNode } from 'react';
import type { ApiClient } from './ApiClient';
import { unavailableApiClient } from './unavailableApiClient';

const ApiClientContext = createContext<ApiClient | null>(null);

export interface ApiProviderProps {
  children: ReactNode;
  /**
   * Optional explicit injection. Defaults to the no-I/O unavailable client;
   * real REST or mock clients must be supplied by the caller.
   */
  client?: ApiClient;
}

export function ApiProvider({ children, client = unavailableApiClient }: ApiProviderProps) {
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

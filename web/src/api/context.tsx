/**
 * React binding for the ApiClient boundary.
 *
 * Components consume the client via `useApiClient()` and the data hooks in
 * `src/hooks`. The production default is the same-origin REST client.
 * Development, test, and demo callers can explicitly pass another client.
 */

import { createContext, useContext, useMemo, type ReactNode } from 'react';
import type { ApiClient } from './ApiClient';
import { restApiClient } from './restApiClient';

const ApiClientContext = createContext<ApiClient | null>(null);

export interface ApiProviderProps {
  children: ReactNode;
  /**
   * Optional explicit injection. Defaults to the production REST client.
   */
  client?: ApiClient;
}

export function ApiProvider({ children, client = restApiClient }: ApiProviderProps) {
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

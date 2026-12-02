// The URL carries the fleet filters and the row to return to across node tools.
export function fleetParams(source: URLSearchParams) {
  const next = new URLSearchParams();
  for (const key of ['q', 'status', 'row', 'y']) {
    const value = source.get(key);
    if (value) next.set(key, value);
  }
  return next;
}

export function nodeWorkspaceUrl(id: string, view: 'connection' | 'core' | 'results' | 'system' | 'detail', source: URLSearchParams) {
  const params = fleetParams(source);
  const path = '/nodes/' + encodeURIComponent(id);
  if (view === 'core' || view === 'system') {
    const query = params.toString();
    return path + (view === 'core' ? '/xray' : '/system') + (query ? '?' + query : '');
  }
  params.set(view === 'detail' ? 'detail' : 'node', id);
  if (view === 'results') params.set('tab', 'results');
  return '/nodes?' + params.toString();
}

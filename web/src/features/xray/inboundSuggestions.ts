export function availableTag(base: string, reserved: Iterable<string | undefined>) {
  const used = new Set(reserved);
  if (!base || !used.has(base)) return base;
  let index = 2;
  while (used.has(`${base}-${index}`)) index++;
  return `${base}-${index}`;
}

export function suggestedInboundPort(rows: readonly { port?: unknown }[], preferred?: unknown, apiAddress?: string) {
  const valid = (n: number) => Number.isInteger(n) && n >= 1 && n <= 65535;
  const ports = rows.map(row => Number(row.port)).filter(valid);
  const used = new Set(ports);
  const apiPort = apiAddress?.match(/:(\d+)$/)?.[1];
  if (apiPort) used.add(Number(apiPort));
  const source = Number(preferred);
  if (!valid(source) && !ports.length) return '';
  let candidate = valid(source) ? source : Math.max(...ports);
  for (let i = 0; i < 65535; i++) {
    if (!used.has(candidate)) return String(candidate);
    candidate = candidate % 65535 + 1;
  }
  return '';
}

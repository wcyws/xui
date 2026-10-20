import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { createServer } from 'vite';
import { parse, stringify } from 'lossless-json';

const vite = await createServer({ root: fileURLToPath(new URL('..', import.meta.url)),
  server: { middlewareMode: true }, optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom' });
try {
  const { appendWARPOutbound } = await vite.ssrLoadModule('/src/features/xray/warpFields.ts');
  const input = '[{"id":"outbound-1","tag":"kept","protocol":"wireguard","wireguard":{"private_key":"kept","mtu":1.00e+3},"unknown":9007199254740993123},{"id":"outbound-3","tag":"other","protocol":"freedom","freedom":{}}]';
  const prepared = { private_key: 'same-response', addresses: ['172.16.0.8/32'],
    peers: [{ public_key: 'response-peer', endpoint: 'response.example:2408' }],
    reserved: 'AQID', mtu: 1420, no_kernel_tun: true, domain_strategy: 'ForceIPv4v6' };
  const output = appendWARPOutbound(input, ' explicit tag ', prepared);
  const rows = parse(output);
  assert.deepEqual(rows.slice(0, 2), parse(input));
  assert.equal(rows[2].id, 'outbound-2'); assert.equal(rows[2].tag, ' explicit tag ');
  assert.equal(rows[2].protocol, 'wireguard');
  assert.equal(stringify(rows[2].wireguard), stringify(prepared));
  assert.ok(output.includes('9007199254740993123') && output.includes('1.00e+3'));
  assert.deepEqual(Object.keys(rows[2]), ['id', 'tag', 'protocol', 'wireguard']);
  console.log('WARP local mapping: PASS (ordinary first-free ID, explicit tag, appended typed arm, original ordered/lossless values)');
} finally {
  await vite.close();
}

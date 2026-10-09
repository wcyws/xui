import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { readFile, writeFile } from 'node:fs/promises';
import { resolve } from 'node:path';

const [mode, rootArgument, base = 'http://127.0.0.1:21978'] = process.argv.slice(2);
const root = resolve(rootArgument ?? '.local/static-links-1978/proof');
if (mode === 'prepare') {
  const result = spawnSync('/usr/local/go/bin/go', ['run', './tools/static-links-proof/prepare.go', root], { stdio: 'inherit' });
  process.exit(result.status ?? 1);
}
if (mode !== 'request') throw new Error('usage: node tools/static-links-proof/run.mjs prepare|request PRIVATE_ROOT [BASE_URL]');
// This initial probe intentionally requires the real, already applied source.
// The Worker extends this file with normal Node/SPA and real-client runners.
const request = JSON.parse(await readFile(resolve(root, 'request.json'), 'utf8'));
const expected = JSON.parse(await readFile(resolve(root, 'expected.json'), 'utf8'));
const response = await fetch(`${base}/api/v1/subscriptions/export`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(request) });
assert.equal(response.status, 200);
const envelope = await response.json();
assert.equal(envelope.ok, true);
const result = envelope.data;
assert.equal(result.rows.length, 2);
for (const row of result.rows) {
  assert.equal(row.node_id, expected.node_id);
  assert.equal(row.source.kind, expected.source);
  assert.equal(row.source.unapplied, false);
  assert.equal(row.status, 'exportable');
}
assert.equal(result.artifact.filename, expected.filename);
assert.equal(result.artifact.media_type, expected.media_type);
assert.equal(result.artifact.content, result.rows.map(row => row.uri).join('\n') + '\n');
assert.equal(result.artifact.content.charCodeAt(0) === 0xfeff, false);
await writeFile(resolve(root, 'response.json'), JSON.stringify(envelope, null, 2) + '\n', { mode: 0o600 });
await writeFile(resolve(root, expected.filename), result.artifact.content, { mode: 0o600 });
console.log('real HTTP rows/artifact byte contract: PASS; browser and real clients still required');

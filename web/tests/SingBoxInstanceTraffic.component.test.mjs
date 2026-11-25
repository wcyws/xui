import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { MemoryRouter } from 'react-router-dom';
import { createServer } from 'vite';

const vite = await createServer({
  root: fileURLToPath(new URL('..', import.meta.url)),
  server: { middlewareMode: true, hmr: false },
  optimizeDeps: { noDiscovery: true, include: [] },
  appType: 'custom',
});
const originalFetch = globalThis.fetch;
let renderer;
try {
  globalThis.IS_REACT_ACT_ENVIRONMENT = true;
  const { NodesPage } = await vite.ssrLoadModule('/src/pages/NodesPage.tsx');
  const { ApiProvider } = await vite.ssrLoadModule('/src/api/context.tsx');
  const { restApiClient } = await vite.ssrLoadModule('/src/api/restApiClient.ts');
  const firstAt = '2030-01-02T03:04:05Z';
  const proofDir = process.env.XUI_RUNTIME_VERSION_EVIDENCE;
  const captured = name => proofDir ? readFileSync(join(proofDir, name + '.get.json'), 'utf8') : null;
  const firstCapture = captured('fir-instance-failed');
  const target = firstCapture ? JSON.parse(firstCapture).data.node : { id: 'sing-box/one', alias: 'sing-box 节点', host: 'singbox.example', ssh_port: 22,
    credential_id: 'fixture', created_at: firstAt, updated_at: firstAt };
  const xray = { ...target, id: 'xray/two', alias: 'Xray 节点' };
  const section = (value, error = null) => ({ value, duration_ns: '1024', error });
  const instance = (upload_bytes, download_bytes, observed_at) => section({
    node_id: target.id, source: 'sing-box.clash.connections', core_version: '1.14.4',
    observed_at, upload_bytes, download_bytes,
  });
  const observation = (id, received_at) => ({
    node_id: id, received_at, schema_version: 'snapshot.xui/v1', request_id: 'saved-' + received_at,
    system: section({}), xray: section({}), running_config: section(null), certificates: section([]),
    runtime_confirmation: null,
    traffic: section({ node_id: '', source: '', node: null, clients: null, inbounds: null, outbounds: null }, 'section_failed'),
  });
  const firstReceived = '2030-01-02T03:04:08Z';
  let readAt = '2030-01-02T03:04:09Z';
  let latest = { ...observation(target.id, firstReceived),
    sing_box_instance_traffic: instance('244', '11387', firstAt) };
  let replayBody = null;
  const response = data => new Response(JSON.stringify({ ok: true, request_id: 'fixture', data }));
  globalThis.fetch = async (path, options) => {
    assert.equal(options.method, 'GET');
    if (path === '/api/v1/nodes') return response([target, xray]);
    if (path === '/api/v1/dashboard/nodes' || path === '/api/v1/credentials') return response([]);
    const node = [target, xray].find(entry => path === '/api/v1/nodes/' + encodeURIComponent(entry.id));
    assert.ok(node, path);
    assert.equal(options.cache, 'no-store');
    if (node === target && replayBody) return new Response(replayBody);
    return response({ node, observation: node === target ? latest : observation(xray.id, firstReceived), read_at: readAt });
  };
  const page = React.createElement(ApiProvider, { client: restApiClient },
    React.createElement(MemoryRouter, null, React.createElement(NodesPage)));
  await act(async () => { renderer = create(page); });
  const click = async label => {
    const button = renderer.root.findAllByType('button').find(entry => entry.children.join('') === label);
    assert.ok(button && !button.props.disabled, label);
    await act(async () => { button.props.onClick(); });
  };
  const content = entry => typeof entry === 'string' ? entry : entry.children.map(content).join('');
  const row = alias => renderer.root.findAllByType('tr').find(entry => entry.findAllByType('strong')
    .some(label => content(label) === alias)).findByProps({ 'aria-label': '代理业务用量' });
  const detail = () => renderer.root.findByProps({ 'aria-label': '节点已保存详情' });
  const update = async () => {
    await click('刷新节点列表');
    await click('重读已保存观察');
  };
  const assertBoth = (upload, download, sampled, received, historical = false) => {
    for (const view of [row(target.alias), detail()]) {
      const sample = view.findByProps({ 'aria-label': '内核实例流量' });
      const fields = sample.findAllByType('dt').map((term, index) =>
        [content(term), content(sample.findAllByType('dd')[index])]);
      assert.deepEqual(fields, [['内核实例上传', upload + ' B'], ['内核实例下载', download + ' B'], ['节点采样（UTC）', sampled]]);
      assert.equal(sample.findByType('time').props.dateTime, sampled);
      assert.ok(content(view).includes(received), 'center receive time must also be visible');
      assert.equal(content(view).includes('历史观察（超过 90 秒）'), historical);
    }
  };

  await click('详情 · ' + target.id);
  assertBoth('244', '11387', firstAt, firstReceived);
  assert.match(content(detail()), /采样时运行版本：sing-box 1\.14\.4/);
  assert.match(content(row(target.alias)), /持久流量段采集失败/);
  assert.doesNotMatch(content(row(xray.alias)), /内核实例/);

  const secondAt = '2030-01-02T03:04:35Z';
  const secondReceived = '2030-01-02T03:04:38Z';
  latest = { ...observation(target.id, secondReceived),
    sing_box_instance_traffic: instance('57472', '150943', secondAt) };
  readAt = '2030-01-02T03:04:39Z';
  await update();
  assertBoth('57472', '150943', secondAt, secondReceived);

  readAt = '2030-01-02T03:06:09Z';
  await update();
  assertBoth('57472', '150943', secondAt, secondReceived, true);
  for (const [upload, download] of [['0', '0'], ['9007199254740993', '9223372036854775807']]) {
    const sampled = '2030-01-02T03:06:05.123456789Z';
    const received = '2030-01-02T03:06:08.123456789Z';
    latest = { ...observation(target.id, received), sing_box_instance_traffic: instance(upload, download, sampled) };
    await update();
    assertBoth(upload, download, sampled, received);
  }
  for (const [sample, label] of [[null, '内核实例流量尚未采集'], [section(null, 'section_failed'), '内核实例流量采集失败']]) {
    latest.sing_box_instance_traffic = sample;
    await update();
    for (const view of [row(target.alias), detail()]) {
      assert.ok(content(view).includes(label));
      assert.doesNotMatch(content(view), /内核实例上传|内核实例下载/);
    }
    assert.match(content(detail()), /采样时运行版本：未取得/);
  }
  const runtime = section({ node_id: target.id, source: 'sing_box', core_version: '1.14.4' });
  const runtimeCase = (name, runtimeSection, instanceSection) => {
    replayBody = captured(name);
    const wire = replayBody ? JSON.parse(replayBody).data : {
      observation: { ...observation(target.id, firstReceived), sing_box_runtime: runtimeSection, sing_box_instance_traffic: instanceSection },
      read_at: '2030-01-02T03:06:09Z',
    };
    latest = wire.observation;
    readAt = wire.read_at;
  };
  const runtimeView = () => detail().findByProps({ 'aria-label': 'sing-box 运行版本观察' });
  for (const [name, sample, label] of [
    ['fir-instance-failed', section(null, 'section_failed'), '内核实例流量采集失败'],
    ['fir-instance-missing', null, '内核实例流量尚未采集'],
  ]) {
    runtimeCase(name, runtime, sample);
    await update();
    assert.match(content(detail()), /采样时运行版本：sing-box 1\.14\.4/);
    assert.match(content(runtimeView()), /采样时运行版本：sing-box 1\.14\.4/);
    assert.match(content(runtimeView()), /来源：独立受管运行观察/);
    assert.match(content(runtimeView()), /未记录节点采样时刻/);
    assert.equal(runtimeView().findAllByType('time').length, 0, 'no Node timestamp in runtime segment');
    assert.ok(content(detail()).includes(latest.received_at) && content(detail()).includes(readAt));
    assert.ok(content(detail()).includes(label));
    assert.doesNotMatch(content(detail()), /内核实例上传|内核实例下载/);
    assert.equal(content(detail()).includes('历史观察（超过 90 秒）'), Date.parse(readAt) - Date.parse(latest.received_at) > 90_000);
  }
  runtimeCase('fir-generation-conflict', section(null, 'generation_mismatch'), instance('9007199254741033', '61923', firstAt));
  await update();
  assert.match(content(runtimeView()), /采样时运行版本：未取得/);
  assert.match(content(runtimeView()), /代际不一致/);
  assert.match(content(runtimeView()), /实例流量观察：sing-box 1\.14\.4/);
  assert.ok(content(runtimeView()).includes(latest.sing_box_instance_traffic.value.observed_at));
  assertBoth(latest.sing_box_instance_traffic.value.upload_bytes, latest.sing_box_instance_traffic.value.download_bytes,
    latest.sing_box_instance_traffic.value.observed_at, latest.received_at, Date.parse(readAt) - Date.parse(latest.received_at) > 90_000);
  runtimeCase('fir-identity-missing', section(null, 'identity_unavailable'), instance('9007199254741033', '61923', firstAt));
  await update();
  assert.match(content(runtimeView()), /采样时运行版本：sing-box 1\.14\.4/);
  assert.match(content(runtimeView()), /来源：实例流量观察/);
  assert.match(content(runtimeView()), /节点归属不可确认/);
  runtimeCase('fir-identity-wrong-target', section(null, 'identity_unavailable'), section(null, 'section_failed'));
  await update();
  assert.match(content(runtimeView()), /采样时运行版本：未取得/);
  assert.match(content(runtimeView()), /节点归属不可确认/);
  runtimeCase('fir-runtime-failure', section(null, 'section_failed'), section(null, 'section_failed'));
  await update();
  assert.match(content(runtimeView()), /采样时运行版本：未取得/);
  assert.match(content(runtimeView()), /独立受管运行观察失败/);
  replayBody = null;
  latest = { ...observation(target.id, firstReceived), sing_box_runtime: runtime };
  await update();
  latest.sing_box_runtime = section({ ...runtime.value, node_id: xray.id });
  await update();
  assert.match(content(detail()), /详情读取失败/);
  assert.doesNotMatch(content(detail()), /采样时运行版本：sing-box/);
  delete latest.sing_box_runtime;
  const valid = instance('244', '11387', firstAt);
  for (const invalid of [{ node_id: xray.id }, { observed_at: '2030-02-30T03:04:05Z' }, { upload_bytes: 9007199254740993 },
    { upload_bytes: '-1' }, { download_bytes: '9223372036854775808' }, { download_bytes: undefined }]) {
    latest.sing_box_instance_traffic = { ...valid, value: { ...valid.value, ...invalid } };
    assert.equal((await restApiClient.getNodeDetail(target.id)).ok, false);
  }
  latest.sing_box_instance_traffic = { ...valid, value: { ...valid.value, node_id: xray.id } };
  await update();
  assert.match(content(row(target.alias)), /用量读取失败/);
  assert.match(content(detail()), /详情读取失败/);
  assert.doesNotMatch(content(detail()), /内核实例上传|内核实例下载/);
  console.log(`NodesPage normal list and detail: runtime source and time, generation and identity, exact instance totals, old/failed samples, target rejection PASS${proofDir ? ' (actual captured GET bodies replayed through REST)' : ''}`);
} finally {
  if (renderer) await act(async () => renderer.unmount());
  globalThis.fetch = originalFetch;
  await vite.close();
}

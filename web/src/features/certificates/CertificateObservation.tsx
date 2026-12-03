import { useEffect, useRef, useState } from 'react';
import { stringify } from 'lossless-json';
import type { ApiClient, ApiError } from '../../api';
import { ErrorBlock, Spinner } from '../../components';
import { stateLabel } from '../../components/taskLabels';
import type { CertificateOperation, CertificateStatus } from './types';

function yesNo(value: boolean) { return value ? '是' : '否'; }
function outcomeLabel(value: string) { return value === 'success' ? '成功' : stateLabel(value); }

function Operation({ title, value }: { title: string; value: CertificateOperation | null }) {
  return <details className="cert-disclosure">
    <summary>{title} · {value ? outcomeLabel(value.outcome) : '暂无记录'}</summary>
    {value && <>
      <dl className="kv cert-facts">
        <dt>操作</dt><dd>{value.operation === 'issue' ? '签发' : value.operation === 'renew' ? '续签' : value.operation}</dd>
        <dt>触发方式</dt><dd>{value.trigger === 'manual' ? '手动' : value.trigger === 'daily' ? '每日检查' : value.trigger}</dd>
        <dt>本次采用的策略时间</dt><dd>{value.policy_received_at}</dd>
        <dt>开始时间</dt><dd>{value.started_at}</dd>
        <dt>结束时间</dt><dd>{value.ended_at ?? '未知'}</dd>
        {value.skip_reason && <><dt>跳过原因</dt><dd>{value.skip_reason}</dd></>}
        {value.failure_code && <><dt>失败原因</dt><dd>{value.failure_code} · {value.failure_phase ?? '阶段未知'}</dd></>}
        <dt>ACME 退出状态</dt><dd>{value.acme_exit_code == null ? '暂无记录' : String(value.acme_exit_code)}</dd>
      </dl>
      {value.commit ? <>
        <dl className="kv cert-facts">
          <dt>尝试安装 / 已安装</dt><dd>{yesNo(value.commit.install_attempted)} / {yesNo(value.commit.installed)}</dd>
          <dt>请求加载 / 已加载</dt><dd>{yesNo(value.commit.load_requested)} / {yesNo(value.commit.loaded)}</dd>
          <dt>来源修订</dt><dd>{value.commit.revision_id || '暂无记录'}</dd>
          <dt>内核启动标识</dt><dd>{value.commit.core_boot_id || '暂无记录'}</dd>
          <dt>已恢复文件</dt><dd>{value.commit.files_restored === null ? '尚未尝试' : yesNo(value.commit.files_restored)}</dd>
        </dl>
        <details><summary>当次施限与恢复记录</summary><pre>{stringify(value.commit, null, 2)}</pre></details>
      </> : <p>该次操作暂无安装结果。</p>}
    </>}
  </details>;
}

function ProfileFacts({ facts, profileId, showId = false }: { facts: CertificateStatus; profileId: string; showId?: boolean }) {
  const installation = facts.installations?.find(i => i.profile_id === profileId);
  const policy = facts.autonomy?.profiles.find(p => p.profile_id === profileId && p.node_id === facts.node_id);
  return <div className="cert-observation-result">
    {showId && <h4>{policy?.hostname ? `${policy.hostname} · ${profileId}` : profileId}</h4>}
    <section aria-label="安装记录">
      <h4>安装记录</h4>
      {installation ? <dl className="kv cert-facts">
        <dt>节点证书文件</dt><dd>{installation.certificate_path}</dd>
        <dt>证书 DNS 名称</dt><dd>{installation.dns_names?.join(', ') || '无'}</dd>
        <dt>证书到期时间</dt><dd>{installation.not_after}</dd>
        <dt>最近安装阶段</dt><dd>{installation.last_result.stage === 'install' ? '安装' : stateLabel(installation.last_result.stage)}</dd>
        <dt>最近安装结果</dt><dd>{outcomeLabel(installation.last_result.outcome)}</dd>
        <dt>最近安装时间</dt><dd>{installation.last_result.time}</dd>
        {installation.last_result.failure_step && <><dt>安装失败步骤</dt><dd>{installation.last_result.failure_step}</dd></>}
      </dl> : !facts.installation_error && <p>{facts.installations === null ? '未取得节点安装记录。' : '此配置暂无安装记录。'}</p>}
    </section>
    <section aria-label="节点策略与操作">
      <h4>节点策略与操作</h4>
      {policy ? <>
        <dl className="kv cert-facts">
          <dt>节点收到策略时间</dt><dd>{policy.received_at}</dd>
        </dl>
        <details className="cert-disclosure"><summary>节点收到的策略内容</summary>
          <dl className="kv cert-facts">
            <dt>域名</dt><dd>{policy.hostname}</dd>
            <dt>服务商 ID</dt><dd>{policy.provider_id}</dd>
            <dt>CA 目录</dt><dd>{policy.ca_directory}</dd>
            <dt>证书路径</dt><dd>{policy.certificate_path}</dd>
            <dt>私钥路径</dt><dd>{policy.private_key_path}</dd>
          </dl>
        </details>
        <Operation title="最近一次签发或续签" value={policy.last_operation} />
        <Operation title="当前或已中断的操作" value={policy.current_operation} />
        <Operation title="最近一次每日检查或跳过记录" value={policy.last_check} />
      </> : !facts.autonomy_error && <p>{facts.autonomy === null ? '未取得节点自主管理状态。' : '此配置暂无节点收到的策略或操作记录。'}</p>}
    </section>
  </div>;
}

export function CertificateObservation({ client, nodeId, profileId }: { client: ApiClient; nodeId: string; profileId?: string }) {
  const [facts, setFacts] = useState<CertificateStatus | null>(null);
  const [error, setError] = useState<ApiError | null>(null);
  const [reading, setReading] = useState(false);
  const active = useRef(false);
  useEffect(() => {
    active.current = true;
    return () => { active.current = false; };
  }, []);

  async function read() {
    setReading(true);
    setError(null);
    setFacts(null);
    const response = await client.getCertificateStatus(nodeId);
    if (!active.current) return;
    if (response.ok) setFacts(response.value); else setError(response.error);
    setReading(false);
  }

  const ids = profileId ? [profileId] : [...new Set([
    ...(facts?.saved_profiles.map(p => p.id) ?? []),
    ...(facts?.installations?.map(p => p.profile_id) ?? []),
    ...(facts?.autonomy?.profiles.map(p => p.profile_id) ?? []),
  ])];
  return <section className="cert-action-panel" aria-label="节点证书观测">
    <div><button type="button" disabled={reading} onClick={() => void read()}>读取节点证书状态</button></div>
    {reading && <Spinner label="正在读取节点证书状态" />}
    {error && <ErrorBlock error={error} title="节点证书状态读取失败" />}
    {facts && <>
      <dl className="kv cert-facts" aria-label="本次读取时间">
        <dt>中心本次读取</dt><dd>{facts.read_at}</dd>
        <dt>中心收到节点观测</dt><dd>{facts.received_at ?? '尚未取得'}</dd>
        {facts.autonomy && <><dt>节点本次观测</dt><dd>{facts.autonomy.observed_at}</dd></>}
      </dl>
      {facts.error_code ? <p role="alert">节点证书状态读取失败（{facts.error_code}）</p> : <>
        {facts.installation_error && <p role="alert">读取安装记录失败（{facts.installation_error}）</p>}
        {facts.autonomy_error && <p role="alert">读取节点自主管理状态失败（{facts.autonomy_error}）</p>}
        {ids.map(id => <ProfileFacts key={id} facts={facts} profileId={id} showId={!profileId} />)}
        {!ids.length && <p>此节点暂无证书配置或对应的节点记录。</p>}
      </>}
    </>}
  </section>;
}

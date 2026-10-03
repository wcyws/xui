import type { SSHTrustRequired } from '../../api';

export function SSHTrustConfirmation({ challenge, busy, onConfirm, onCancel }: {
  challenge: SSHTrustRequired; busy: boolean; onConfirm: () => void; onCancel: () => void;
}) {
  return <section aria-label="SSH 信任确认">
    <h3>确认 SSH 主机密钥</h3>
    <p>请核对实际目标与指纹。此操作仅保存信任，之后仍需再次测试 SSH。</p>
    <dl>
      <dt>旧地址</dt><dd>{challenge.trusted.endpoint ?? '旧地址未记录'}</dd>
      <dt>旧算法</dt><dd>{challenge.trusted.algorithm}</dd>
      <dt>旧指纹</dt><dd className="mono">{challenge.trusted.fingerprint}</dd>
      <dt>新地址</dt><dd>{challenge.observed.endpoint}</dd>
      <dt>新算法</dt><dd>{challenge.observed.algorithm}</dd>
      <dt>新指纹</dt><dd className="mono">{challenge.observed.fingerprint}</dd>
    </dl>
    <button disabled={busy} onClick={onConfirm}>确认此主机密钥</button>{' '}
    <button disabled={busy} onClick={onCancel}>取消确认</button>
  </section>;
}

// SPDX-License-Identifier: GPL-3.0-only
// UUID and auth defaults adapted from MHSanaei/3x-ui 2730e4d, RandomUtil and ClientFormModal.
// Resource form and footer follow 1Panel 283ce138, ssh/certification/operate.
import { useState, type ReactNode } from 'react';
import type { CreateClientInput } from '../../api';
import { NodeFormModal } from '../nodes/NodeFormModal';

function uuid() {
  return 'xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx'.replace(/[xy]/g, c => {
    const nibble = crypto.getRandomValues(new Uint8Array(1))[0] % 16;
    return (c === 'x' ? nibble : (nibble & 3) | 8).toString(16);
  });
}

function newIdentity(): CreateClientInput {
  const alphabet = '0123456789abcdefghijklmnopqrstuvwxyz';
  const auth = Array.from(crypto.getRandomValues(new Uint32Array(16)), n => alphabet[n % alphabet.length]).join('');
  return { email: '', name: '', id: uuid(), vless_uuid: uuid(), hy2_auth: auth, xray_user_stat_identity: uuid() };
}

export function ClientCreateForm({ pending, feedback, onCancel, onCreate }: {
  pending: boolean;
  feedback: ReactNode;
  onCancel: () => void;
  onCreate: (input: CreateClientInput) => Promise<void>;
}) {
  const [input, setInput] = useState(newIdentity);
  const [nameEdited, setNameEdited] = useState(false);
  const [showAuth, setShowAuth] = useState(false);
  function field(key: keyof CreateClientInput, label: string) {
    const secret = key === 'vless_uuid' || key === 'hy2_auth';
    return <label>{label}
      <input aria-label={label} type={secret && !showAuth ? 'password' : 'text'} autoComplete={secret ? 'new-password' : 'off'}
        placeholder={key === 'email' ? '例如 user@example.com' : undefined} required value={input[key]}
        onChange={event => {
          const value = event.target.value;
          if (key === 'name') setNameEdited(true);
          setInput(previous => ({ ...previous, [key]: value,
            ...(key === 'email' && !nameEdited ? { name: value.split('@')[0] } : {}) }));
        }} />
    </label>;
  }

  return <NodeFormModal open title="创建用户" headingId="create-client-title" submitting={pending} onCancel={onCancel}
    save={<button type="submit" className="button-primary" form="create-client" disabled={pending || Object.values(input).some(value => !value.trim())}>创建用户</button>}>
    <form id="create-client" aria-label="创建身份" onSubmit={event => { event.preventDefault(); if (!pending) return onCreate(input); }}>
      <fieldset className="client-fields" disabled={pending}>
        {field('email', '显示邮箱')}{field('name', '显示名称')}
      </fieldset>
      <details className="editor-group">
        <summary>身份与协议设置</summary>
        <fieldset className="client-fields" disabled={pending}>
          {field('id', '客户端 ID')}{field('xray_user_stat_identity', 'Xray 统计标识')}
          {field('vless_uuid', 'VLESS UUID')}{field('hy2_auth', 'HY2 认证')}
        </fieldset>
        <button type="button" aria-pressed={showAuth} onClick={() => setShowAuth(!showAuth)}>{showAuth ? '隐藏认证' : '显示认证'}</button>
      </details>
      <p className="muted">创建后仅保存到中心。需要在节点使用时，请绑定节点并下发。</p>
      {feedback}
    </form>
  </NodeFormModal>;
}

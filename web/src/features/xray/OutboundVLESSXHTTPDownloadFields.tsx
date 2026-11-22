import { XHTTPField, InboundXMUXFields } from './InboundXMUXFields';
import { FinalMaskPresence, InboundFinalMaskLists } from './InboundFinalMaskLists';
import { InboundFinalMaskQUICFields } from './InboundFinalMaskQUICFields';
import { SockoptValueFields } from './SockoptFields';
import { readFinalMaskValue } from './finalMaskFields';
import { outboundVLESSTLSGroups } from './outboundVLESSTLSFields';
import { vlessRealityFields } from './outboundVLESSRealityFields';
import { downloadEndpointFields, downloadXHTTPGroups, readDownloadObjects, type DownloadEdit } from './outboundVLESSXHTTPDownloadFields';
import { originalValue, type FieldDefinition, type FieldEdit, type FieldEdits } from './xhttpFields';
import type { Row } from './finalMaskFields';

export function OutboundVLESSXHTTPDownloadFields({
  endpoint,
  edit,
  onChange,
}: {
  endpoint: Row;
  edit: DownloadEdit;
  onChange: (edit: DownloadEdit) => void;
}) {
  const o = readDownloadObjects(endpoint);
  const fields = (defs: FieldDefinition[], original: Row, edits: FieldEdits, change: (name: string, value: FieldEdit) => void) => (
    <div className="xhttp-fields">
      {defs.map((d) => (
        <XHTTPField key={d.name} definition={d} original={original} edit={edits[d.name]} onChange={(v) => change(d.name, v)} />
      ))}
    </div>
  );
  const change = (group: 'endpoint' | 'xhttp' | 'security' | 'tls' | 'reality' | 'xmux') => (name: string, value: FieldEdit) =>
    onChange({ ...edit, [group]: { ...edit[group], [name]: value } });
  return (
    <details className="xhttp-group" aria-label="独立 XHTTP 下载">
      <summary>独立下载连接</summary>
      <p className="muted">
        设置独立下载端点，复用父连接的会话和账户。父配置使用 stream-one 时不能启用独立下载。保留将沿用已保存值。
      </p>
      <FinalMaskPresence
        name="download_settings"
        original={endpoint}
        action={edit.action}
        onChange={(action) => onChange({ ...edit, action })}
      />
      {edit.action === 'use' ? (
        <>
          <section aria-label="下载端点">{fields(downloadEndpointFields, o.download, edit.endpoint, change('endpoint'))}</section>
          <p className="muted">传输类型（固定）：xhttp</p>
          <section aria-label="下载 XHTTP">
            <FinalMaskPresence
              name="XHTTP"
              original={o.transport}
              action={edit.xhttpAction}
              onChange={(xhttpAction) => onChange({ ...edit, xhttpAction })}
            />
            {edit.xhttpAction === 'use'
              ? downloadXHTTPGroups.map((g) => (
                  <details className="xhttp-group" key={g.title}>
                    <summary>{g.title}</summary>
                    {fields(g.fields, o.xhttp, edit.xhttp, change('xhttp'))}
                  </details>
                ))
              : null}
          </section>
          <details className="xhttp-group" aria-label="下载安全设置">
            <summary>下载安全设置</summary>
            <FinalMaskPresence
              name="security"
              original={o.download}
              action={edit.securityAction}
              onChange={(securityAction) => onChange({ ...edit, securityAction })}
            />
            {edit.securityAction === 'use' ? (
              <>
                <div className="xhttp-field">
                  <label>
                    类型
                    <select
                      aria-label="类型操作"
                      value={edit.security.Kind.action}
                      onChange={(event) =>
                        change('security')('Kind', { ...edit.security.Kind, action: event.target.value as FieldEdit['action'] })
                      }
                    >
                      <option value="keep">保留原值</option>
                      <option value="set">设置新值</option>
                      <option value="unset">取消设置</option>
                    </select>
                  </label>
                  <span className="muted">
                    原值： <code>{originalValue(o.security, 'Kind')}</code>
                  </span>
                  {edit.security.Kind.action === 'set' ? (
                    <label>
                      安全类型
                      <select
                        aria-label="类型值"
                        value={edit.security.Kind.text}
                        onChange={(event) => change('security')('Kind', { ...edit.security.Kind, text: event.target.value })}
                      >
                        <option value="" disabled>
                          请选择安全方式
                        </option>
                        <option value="none">none</option>
                        <option value="tls">TLS</option>
                        <option value="reality">REALITY</option>
                      </select>
                    </label>
                  ) : null}
                </div>
                <p className="muted">
                  请选择安全类型并维护对应对象。切换类型会保留两种对象，不会生成账户或指纹。
                </p>
                <section aria-label="下载 TLS">
                  <FinalMaskPresence
                    name="TLS"
                    original={o.security}
                    action={edit.tlsAction}
                    onChange={(tlsAction) => onChange({ ...edit, tlsAction })}
                  />
                  {edit.tlsAction === 'use'
                    ? outboundVLESSTLSGroups.map((g) => (
                        <details className="xhttp-group" key={g.title}>
                          <summary>{g.title}</summary>
                          {fields(g.fields, o.tls, edit.tls, change('tls'))}
                        </details>
                      ))
                    : null}
                </section>
                <section aria-label="下载 REALITY">
                  <FinalMaskPresence
                    name="Reality"
                    original={o.security}
                    action={edit.realityAction}
                    onChange={(realityAction) => onChange({ ...edit, realityAction })}
                  />
                  {edit.realityAction === 'use' ? fields(vlessRealityFields, o.reality, edit.reality, change('reality')) : null}
                </section>
              </>
            ) : null}
          </details>
          <details className="xhttp-group" aria-label="下载 Sockopt">
            <summary>下载套接字选项</summary>
            <p className="muted">
              父配置 sockopt.penetrate=true 时，内核拨号会替换整个下载套接字对象。两个对象仍按原输入保存。
            </p>
            <SockoptValueFields container={o.download} edit={edit.sockopt} onChange={(sockopt) => onChange({ ...edit, sockopt })} />
          </details>
          <details className="xhttp-group" aria-label="下载 FinalMask">
            <summary>下载 FinalMask</summary>
            <FinalMaskPresence
              name="final_mask"
              original={o.download}
              action={edit.finalMask.action}
              onChange={(action) => onChange({ ...edit, finalMask: { ...edit.finalMask, action } })}
            />
            {edit.finalMask.action === 'use' ? (
              <>
                {(['tcp', 'udp'] as const).map((name) => (
                  <InboundFinalMaskLists
                    key={name}
                    name={name}
                    original={readFinalMaskValue(o.download.final_mask).mask}
                    edit={edit.finalMask[name]}
                    onChange={(value) => onChange({ ...edit, finalMask: { ...edit.finalMask, [name]: value } })}
                  />
                ))}
                <InboundFinalMaskQUICFields
                  originals={readFinalMaskValue(o.download.final_mask)}
                  edit={edit.finalMask.quic}
                  onChange={(quic) => onChange({ ...edit, finalMask: { ...edit.finalMask, quic } })}
                />
              </>
            ) : null}
          </details>
          <section aria-label="下载 XMUX">
            <FinalMaskPresence
              name="xmux"
              original={o.download}
              action={edit.xmuxAction}
              onChange={(xmuxAction) => onChange({ ...edit, xmuxAction })}
            />
            {edit.xmuxAction === 'use' ? (
              <InboundXMUXFields original={o.xmux} edits={edit.xmux} side="outbound" onChange={change('xmux')} />
            ) : null}
          </section>
        </>
      ) : null}
    </details>
  );
}

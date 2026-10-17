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
    <details className="xhttp-group" aria-label="Independent XHTTP download">
      <summary>Independent download connection</summary>
      <p className="muted">
        Use a separate explicit download endpoint. It reuses the parent session and account. Parent stream-one cannot use independent
        download. Keep leaves saved values unchanged.
      </p>
      <FinalMaskPresence
        name="download_settings"
        original={endpoint}
        action={edit.action}
        onChange={(action) => onChange({ ...edit, action })}
      />
      {edit.action === 'use' ? (
        <>
          <section aria-label="Download endpoint">{fields(downloadEndpointFields, o.download, edit.endpoint, change('endpoint'))}</section>
          <p className="muted">transport.Kind (fixed): xhttp</p>
          <section aria-label="Download XHTTP">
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
          <details className="xhttp-group" aria-label="Download security">
            <summary>Download security</summary>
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
                    Kind
                    <select
                      aria-label="Kind action"
                      value={edit.security.Kind.action}
                      onChange={(event) =>
                        change('security')('Kind', { ...edit.security.Kind, action: event.target.value as FieldEdit['action'] })
                      }
                    >
                      <option value="keep">Keep original</option>
                      <option value="set">Set value</option>
                      <option value="unset">Unset</option>
                    </select>
                  </label>
                  <span className="muted">
                    Original: <code>{originalValue(o.security, 'Kind')}</code>
                  </span>
                  {edit.security.Kind.action === 'set' ? (
                    <label>
                      Security kind
                      <select
                        aria-label="Kind value"
                        value={edit.security.Kind.text}
                        onChange={(event) => change('security')('Kind', { ...edit.security.Kind, text: event.target.value })}
                      >
                        <option value="" disabled>
                          Select security
                        </option>
                        <option value="none">none</option>
                        <option value="tls">TLS</option>
                        <option value="reality">REALITY</option>
                      </select>
                    </label>
                  ) : null}
                </div>
                <p className="muted">
                  Choose security and explicitly maintain its matching object. Kind changes keep both objects. No account or fingerprint is
                  generated.
                </p>
                <section aria-label="Download TLS">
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
                <section aria-label="Download REALITY">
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
          <details className="xhttp-group" aria-label="Download Sockopt">
            <summary>Download socket options</summary>
            <p className="muted">
              Parent sockopt.penetrate=true replaces this entire socket object when Core dials. Both saved objects remain as authored.
            </p>
            <SockoptValueFields container={o.download} edit={edit.sockopt} onChange={(sockopt) => onChange({ ...edit, sockopt })} />
          </details>
          <details className="xhttp-group" aria-label="Download FinalMask">
            <summary>Download FinalMask</summary>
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
          <section aria-label="Download XMUX">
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

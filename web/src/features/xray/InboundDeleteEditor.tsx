import { useEffect, useMemo, useState } from 'react';
import type { DraftView } from '../../api';
import { readXHTTPInbounds, type XHTTPInbound } from './xhttpFields';
import { checkInboundDeletion, isInboundDeleteCandidate } from './inboundDeleteFields';

export function InboundDeleteEditor({ nodeId, inboundsText, nodeClients, disabled, onSubmit }: {
  nodeId: string; inboundsText: string; nodeClients: DraftView['node_clients']; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [opened, setOpened] = useState<{ nodeId: string; text: string } | null>(null);
  const result = useMemo(() => {
    try { return { rows: readXHTTPInbounds(inboundsText), error: null }; }
    catch (cause) { return { rows: [], error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [inboundsText]);
  useEffect(() => { setOpened(null); }, [nodeId, inboundsText, disabled]);
  const current = opened && opened.nodeId === nodeId && opened.text === inboundsText && !disabled;
  return <section className="inbound-xhttp" aria-label="Inbound deletion">
    <h3>Delete inbound</h3>
    <p className="muted">Delete one VLESS or Hysteria2 configuration from this node's local Draft. Save Draft separately. Saving or compiling does not close the running listener; explicit Push is required to apply saved state.</p>
    {result.error ? <p role="alert" className="draft-edit-error">Cannot delete inbound: {result.error} Original JSON is kept.</p> : null}
    <button type="button" disabled={disabled || !result.rows.some(isInboundDeleteCandidate)}
      onClick={() => setOpened({ nodeId, text: inboundsText })}>Delete inbound</button>
    {current && !result.error ? <DeleteForm nodeId={nodeId} rows={result.rows} nodeClients={nodeClients}
      onCancel={() => setOpened(null)} onSubmit={(text) => { onSubmit(text); setOpened(null); }} /> : null}
  </section>;
}

function DeleteForm({ nodeId, rows, nodeClients, onCancel, onSubmit }: {
  nodeId: string; rows: XHTTPInbound[]; nodeClients: DraftView['node_clients']; onCancel: () => void; onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [confirming, setConfirming] = useState(false);
  const check = useMemo(() => selected === '' ? null : checkInboundDeletion(rows, Number(selected)), [rows, selected]);
  const related = check ? nodeClients.filter((client) => client.Binding.InboundIDs?.includes(check.target.id)) : [];
  return <div role="dialog" aria-label="Delete inbound" className="inbound-xhttp-form">
    <p>Node: <code>{nodeId}</code></p>
    <label>Existing local inbound
      <select aria-label="Local inbound delete target" value={selected}
        onChange={(event) => { setSelected(event.target.value); setConfirming(false); }}>
        <option value="">Select one existing inbound</option>
        {rows.map((row, index) => isInboundDeleteCandidate(row)
          ? <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option> : null)}
      </select>
    </label>
    {check ? <section aria-label="Related saved Bindings">
      <h4>Related saved Bindings for <code>{check.target.id}</code></h4>
      <p className="muted">This is the already-read central view, not an atomic snapshot of this deletion. No matches do not guarantee there are no current references.</p>
      {related.length ? <ul>{related.map((client, index) => <li key={index}>
        Client <code>{client.ClientID}</code> · Enabled: {String(client.Binding.Enabled)} · references this inbound ID.
      </li>)}</ul> : <p>No matching Bindings in the already-read view.</p>}
      <p>Deleting configuration does not revoke the identity or change any Binding, including disabled ones. Reusing the same inbound ID will match remaining associations.</p>
      <p>Use Open Clients below, select this Client and Node, explicitly uncheck this inbound ID and Save Binding with the complete remaining IDs and original Enabled value. The last ID can be saved as an empty selection; the Binding row remains. Unassigning the whole Node is a separate action.</p>
      <p>You can update Bindings before Save Draft, or save the Draft first and remove the Unavailable inbound in Clients. Enabled references to missing inbounds fail Compile; a successful Compile does not clear disabled references.</p>
    </section> : null}
    {check?.issues.length ? <div role="alert" className="draft-edit-error">Cannot delete inbound. Original JSON is kept.
      <ul>{check.issues.map((issue) => <li key={issue}>{issue}</li>)}</ul>
    </div> : null}
    {confirming && check && !check.issues.length ? <div role="group" aria-label="Confirm inbound deletion">
      <p>Node: <code>{nodeId}</code>. Delete only <code>{check.target.id}</code> · <code>{check.target.tag}</code> · {check.target.protocol} from the local Draft? This is unsaved. Bindings remain unchanged. Save Draft separately, then explicit Push to apply.</p>
      <button type="button" onClick={() => onSubmit(check.remove())}>Confirm inbound deletion to local Draft</button>
    </div> : <button type="button" disabled={!check || !!check.issues.length}
      onClick={() => setConfirming(true)}>Review inbound deletion</button>}
    <button type="button" onClick={onCancel}>Cancel inbound deletion</button>
  </div>;
}

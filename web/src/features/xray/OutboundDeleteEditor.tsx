import { useEffect, useMemo, useState } from 'react';
import { checkOutboundDeletion, isDeleteProtocol, readDeleteInputs } from './outboundDeleteFields';

export function OutboundDeleteEditor({ nodeId, inboundsText, outboundsText, disabled, onSubmit }: {
  nodeId: string; inboundsText: string; outboundsText: string; disabled: boolean; onSubmit: (text: string) => void;
}) {
  const [opened, setOpened] = useState<{ nodeId: string; inboundsText: string; outboundsText: string } | null>(null);
  const result = useMemo(() => {
    try { return { inputs: readDeleteInputs(inboundsText, outboundsText), error: null }; }
    catch (cause) { return { inputs: null, error: cause instanceof Error ? cause.message : String(cause) }; }
  }, [inboundsText, outboundsText]);
  useEffect(() => { setOpened(null); }, [nodeId, inboundsText, outboundsText, disabled]);
  const current = opened && opened.nodeId === nodeId && opened.inboundsText === inboundsText && opened.outboundsText === outboundsText && !disabled;
  return <section className="inbound-xhttp" aria-label="Outbound deletion">
    <h3>Delete outbound</h3>
    <p className="muted">Delete one ordinary outbound from this node's local Draft. Save Draft separately; explicit Push is required for runtime changes. The implicit default outbound may change: Normalize sorts by tag and ID, and Xray uses the first outbound. You can select a retained outbound explicitly in Inbound basic fields. Raw/opaque references remain your responsibility.</p>
    {result.error ? <p role="alert" className="draft-edit-error">Cannot delete outbound: {result.error} Original JSON is kept.</p> : null}
    <button type="button" disabled={disabled || !result.inputs?.outbounds.some(isDeleteProtocol)}
      onClick={() => setOpened({ nodeId, inboundsText, outboundsText })}>Delete outbound</button>
    {current && result.inputs ? <DeleteForm nodeId={nodeId} inputs={result.inputs} onCancel={() => setOpened(null)}
      onSubmit={(text) => { onSubmit(text); setOpened(null); }} /> : null}
  </section>;
}

function DeleteForm({ nodeId, inputs, onCancel, onSubmit }: {
  nodeId: string; inputs: ReturnType<typeof readDeleteInputs>; onCancel: () => void; onSubmit: (text: string) => void;
}) {
  const [selected, setSelected] = useState('');
  const [confirming, setConfirming] = useState(false);
  const check = useMemo(() => selected === '' ? null : checkOutboundDeletion(inputs, Number(selected)), [inputs, selected]);
  return <div role="dialog" aria-label="Delete outbound" className="inbound-xhttp-form">
    <label>Existing local outbound
      <select aria-label="Local outbound delete target" value={selected}
        onChange={(event) => { setSelected(event.target.value); setConfirming(false); }}>
        <option value="">Select one existing outbound</option>
        {inputs.outbounds.map((row, index) => isDeleteProtocol(row)
          ? <option key={index} value={String(index)}>{row.id} · {row.tag} · {row.protocol}</option> : null)}
      </select>
    </label>
    {check?.issues.length ? <div role="alert" className="draft-edit-error">
      Cannot delete outbound. Original JSON is kept.
      <ul>{check.issues.map((issue) => <li key={issue}>{issue}</li>)}</ul>
    </div> : null}
    {confirming && check && !check.issues.length ? <div role="group" aria-label="Confirm outbound deletion">
      <p>Node: <code>{nodeId}</code>. Delete only <code>{check.target.id}</code> · <code>{check.target.tag}</code> · {check.target.protocol} from the local Draft? This is unsaved. Use Save Draft separately, then explicit Push for runtime changes.</p>
      <button type="button" onClick={() => onSubmit(check.remove())}>Confirm deletion to local Draft</button>
    </div> : <button type="button" disabled={!check || !!check.issues.length}
      onClick={() => setConfirming(true)}>Review outbound deletion</button>}
    <button type="button" onClick={onCancel}>Cancel outbound deletion</button>
  </div>;
}

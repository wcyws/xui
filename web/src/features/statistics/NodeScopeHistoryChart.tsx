import type { NodeScopeHistory, ScopeHistoryRow } from '../../api';

const lanes = [['uplink_total', '累计 uplink_total', '#4cb6ed'], ['downlink_total', '累计 downlink_total', '#e4a653'], ['cycle_usage', '本地 cycle_usage', '#87c57c']] as const;
function nanos(at: string): bigint {
 const [seconds, fraction = ''] = at.slice(0, -1).split('.');
 return BigInt(Date.parse(seconds + 'Z')) * 1000000n + BigInt(fraction.padEnd(9, '0'));
}
export function NodeScopeHistoryChart({data, scopeId}: {data: NodeScopeHistory; scopeId: string}) {
 const from = nanos(data.from), to = nanos(data.to);
 const points = data.items.flatMap(item => {
  const row = item.state === 'available' ? item.rows?.find(r => r.scope_id === scopeId) : null;
  return row ? [{item, row}] : [];
 });
 return <div className="statistics-plots">
  {lanes.map(([key, label, color]) => {
   const values = points.map(p => Number(p.row[key]));
   const min = Math.min(0, ...values), max = Math.max(0, ...values);
   return <figure key={key}>
    <figcaption>{label} (B)，离散接收点；坐标近似</figcaption>
    <svg role="img" aria-label={`${data.scope} ${label} 接收时间点图`} viewBox="0 0 720 190">
     <line x1="42" y1="18" x2="42" y2="150" stroke="currentColor"/><line x1="42" y1="150" x2="700" y2="150" stroke="currentColor"/>
     <text x="44" y="13">{max}</text><text x="2" y="150">{min}</text>
     {points.map(({item, row}: {item: NodeScopeHistory['items'][number]; row: ScopeHistoryRow}) => <circle key={item.sample_id} data-sample-id={item.sample_id} cx={42 + Number(nanos(item.received_at)-from)/Number(to-from)*658} cy={150-(max===min?0:(Number(row[key])-min)/(max-min))*126} r="4" fill={color}><title>{`sample ${item.sample_id} · ${item.received_at} · ${row.scope_id} · ${key}: ${row[key]} B · row updated_at ${row.updated_at}`}</title></circle>)}
     <text x="42" y="174" fontSize="10">{data.from}</text><text x="700" y="188" textAnchor="end" fontSize="10">{data.to} (不含)</text>
    </svg>
   </figure>;
  })}
 </div>;
}

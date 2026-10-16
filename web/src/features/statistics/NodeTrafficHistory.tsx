import type { NodeTrafficHistory } from '../../api';

const lanes = [ ['inbound_total', '累计 inbound_total', '#4cb6ed'], ['outbound_total', '累计 outbound_total', '#e4a653'], ['cycle_usage', '本地 A cycle_usage', '#87c57c'] ] as const;

// Only coordinates are approximate. Titles and the accompanying table always
// use the untouched decimal strings, including values beyond Number precision.
function nanos(at: string): bigint {
 const [seconds, fraction = ''] = at.slice(0, -1).split('.');
 return BigInt(Date.parse(seconds + 'Z')) * 1000000n + BigInt(fraction.padEnd(9, '0'));
}
export function TrafficHistoryChart({data}: {data: NodeTrafficHistory}) {
 const from = nanos(data.from), to = nanos(data.to);
 return <div className="statistics-plots">
  {lanes.map(([key, label, color]) => {
   const points = data.items.filter(i => i.state === 'available' && i.node);
   const values = points.map(i => Number(i.node![key]));
   const min = Math.min(0, ...values), max = Math.max(0, ...values);
   return <figure key={key}>
    <figcaption>{label} (B)，离散接收点；坐标近似</figcaption>
    <svg role="img" aria-label={label + ' 接收时间点图'} viewBox="0 0 720 190">
     <line x1="42" y1="18" x2="42" y2="150" stroke="currentColor" /><line x1="42" y1="150" x2="700" y2="150" stroke="currentColor" />
     <text x="44" y="13">{max}</text><text x="2" y="150">{min}</text>
     {points.map(i => <circle key={i.sample_id} data-sample-id={i.sample_id} cx={42 + Number(nanos(i.received_at)-from)/Number(to-from)*658} cy={150-(max === min ? 0 : (Number(i.node![key])-min)/(max-min))*126} r="4" fill={color}><title>{`sample ${i.sample_id} · ${i.received_at} · ${key}: ${i.node![key]} B`}</title></circle>)}
     <text x="42" y="174" fontSize="10">{data.from}</text><text x="700" y="188" textAnchor="end" fontSize="10">{data.to} (不含)</text>
    </svg>
   </figure>;
  })}
 </div>;
}

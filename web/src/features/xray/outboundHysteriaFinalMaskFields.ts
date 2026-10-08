import { isLosslessNumber, stringify } from 'lossless-json';
import { readHysteriaOutbounds, type HysteriaOutbound } from './outboundHysteriaFields';
import { applyFinalMaskFields, readFinalMaskValue, type FinalMaskEdit, type Row } from './finalMaskFields';
import { readVLESSObjects } from './outboundVLESSConnectionFields';

export { readHysteriaOutbounds as readFinalMaskOutbounds } from './outboundHysteriaFields';
export function readOutboundFinalMaskObjects(outbound: HysteriaOutbound) {
  if (outbound?.protocol === 'vless') {
    const { endpoint } = readVLESSObjects(outbound);
    return { endpoint, ...readFinalMaskValue(endpoint.final_mask) };
  }
  if (!outbound || outbound.protocol !== 'hysteria2') throw new Error('Select an existing Hysteria2 outbound.');
  const endpoint = outbound.hysteria2;
  if (endpoint === null || typeof endpoint !== 'object' || Array.isArray(endpoint) || isLosslessNumber(endpoint)) {
    throw new Error('Selected Hysteria2 configuration must be an object.');
  }
  return { endpoint: endpoint as Row, ...readFinalMaskValue((endpoint as Row).final_mask) };
}
export function submitOutboundFinalMaskFields(text: string, index: number, edit: FinalMaskEdit) {
  const outbounds = readHysteriaOutbounds(text);
  const { endpoint } = readOutboundFinalMaskObjects(outbounds[index]);
  return applyFinalMaskFields(endpoint, edit) ? stringify(outbounds, null, 2)! : text;
}

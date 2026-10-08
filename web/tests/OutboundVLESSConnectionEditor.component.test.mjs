import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { parse, stringify } from 'lossless-json';
import { createServer } from 'vite';
const vite = await createServer({ root:fileURLToPath(new URL('..',import.meta.url)), server:{middlewareMode:true}, optimizeDeps:{noDiscovery:true,include:[]},appType:'custom' });
let renderer;
try {
 globalThis.IS_REACT_ACT_ENVIRONMENT=true;
 const {OutboundVLESSConnectionEditor:Editor}=await vite.ssrLoadModule('/src/features/xray/OutboundVLESSConnectionEditor.tsx');
 const input=`[
 {"id":"opaque / ?","tag":"relay","protocol":"vless","send_through":null,"dependency_outbound_id":"kept",
 "vless":{"address":"old.test","port":443,"encryption":"none","flow":null,"service_uuid":"internal-hidden-uuid",
 "transport":{"Kind":"raw","Raw":{"AcceptProxyProtocol":false},"unknown":1.20e+30},
 "security":{"Kind":"reality","Reality":{"Target":"server-kept","ServerNames":["kept"],"PrivateKey":"server-hidden-key","ShortIDs":["kept"],"Fingerprint":null,"PublicKey":false,"ShortID":0,"SpiderX":"","extra":2.370},"TLS":false},"final_mask":null},
 "mux":{"enabled":false},"sockopt":{"mark":0},"xmux":{"maxConnections":"kept"},"unknown":9007199254740993123},
 {"id":"empty","tag":"empty","protocol":"vless","vless":{"transport":{"Kind":"raw"},"security":{"Kind":"reality","Reality":{}}}},
 {"id":"other","tag":"other","protocol":"freedom","vless":null} ]`;
 const submissions=[];let props={outboundsText:input,disabled:false,onSubmit:text=>submissions.push(text)};
 await act(async()=>{renderer=create(React.createElement(Editor,props));});
 const markup=()=>JSON.stringify(renderer.toJSON());
 const control=label=>renderer.root.find(e=>['input','select'].includes(e.type)&&e.props['aria-label']===label);
 const button=label=>renderer.root.findAllByType('button').find(e=>e.children.includes(label));
 const change=async(label,value)=>{await act(async()=>control(label).props.onChange({target:{value}}));};
 const click=async label=>{assert.equal(button(label).props.disabled??false,false);await act(async()=>button(label).props.onClick());};
 const open=async(index=0)=>{await change('Existing local VLESS connection outbound',String(index));await click('Edit outbound VLESS connection fields');};
 const set=async(name,value)=>{await change(`${name} action`,'set');await change(`${name} value`,value);};
 const update=async patch=>{props={...props,...patch};await act(async()=>renderer.update(React.createElement(Editor,props)));};
 const fields=['address','port','encryption','flow','Fingerprint','ServerName','PublicKey','ShortID','SpiderX'];
 assert.equal(control('Existing local VLESS connection outbound').props.value,'');
 assert.equal(control('Existing local VLESS connection outbound').findAllByType('option').length,3);
 await open();assert.equal(renderer.root.findAllByType('select').filter(e=>e.props['aria-label']?.endsWith(' action')).length,9);
 assert.doesNotMatch(markup(),/internal-hidden-uuid|server-hidden-key|service_uuid|Generate|Client selector/);
 await click('Submit VLESS connection to local Draft');assert.equal(submissions.at(-1),input);
 await open();await set('address','cancelled');await click('Cancel VLESS connection edit');assert.equal(submissions.length,1);
 await open(1);await change('ServerName action','unset');await click('Submit VLESS connection to local Draft');assert.equal(submissions.at(-1),input);
 await open();const authored={address:' host.test ',port:'65535',encryption:'',flow:' unknown flow ',Fingerprint:'unknown',ServerName:' sni ',PublicKey:' raw ',ShortID:' one ',SpiderX:''};
 for(const [name,value] of Object.entries(authored))await set(name,value);
 await change('flow action','keep');await change('flow action','set');assert.equal(control('flow value').props.value,authored.flow);
 await click('Submit VLESS connection to local Draft');const expected=parse(input);
 for(const name of fields) (['address','port','encryption','flow'].includes(name)?expected[0].vless:expected[0].vless.security.Reality)[name]=name==='port'?parse(authored[name]):authored[name];
 assert.deepEqual(parse(submissions.at(-1)),expected);
 for(const token of ['9007199254740993123','1.20e+30','2.370'])assert.ok(submissions.at(-1).includes(token));
 await open();for(const name of fields)await change(`${name} action`,'unset');await click('Submit VLESS connection to local Draft');
 const unset=parse(input);for(const name of fields)delete (['address','port','encryption','flow'].includes(name)?unset[0].vless:unset[0].vless.security.Reality)[name];assert.deepEqual(parse(submissions.at(-1)),unset);
 await open();for(const value of ['0','65536','1e2','1.0','01',' 1']){await set('port',value);assert.equal(button('Submit VLESS connection to local Draft').props.disabled,true);}
 for(const value of ['1','65535']){await set('port',value);assert.equal(button('Submit VLESS connection to local Draft').props.disabled,false);}await click('Cancel VLESS connection edit');
 for(const value of [undefined,null,false,0,'']){const rows=parse(input);rows[0].vless.security.Reality.ServerName=value;const text=stringify(rows);await update({outboundsText:text});await open();await set('address','changed');await click('Submit VLESS connection to local Draft');rows[0].vless.address='changed';assert.deepEqual(parse(submissions.at(-1)),parse(stringify(rows)));}
 await update({outboundsText:input});await open();await change('Existing local VLESS connection outbound','1');assert.equal(renderer.root.findAll(e=>e.props.role==='dialog').length,0);
 for(const patch of [{outboundsText:input+' '},{disabled:true}]){await update({outboundsText:input,disabled:false});await open();await update(patch);assert.equal(renderer.root.findAll(e=>e.props.role==='dialog').length,0);}
 const before=submissions.length;
 for(const text of ['{','null','{}','[null]']){await update({outboundsText:text,disabled:false});assert.match(markup(),/Cannot edit VLESS connection fields/);}
 for(const target of ['vless','transport','security','Reality','transport.Kind','security.Kind'])for(const malformed of [undefined,null,[],3,'wrong']){
  const rows=parse(input);if(target==='vless')rows[0].vless=malformed;else if(target==='Reality')rows[0].vless.security.Reality=malformed;else if(target.includes('.'))rows[0].vless[target.split('.')[0]].Kind=malformed;else rows[0].vless[target]=malformed;
  await update({outboundsText:stringify(rows),disabled:false});await change('Existing local VLESS connection outbound','0');assert.equal(button('Edit outbound VLESS connection fields').props.disabled,true);
 }
 assert.equal(submissions.length,before);
 console.log('VLESS connection nine fields: PASS (public component; lossless differences, no internal credential UI, actions, cancel/no-op, shape and stale isolation)');
}finally{if(renderer)await act(async()=>renderer.unmount());delete globalThis.IS_REACT_ACT_ENVIRONMENT;await vite.close();}

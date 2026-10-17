import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { parse, stringify } from 'lossless-json';
import { createServer } from 'vite';
const vite = await createServer({ root: fileURLToPath(new URL('..', import.meta.url)), server: { middlewareMode: true }, optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom' });
let renderer;
try {
 globalThis.IS_REACT_ACT_ENVIRONMENT = true;
 const { OutboundVLESSUpstreamEditor: Editor } = await vite.ssrLoadModule('/src/features/xray/OutboundVLESSUpstreamEditor.tsx');
 const input = `[{"id":"upstream / ?","tag":"ordinary","protocol":"vless","send_through":null,"vless":{"address":"old.test","port":443,"id":"upstream-secret","encryption":"none","flow":null,"level":7,"service_uuid":"","transport":{"Kind":"grpc","GRPC":{"ServiceName":"kept","IdleTimeout":0,"extra":2.370},"WS":false,"unknown":1.20e+30},"security":{"Kind":"tls","TLS":{"ServerName":"kept","ALPN":["h2",""],"secret":"kept"},"Reality":null},"final_mask":null,"unknown":9007199254740993123},"mux":{"enabled":false},"sockopt":{"mark":0},"wireguard":null},{"id":"internal","tag":"internal","protocol":"vless","vless":{"service_uuid":"internal-secret","transport":{"Kind":"raw","Raw":{}},"security":{"Kind":"reality","Reality":{}}}},{"id":"other","tag":"other","protocol":"freedom","vless":false}]`;
 const submissions=[]; let props={outboundsText:input,disabled:false,onSubmit:text=>submissions.push(text)};
 await act(async()=>{renderer=create(React.createElement(Editor,props));});
 const control=label=>renderer.root.find(e=>['input','select'].includes(e.type)&&e.props['aria-label']===label);
 const button=label=>renderer.root.findAllByType('button').find(e=>e.children.includes(label));
 const change=async(label,value)=>act(async()=>control(label).props.onChange({target:{value}}));
 const click=async label=>{assert.equal(button(label).props.disabled??false,false);await act(async()=>button(label).props.onClick());};
 const open=async(index=0)=>{await change('Existing local VLESS upstream outbound',String(index));await click('Edit outbound VLESS upstream fields');};
 const set=async(name,value)=>{await change(`${name} action`,'set');await change(`${name} value`,value);};
 const update=async patch=>{props={...props,...patch};await act(async()=>renderer.update(React.createElement(Editor,props)));};
 const markup=()=>JSON.stringify(renderer.toJSON());
 const fields=['address','port','id','encryption','flow','level'];
 await open(); assert.equal(renderer.root.findAllByType('select').filter(e=>e.props['aria-label']?.endsWith(' action')).length,6);
 assert.doesNotMatch(markup(),/upstream-secret|internal-secret|service_uuid|Generate/);assert.match(markup(),/stored value \(hidden\)/);
 await change('id action','set');assert.equal(control('id value').props.type,'password');assert.equal(control('id value').props.value,'upstream-secret');
 await click('Submit VLESS upstream to local Draft');assert.equal(submissions.at(-1),input);
 await open();await set('address','cancel');await click('Cancel VLESS upstream edit');assert.equal(submissions.length,1);
 const authored={address:' raw host ',port:'65535',id:' raw id ',encryption:'',flow:' unknown flow ',level:'4294967295'};
 for(const kind of ['raw','xhttp','ws','grpc']) {
  const rows=parse(input), arm={raw:'Raw',xhttp:'XHTTP',ws:'WS',grpc:'GRPC'}[kind];rows[0].vless.transport.Kind=kind;rows[0].vless.transport[arm]={keep:parse('9.010e+30'),array:[null,false,0,'']};
  await update({outboundsText:stringify(rows)});await open();for(const [k,v] of Object.entries(authored))await set(k,v);
  await change('id action','keep');await change('id action','set');assert.equal(control('id value').props.value,authored.id);
  await click('Submit VLESS upstream to local Draft');for(const [k,v] of Object.entries(authored))rows[0].vless[k]=['port','level'].includes(k)?parse(v):v;
  assert.deepEqual(parse(submissions.at(-1)),parse(stringify(rows)));for(const token of ['9007199254740993123','9.010e+30','1.20e+30'])assert.ok(submissions.at(-1).includes(token));
 }
 for(const source of [undefined,null,''])for(const id of [undefined,null,'']) {
  const rows=parse(input);if(source===undefined)delete rows[0].vless.service_uuid;else rows[0].vless.service_uuid=source;
  if(id===undefined)delete rows[0].vless.id;else rows[0].vless.id=id;
  await update({outboundsText:stringify(rows)});await open();await set('id','explicit-recovery');await set('level','0');await click('Submit VLESS upstream to local Draft');
  rows[0].vless.id='explicit-recovery';rows[0].vless.level=parse('0');assert.deepEqual(parse(submissions.at(-1)),parse(stringify(rows)));
 }
 await update({outboundsText:input});await open();for(const k of fields)await change(`${k} action`,'unset');await click('Submit VLESS upstream to local Draft');const unset=parse(input);for(const k of fields)delete unset[0].vless[k];assert.deepEqual(parse(submissions.at(-1)),unset);
 await open();for(const [field,values] of Object.entries({port:['0','65536','-1','1.0','1e2','01',' 1','1\n'],level:['4294967296','-1','+1','1.0','1e2','01',' 1']})){
  for(const value of values){await set(field,value);assert.equal(button('Submit VLESS upstream to local Draft').props.disabled,true);}
  await set(field,field==='port'?'1':'0');assert.equal(button('Submit VLESS upstream to local Draft').props.disabled,false);
 }await click('Cancel VLESS upstream edit');
 for(const value of [undefined,null,false,0,'']){const rows=parse(input);if(value===undefined)delete rows[0].vless.flow;else rows[0].vless.flow=value;await update({outboundsText:stringify(rows)});await open();await set('address','changed');await click('Submit VLESS upstream to local Draft');rows[0].vless.address='changed';assert.deepEqual(parse(submissions.at(-1)),parse(stringify(rows)));}
 const before=submissions.length;
 for(const source of ['internal-secret',3,false,[],{}])for(const id of [undefined,'ordinary']){const rows=parse(input);rows[0].vless.service_uuid=source;rows[0].vless.id=id;await update({outboundsText:stringify(rows)});await change('Existing local VLESS upstream outbound','0');assert.equal(button('Edit outbound VLESS upstream fields').props.disabled,true);assert.doesNotMatch(markup(),/internal-secret/);}
 for(const path of ['vless','transport','GRPC','security','TLS'])for(const value of [undefined,null,[],3,'wrong']){
  const rows=parse(input);const parent=path==='vless'?rows[0]:['transport','security'].includes(path)?rows[0].vless:path==='GRPC'?rows[0].vless.transport:rows[0].vless.security;parent[path]=value;
  await update({outboundsText:stringify(rows)});await change('Existing local VLESS upstream outbound','0');assert.equal(button('Edit outbound VLESS upstream fields').props.disabled,true);
 }
 for(const group of ['transport','security'])for(const kind of [undefined,null,[],['none'],false,3,'unsupported']){
  const rows=parse(input);rows[0].vless[group].Kind=kind;await update({outboundsText:stringify(rows)});await change('Existing local VLESS upstream outbound','0');assert.equal(button('Edit outbound VLESS upstream fields').props.disabled,true);
 }
 for(const text of ['{','null','{}','[null]']){await update({outboundsText:text});assert.match(markup(),/Cannot edit VLESS upstream fields/);}assert.equal(submissions.length,before);
 for(const kind of ['none','reality']){const rows=parse(input);rows[0].vless.security={Kind:kind,...(kind==='reality'?{Reality:{}}:{})};await update({outboundsText:stringify(rows)});await open();await click('Submit VLESS upstream to local Draft');assert.equal(submissions.at(-1),stringify(rows));}
 for(const patch of [{outboundsText:input+' '},{disabled:true}]){await update({outboundsText:input,disabled:false});await open();await update(patch);assert.equal(renderer.root.findAll(e=>e.props.role==='dialog').length,0);}
 await update({outboundsText:input,disabled:false});await open();await change('Existing local VLESS upstream outbound','1');assert.equal(renderer.root.findAll(e=>e.props.role==='dialog').length,0);
 console.log('VLESS ordinary upstream six-field component: PASS (four carriers, exact lossless/presence, sensitive controls, numeric boundaries, missing id recovery, source/shape gates, cancel/no-op/lifetime)');
} finally {if(renderer)await act(async()=>renderer.unmount());delete globalThis.IS_REACT_ACT_ENVIRONMENT;await vite.close();}

import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { parse, stringify } from 'lossless-json';
import { createServer } from 'vite';
const vite = await createServer({root:fileURLToPath(new URL('..',import.meta.url)),server:{middlewareMode:true},optimizeDeps:{noDiscovery:true,include:[]},appType:'custom'});
let renderer;
try {
  const {OutboundHysteriaFinalMaskEditor}=await vite.ssrLoadModule('/src/features/xray/OutboundHysteriaFinalMaskEditor.tsx');
  const input=`[ {"id":"v / ?","tag":"original","protocol":"hysteria2","send_through":null,"dependency_outbound_id":"missing-ref","final_mask":{"sibling":"keep"},"sockopt":{"mark":1.20e+30},"xmux":null,"mux":{},"hysteria2":{"version":2,"address":" original endpoint ","port":443,"transport":{"Kind":"bad-original-kind","Hysteria":{"Version":0,"Auth":"hidden-auth"}},"security":{"Kind":"none"},"final_mask":{"tcp":[{"type":"unknown","settings":{"token":9007199254740993123,"zero":0,"empty":"","off":false,"unknown":null},"unknown":1.20e+30},{"type":"fragment","settings":false}],"udp":[{"type":"noise","settings":[]},{"type":"noise","settings":null}],"quicParams":{"debug":false,"congestion":"unknown","brutalUp":null,"initStreamReceiveWindow":9007199254740993124,"maxIdleTimeout":0,"udpHop":{"ports":{"range":[{"from":0,"to":4294967295,"unknown":2.370},{"from":20,"to":30}],"unknown":false},"interval":{"from":0,"to":5,"unknown":null},"unknown":""},"unknown":9007199254740993125},"unknown":false}},"other":3.00},
    {"id":"hy2","tag":"hy2","protocol":"hysteria2","hysteria2":{"final_mask":null}},
    {"id":"absent","tag":"absent","protocol":"hysteria2","hysteria2":{}},
    {"id":"empty","tag":"empty","protocol":"hysteria2","hysteria2":{"final_mask":{}}},
    {"id":"other","tag":"other","protocol":"vless","vless":{"final_mask":{}}} ]`;
  const submissions=[];let props={outboundsText:input,disabled:false,onSubmit:text=>submissions.push(text)};
  await act(async()=>{renderer=create(React.createElement(OutboundHysteriaFinalMaskEditor,props));});
  const control=(label,scope=renderer.root)=>scope.find(e=>['input','select','textarea'].includes(e.type)&&e.props['aria-label']===label);
  const button=(label)=>renderer.root.findAllByType('button').find(e=>e.props['aria-label']===label||e.children.join('')===label);
  const change=async(label,value,scope)=>{await act(async()=>control(label,scope).props.onChange({target:{value}}));};
  const click=async(label)=>{assert.equal(button(label).props.disabled??false,false);await act(async()=>button(label).props.onClick());};
  const open=async(index=0)=>{await change('Existing local FinalMask outbound',String(index));await click('Edit outbound FinalMask fields');};
  const use=async()=>change('final_mask action','use');
  const set=async(name,value,scope)=>{await change(`${name} action`,'set',scope);await change(`${name} value`,value,scope);};
  const update=async(patch)=>{props={...props,...patch};await act(async()=>renderer.update(React.createElement(OutboundHysteriaFinalMaskEditor,props)));};
  const scope=label=>renderer.root.find(e=>e.props['aria-label']===label&&['section','fieldset'].includes(e.type));
  const row=(name,n)=>scope(`${name} mask ${n}`);
  const port=n=>scope(`Port range ${n}`);
  const submit=()=>click('Submit Hysteria2 FinalMask to local Draft');
  const dialogs=()=>renderer.root.findAll(e=>e.props.role==='dialog');
  assert.equal(control('Existing local FinalMask outbound').findAllByType('option').length,6);
  for(const index of [0,1,2,3]){
    await open(index);await submit();assert.equal(submissions.at(-1),input);
    await open(index);await use();await click('Cancel Hysteria2 FinalMask edit');assert.equal(dialogs().length,0);
    await open(index);await use();await submit();const expected=parse(input);if(index!==0)expected[index].hysteria2.final_mask={};assert.deepEqual(parse(submissions.at(-1)),expected);
  }
  await open();await use();const ui=JSON.stringify(renderer.toJSON());
  for(const type of ['fragment','sudoku','header-custom','xmc','salamander','mkcp-legacy','xdns','xicmp','noise','realm'])assert.ok(ui.includes(type));
  assert.ok(!ui.includes('udphop'));assert.ok(ui.includes('bad-original-kind'));assert.ok(ui.includes('transport.Hysteria.Version (read-only)'));assert.ok(!ui.includes('hidden-auth'));
  await change('tcp action','use');await change('udp action','use');await change('quicParams action','use');
  const fields={congestion:' force-brutal ',debug:'false',bbrProfile:'aggressive',brutalUp:' 10 mbps ',brutalDown:'',initStreamReceiveWindow:'9007199254740993123',maxStreamReceiveWindow:'18446744073709551615',initConnectionReceiveWindow:'0',maxConnectionReceiveWindow:'16384',maxIdleTimeout:'-9223372036854775808',keepAlivePeriod:'9223372036854775807',maxIncomingStreams:'0',disablePathMTUDiscovery:'true'};
  for(const [name,value] of Object.entries(fields))await set(name,value);
  await set('type','fragment',row('TCP',2));await set('settings','[9007199254740993126,false,0,"",null,{"unknown":1.20e+30}]',row('TCP',2));
  await click('Remove TCP mask 1');assert.equal(control('settings value',row('TCP',1)).props.value,'[9007199254740993126,false,0,"",null,{"unknown":1.20e+30}]');
  await click('Add TCP mask');await set('type','fragment',row('TCP',2));await click('Add TCP mask');
  await change('type action','unset',row('UDP',1));await change('settings action','unset',row('UDP',2));
  await change('udpHop action','use');await change('ports action','use');await change('range action','use');await change('interval action','use');
  await set('from','4294967295',port(2));await set('to','0',port(2));await click('Remove port range 1');assert.equal(control('from value',port(1)).props.value,'4294967295');await click('Add port range');
  await set('from','-2147483648',scope('UDP Hop interval'));await set('to','2147483647',scope('UDP Hop interval'));
  await change('congestion value','reno');assert.equal(control('brutalUp value').props.value,' 10 mbps ');
  for(const name of ['final_mask','tcp','udp','quicParams','udpHop','ports','range','interval']){await change(`${name} action`,'keep');await change(`${name} action`,'use');}
  assert.equal(control('settings value',row('TCP',1)).props.value,'[9007199254740993126,false,0,"",null,{"unknown":1.20e+30}]');
  await submit();const expected=parse(input),fm=expected[0].hysteria2.final_mask,q=fm.quicParams;
  for(const [name,value] of Object.entries(fields))q[name]=['debug','disablePathMTUDiscovery'].includes(name)?value==='true':['congestion','bbrProfile','brutalUp','brutalDown'].includes(name)?value:parse(value);
  q.congestion='reno';fm.tcp=[{type:'fragment',settings:parse('[9007199254740993126,false,0,"",null,{"unknown":1.20e+30}]')},{type:'fragment'},{}];delete fm.udp[0].type;delete fm.udp[1].settings;
  q.udpHop.ports.range=[{from:parse('4294967295'),to:parse('0')},{}];q.udpHop.interval.from=parse('-2147483648');q.udpHop.interval.to=parse('2147483647');
  assert.deepEqual(parse(submissions.at(-1)),expected);for(const token of ['3.00','9007199254740993125','1.20e+30','-9223372036854775808'])assert.ok(submissions.at(-1).includes(token));
  // Raw settings are arbitrary JSON; known type hints never narrow the input.
  for(const raw of ['{}','[]','" spaced string "','9007199254740993127','false','0','""','null']){
    await open();await use();await change('tcp action','use');await set('settings',raw,row('TCP',1));await set('type','another unknown type',row('TCP',1));await submit();const e=parse(input);e[0].hysteria2.final_mask.tcp[0].settings=parse(raw);e[0].hysteria2.final_mask.tcp[0].type='another unknown type';assert.deepEqual(parse(submissions.at(-1)),e);
  }
  await open();await use();await change('tcp action','use');await set('settings','{',row('TCP',1));assert.equal(button('Submit Hysteria2 FinalMask to local Draft').props.disabled,true);await change('tcp action','keep');assert.equal(button('Submit Hysteria2 FinalMask to local Draft').props.disabled,false);await change('tcp action','use');await change('settings action','keep',row('TCP',1));
  await change('quicParams action','use');await change('udpHop action','use');await change('ports action','use');await change('range action','use');await change('interval action','use');
  for(const [name,invalids,s] of [
    ['initStreamReceiveWindow',['18446744073709551616','-1','1.0','1e2','01','+1',' 1','1\n'],undefined],
    ['maxIncomingStreams',['9223372036854775808','-9223372036854775809','1.0','1e2'],undefined],
    ['from',['4294967296','-1'],port(1)],['to',['2147483648','-2147483649'],scope('UDP Hop interval')],
  ]){for(const invalid of invalids){await set(name,invalid,s);assert.equal(button('Submit Hysteria2 FinalMask to local Draft').props.disabled,true);}await change(`${name} action`,'keep',s);}
  await change('final_mask action','keep');await submit();assert.equal(submissions.at(-1),input);
  // Explicit Unset removes only its selected key at every nested level.
  for(const [name,path,parents] of [
    ['final_mask',[],[]],['tcp',['final_mask'],['final_mask']],['quicParams',['final_mask'],['final_mask']],
    ['udpHop',['final_mask','quicParams'],['final_mask','quicParams']],['ports',['final_mask','quicParams','udpHop'],['final_mask','quicParams','udpHop']],
    ['range',['final_mask','quicParams','udpHop','ports'],['final_mask','quicParams','udpHop','ports']],['interval',['final_mask','quicParams','udpHop'],['final_mask','quicParams','udpHop']],
  ]){await open();for(const p of parents)await change(`${p} action`,'use');await change(`${name} action`,'unset');await submit();const e=parse(input);let obj=e[0].hysteria2;for(const p of path)obj=obj[p];delete obj[name];assert.deepEqual(parse(submissions.at(-1)),e);}
  await open(2);await use();for(const name of ['tcp','udp','quicParams','udpHop','ports','range','interval'])await change(`${name} action`,'use');await submit();assert.deepEqual(parse(submissions.at(-1))[2].hysteria2.final_mask,{tcp:[],udp:[],quicParams:{udpHop:{ports:{range:[]},interval:{}}}});
  await open();await update({disabled:true});assert.equal(dialogs().length,0);await update({disabled:false});await open();await update({outboundsText:input+' '});assert.equal(dialogs().length,0);await open();await change('Existing local FinalMask outbound','1');assert.equal(dialogs().length,0);
  for(const bad of ['{','null','[{}]',...['7.0','[]','{"tcp":{}}','{"tcp":[null]}','{"udp":[3]}','{"quicParams":false}','{"quicParams":{"udpHop":[]}}','{"quicParams":{"udpHop":{"ports":7}}}','{"quicParams":{"udpHop":{"ports":{"range":[null]}}}}','{"quicParams":{"udpHop":{"interval":"5-10"}}}'].map(s=>`[{"id":"bad","tag":"bad","protocol":"hysteria2","hysteria2":{"final_mask":${s}}}]`)]){
    await update({outboundsText:bad});if(control('Existing local FinalMask outbound').findAllByType('option').length>1)await change('Existing local FinalMask outbound','0');assert.equal(dialogs().length,0);assert.equal(button('Edit outbound FinalMask fields').props.disabled,true);
  }
  for(const arm of ['null','[]','3','false','"bad"']){
    await update({outboundsText:`[{"id":"bad","tag":"bad","protocol":"hysteria2","hysteria2":${arm}}]`});
    await change('Existing local FinalMask outbound','0');assert.equal(button('Edit outbound FinalMask fields').props.disabled,true);
  }
  // Use every existing control against VLESS; only its nested arm may change.
  const vrows=parse(input);
  vrows[0].protocol='vless';vrows[0].vless={...vrows[0].hysteria2,service_uuid:'internal-only',transport:{Kind:'raw',Raw:{keep:true},WS:null},security:{Kind:'reality',Reality:{Target:'server-only',PrivateKey:'private-only',PublicKey:'keep'}}};
  const vtext=stringify(vrows,null,2);
  const vopen=async()=>{await change('Existing local FinalMask outbound','0');await click('Edit outbound FinalMask fields');};
  const vsubmit=()=>click('Submit VLESS FinalMask to local Draft');
  await update({outboundsText:vtext});await vopen();await vsubmit();assert.equal(submissions.at(-1),vtext);
  await vopen();await use();await change('tcp action','use');await set('settings','false',row('TCP',1));await click('Cancel VLESS FinalMask edit');assert.equal(submissions.at(-1),vtext);
  await vopen();assert.ok(!JSON.stringify(renderer.toJSON()).includes('internal-only'));assert.ok(!JSON.stringify(renderer.toJSON()).includes('private-only'));
  await use();await change('tcp action','use');await change('udp action','use');await change('quicParams action','use');
  for(const [name,value] of Object.entries(fields))await set(name,value);
  await set('type','unknown-kept-as-string',row('TCP',2));await set('settings','[9007199254740993126,false,0,"",null,{"unknown":1.20e+30}]',row('TCP',2));
  await click('Remove TCP mask 1');assert.equal(control('type value',row('TCP',1)).props.value,'unknown-kept-as-string');
  await click('Add TCP mask');await set('settings','" opaque string "',row('TCP',2));
  await set('settings','false',row('UDP',1));await set('settings','9007199254740993127',row('UDP',2));
  await change('udpHop action','use');await change('ports action','use');await change('range action','use');await change('interval action','use');
  await set('from','4294967295',port(2));await set('to','0',port(2));await click('Remove port range 1');
  await set('from','-2147483648',scope('UDP Hop interval'));await set('to','2147483647',scope('UDP Hop interval'));
  await vsubmit();const ve=parse(vtext),vf=ve[0].vless.final_mask,vq=vf.quicParams;
  for(const [name,value] of Object.entries(fields))vq[name]=['debug','disablePathMTUDiscovery'].includes(name)?value==='true':['congestion','bbrProfile','brutalUp','brutalDown'].includes(name)?value:parse(value);
  vf.tcp=[{type:'unknown-kept-as-string',settings:parse('[9007199254740993126,false,0,"",null,{"unknown":1.20e+30}]')},{settings:' opaque string '}];
  vf.udp[0].settings=false;vf.udp[1].settings=parse('9007199254740993127');
  vq.udpHop.ports.range=[{from:parse('4294967295'),to:parse('0')}];vq.udpHop.interval.from=parse('-2147483648');vq.udpHop.interval.to=parse('2147483647');
  assert.deepEqual(parse(submissions.at(-1)),ve);
  for(const raw of ['{}','[]','" string "','9007199254740993127','false','0','""','null']){
    await vopen();await use();await change('tcp action','use');await set('settings',raw,row('TCP',1));await vsubmit();const e=parse(vtext);e[0].vless.final_mask.tcp[0].settings=parse(raw);assert.deepEqual(parse(submissions.at(-1)),e);
  }
  for(const value of [undefined,null,{}]){
    const e=parse(vtext);if(value===undefined)delete e[0].vless.final_mask;else e[0].vless.final_mask=value;
    const text=stringify(e);await update({outboundsText:text});await vopen();await vsubmit();assert.equal(submissions.at(-1),text);
    await vopen();await use();await vsubmit();e[0].vless.final_mask={};assert.deepEqual(parse(submissions.at(-1)),e);
    await vopen();await change('final_mask action','unset');await vsubmit();delete e[0].vless.final_mask;assert.deepEqual(parse(submissions.at(-1)),e);
  }
  for(const mutate of [e=>e.vless=null,e=>e.vless.transport.Kind='xhttp',e=>e.vless.security.Kind='tls',e=>e.vless.security.Reality=[],e=>e.vless.final_mask={tcp:[null]}]){
    const e=parse(vtext);mutate(e[0]);await update({outboundsText:stringify(e)});await change('Existing local FinalMask outbound','0');assert.equal(button('Edit outbound FinalMask fields').props.disabled,true);assert.equal(dialogs().length,0);
  }
  // Ordinary source uses the existing matching reader; internal targets retain their old gate.
  for (const [kind,arm] of Object.entries({raw:'Raw',xhttp:'XHTTP',ws:'WS',grpc:'GRPC'})) {
    for (const security of ['none','tls','reality']) {
      const e=parse(vtext);delete e[0].vless.service_uuid;
      e[0].vless.id='ordinary-auth';e[0].vless.transport={Kind:kind,[arm]:{untouched:9007199254740993n.toString()}};
      e[0].vless.security={Kind:security,...(security==='none'?{}:{[security==='tls'?'TLS':'Reality']:{}})};
      e[0].vless.download_settings={final_mask:{tcp:[{type:'xmc',settings:null}]},unknown:false};
      for (const source of [undefined,null,'']) {
        if(source===undefined)delete e[0].vless.service_uuid;else e[0].vless.service_uuid=source;
        for(const id of [undefined,null,'']) {
          if(id===undefined)delete e[0].vless.id;else e[0].vless.id=id;
          const text=stringify(e);await update({outboundsText:text});await vopen();await vsubmit();assert.equal(submissions.at(-1),text);
        }
      }
      const text=stringify(e);await update({outboundsText:text});await vopen();await use();await change('tcp action','use');
      await set('settings','null',row('TCP',1));assert.equal(control('settings value',row('TCP',1)).props.value,'null');
      await change('final_mask action','keep');await change('final_mask action','use');await vsubmit();
      const expected=parse(text);expected[0].vless.final_mask.tcp[0].settings=null;assert.deepEqual(parse(submissions.at(-1)),expected);
      for(const mutate of [x=>x.vless.transport[arm]=[],x=>x.vless.transport.Kind='bad',x=>x.vless.security.Kind='bad',x=>x.vless.final_mask={udp:[null]}]) {
        const bad=parse(text);mutate(bad[0]);await update({outboundsText:stringify(bad)});await change('Existing local FinalMask outbound','0');assert.equal(button('Edit outbound FinalMask fields').props.disabled,true);
      }
      if(kind!=='raw'||security!=='reality')for(const source of ['internal-only',42,false,{}]) {
        const bad=parse(text);bad[0].vless.service_uuid=source;await update({outboundsText:stringify(bad)});await change('Existing local FinalMask outbound','0');assert.equal(button('Edit outbound FinalMask fields').props.disabled,true);
      }
    }
  }
  console.log('HY2/VLESS same-entry nested FinalMask: PASS (complete controls, opaque JSON, exact integers, presence/stable rows/Cancel-noop/shape)');
}finally{if(renderer)await act(async()=>renderer.unmount());await vite.close();}

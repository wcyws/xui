import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { parse } from 'lossless-json';
import { createServer } from 'vite';
const vite = await createServer({root:fileURLToPath(new URL('..',import.meta.url)),server:{middlewareMode:true},optimizeDeps:{noDiscovery:true,include:[]},appType:'custom'});
let renderer;
try {
  const {OutboundSockoptEditor}=await vite.ssrLoadModule('/src/features/xray/OutboundSockoptEditor.tsx');
  const input=`[ {"id":"opaque / ?","tag":"original","protocol":"freedom","vless":{"transport":{"Kind":"raw"},"security":{"Kind":"reality"},"service_uuid":"internal-kept"},"hysteria2":{"opaque-arm":9.20},"send_through":"kept","dependency_outbound_id":null,"sockopt":{"mark":0,"tcpFastOpen":1.20e+2,"tproxy":null,"penetrate":false,"happyEyeballs":{"tryDelayMs":9007199254740993123,"interleave":0,"unknown":2.370},"customSockopt":[{"system":"first","value":null,"unknown":1.20e+30},{"network":"second","type":"str"}],"trustedXForwardedFor":["","same","same"],"unknown":9007199254740993124},"other":3.00},
    {"id":"hy2","tag":"hy2","protocol":"hysteria2","hysteria2":{"transport":{"Kind":"hysteria"},"security":{"Kind":"tls"},"Auth":"kept"},"sockopt":null},
    {"id":"absent","tag":"absent","protocol":"vless"},
    {"id":"empty","tag":"empty","protocol":"vless","sockopt":{}},
    {"id":"other","tag":"other","protocol":"other"} ]`;
  const submissions=[];let props={outboundsText:input,disabled:false,onSubmit:text=>submissions.push(text)};
  await act(async()=>{renderer=create(React.createElement(OutboundSockoptEditor,props));});
  const control=(label,scope=renderer.root)=>scope.find(e=>['input','select','textarea'].includes(e.type)&&e.props['aria-label']===label);
  const button=label=>renderer.root.findAllByType('button').find(e=>e.props['aria-label']===label||e.children.join('')===label);
  const change=async(label,value,scope)=>{await act(async()=>control(label,scope).props.onChange({target:{value}}));};
  const click=async(label)=>{assert.equal(button(label).props.disabled??false,false);await act(async()=>button(label).props.onClick());};
  const open=async(index=0)=>{await change('已有本地Sockopt 出站',String(index));await click('编辑出站 Sockopt 设置');};
  const use=async()=>change('sockopt 操作','use');
  const set=async(name,value)=>{await change(`${name} 操作`,'set');await change(`${name} 值`,value);};
  const update=async(patch)=>{props={...props,...patch};await act(async()=>renderer.update(React.createElement(OutboundSockoptEditor,props)));};
  const dialogs=()=>renderer.root.findAll(e=>e.props.role==='dialog');
  assert.equal(control('已有本地Sockopt 出站').findAllByType('option').length,5);
  for(const index of [0,1,2,3]){
    await open(index);
    const kinds=renderer.root.findAllByType('dt').filter(e=>['传输方式（只读）','安全方式（只读）'].includes(e.children.join('')));
    assert.equal(kinds.length,index===0?0:2);
    await click('提交 Sockopt 到本地草稿');assert.equal(submissions.at(-1),input);
    await open(index);await use();await click('提交 Sockopt 到本地草稿');
    if(index===1||index===2){const expected=parse(input);expected[index].sockopt={};assert.deepEqual(parse(submissions.at(-1)),expected);}else assert.equal(submissions.at(-1),input);
  }
  await open();await use();await set('mark','123');await click('取消编辑 Sockopt');assert.equal(dialogs().length,0);assert.equal(submissions.length,8);
  await open();await use();await set('mark','0');await click('提交 Sockopt 到本地草稿');assert.equal(submissions.at(-1),input);
  await open();await use();
  const scalars={mark:'-2147483648',tproxy:' unknown ',acceptProxyProtocol:'false',domainStrategy:'UseIPv6v4',dialerProxy:' raw dialer ',tcpKeepAliveInterval:'2147483647',tcpKeepAliveIdle:'-1',tcpCongestion:' bbr ',tcpWindowClamp:'0',tcpMaxSeg:'1440',penetrate:'true',tcpUserTimeout:'-2147483648',v6only:'false',interface:' eth 0 ',tcpMptcp:'true',addressPortStrategy:'SrvPortAndAddress'};
  for(const [name,value] of Object.entries(scalars))await set(name,value);
  await change('tcpFastOpen 操作','set');assert.equal(control('tcpFastOpen 类型').props.value,'number');assert.equal(control('tcpFastOpen 值').props.value,'1.20e+2');
  await change('tcpFastOpen 值','-1.250e+1');await change('tcpFastOpen 类型','boolean');await change('tcpFastOpen 值','false');await change('tcpFastOpen 类型','number');assert.equal(control('tcpFastOpen 值').props.value,'-1.250e+1');
  await change('tcpFastOpen 操作','unset');await change('tcpFastOpen 操作','set');assert.equal(control('tcpFastOpen 值').props.value,'-1.250e+1');
  await change('happyEyeballs 操作','use');
  for(const [name,value] of Object.entries({prioritizeIPv6:'false',tryDelayMs:'18446744073709551615',interleave:'4294967295',maxConcurrentTry:'0'}))await set(name,value);
  await change('happyEyeballs 操作','keep');await change('happyEyeballs 操作','unset');await change('happyEyeballs 操作','use');assert.equal(control('tryDelayMs 值').props.value,'18446744073709551615');
  await change('customSockopt 操作','use');
  const row=index=>renderer.root.find(e=>e.type==='fieldset'&&e.props['aria-label']===`自定义套接字选项 ${index}`);
  await change('network 操作','set',row(2));await change('network 值','kept-on-second',row(2));await click('移除自定义套接字选项 1');assert.equal(control('network 值',row(1)).props.value,'kept-on-second');
  const custom={system:'',network:'kept-on-second',level:' 6 ',opt:'19',value:'001.50',type:' arbitrary '};
  for(const [name,value] of Object.entries(custom)){await change(`${name} 操作`,'set',row(1));await change(`${name} 值`,value,row(1));}
  await change('customSockopt 操作','keep');await change('customSockopt 操作','unset');await change('customSockopt 操作','use');assert.equal(control('value 值',row(1)).props.value,'001.50');await click('添加自定义套接字选项');
  await change('trustedXForwardedFor 操作','set');await click('移除 trustedXForwardedFor 行 2');await click('添加 trustedXForwardedFor 行');
  for(const [i,value] of ['',' same, unsplit ',' same, unsplit '].entries())await change(`trustedXForwardedFor 行 ${i+1}`,value);
  const details=renderer.root.findAllByType('details');await act(async()=>{for(const d of details)d.props.onToggle?.({target:{open:false}});});
  await change('sockopt 操作','keep');await change('sockopt 操作','unset');await use();assert.equal(control('mark 值').props.value,'-2147483648');
  await click('提交 Sockopt 到本地草稿');
  const expected=parse(input),so=expected[0].sockopt;
  for(const [name,value] of Object.entries(scalars))so[name]=['mark','tcpKeepAliveInterval','tcpKeepAliveIdle','tcpWindowClamp','tcpMaxSeg','tcpUserTimeout'].includes(name)?parse(value):['acceptProxyProtocol','penetrate','v6only','tcpMptcp'].includes(name)?value==='true':value;
  Object.assign(so,{tcpFastOpen:parse('-1.250e+1'),happyEyeballs:{...so.happyEyeballs,prioritizeIPv6:false,tryDelayMs:parse('18446744073709551615'),interleave:parse('4294967295'),maxConcurrentTry:parse('0')},customSockopt:[custom,{}],trustedXForwardedFor:['',' same, unsplit ',' same, unsplit ']});
  assert.deepEqual(parse(submissions.at(-1)),expected);for(const token of ['2.370','3.00','9007199254740993124','-1.250e+1'])assert.ok(submissions.at(-1).includes(token));
  await open(1);await use();await change('tcpFastOpen 操作','set');await change('tcpFastOpen 值','true');await click('提交 Sockopt 到本地草稿');assert.equal(parse(submissions.at(-1))[1].sockopt.tcpFastOpen,true);
  await open();await use();
  for(const [name,invalids] of Object.entries({mark:['2147483648','-2147483649','1.0','1e2','01','+1','1\n'],tryDelayMs:['18446744073709551616','-1','1.0','1e2'],interleave:['4294967296','-1']})){
    if(name!=='mark')await change('happyEyeballs 操作','use');
    for(const invalid of invalids){await set(name,invalid);assert.equal(button('提交 Sockopt 到本地草稿').props.disabled,true);}
    await change(`${name} 操作`,'keep');
  }
  await change('tcpFastOpen 操作','set');await change('tcpFastOpen 类型','number');
  for(const invalid of ['NaN','Infinity','1e309','01','+1','.1','1.',' 1','1\n']){await change('tcpFastOpen 值',invalid);assert.equal(button('提交 Sockopt 到本地草稿').props.disabled,true);}
  for(const valid of ['-1','-1.2','1.20e+2','-0']){await change('tcpFastOpen 值',valid);assert.equal(button('提交 Sockopt 到本地草稿').props.disabled,false);}
  await change('tcpFastOpen 操作','keep');await change('sockopt 操作','keep');await click('提交 Sockopt 到本地草稿');assert.equal(submissions.at(-1),input);
  for(const name of ['happyEyeballs','customSockopt','trustedXForwardedFor','tcpFastOpen']){
    await open();await use();await change(`${name} 操作`,'unset');await click('提交 Sockopt 到本地草稿');const e=parse(input);delete e[0].sockopt[name];assert.deepEqual(parse(submissions.at(-1)),e);
  }
  for(const index of [0,1,2,3]){await open(index);await change('sockopt 操作','unset');await click('提交 Sockopt 到本地草稿');const e=parse(input);delete e[index].sockopt;assert.deepEqual(parse(submissions.at(-1)),e);}
  await open(2);await use();await change('happyEyeballs 操作','use');await change('customSockopt 操作','use');await change('trustedXForwardedFor 操作','set');await click('提交 Sockopt 到本地草稿');assert.deepEqual(parse(submissions.at(-1))[2].sockopt,{happyEyeballs:{},customSockopt:[],trustedXForwardedFor:[]});
  await open();await update({disabled:true});assert.equal(dialogs().length,0);await update({disabled:false});await open();await update({outboundsText:input+' '});assert.equal(dialogs().length,0);await open();await change('已有本地Sockopt 出站','1');assert.equal(dialogs().length,0);
  for(const bad of ['{','null','[{}]',...['7.0','[]','{"happyEyeballs":7}','{"customSockopt":{}}','{"customSockopt":[null]}'].map(s=>`[{"id":"bad","tag":"bad","protocol":"vless","sockopt":${s}}]`)]){
    await update({outboundsText:bad});if(control('已有本地Sockopt 出站').findAllByType('option').length>1)await change('已有本地Sockopt 出站','0');assert.equal(dialogs().length,0);assert.equal(button('编辑出站 Sockopt 设置').props.disabled,true);
  }
  // New consumers use the same rich original controls; Blackhole stays excluded.
  for (const protocol of ['socks','http','wireguard']) {
    const nextInput=input.replace('"protocol":"freedom"',`"protocol":"${protocol}"`).replace('"protocol":"other"','"protocol":"blackhole"');
    await update({outboundsText:nextInput});
    assert.equal(control('已有本地Sockopt 出站').findAllByType('option').length,5);
    await open();assert.equal(renderer.root.findAllByType('dt').filter(e=>['传输方式（只读）','安全方式（只读）'].includes(e.children.join(''))).length,0);
    await click('提交 Sockopt 到本地草稿');assert.equal(submissions.at(-1),nextInput);
    await open();await use();await set('mark','123');await click('取消编辑 Sockopt');
    await open();await use();
    for(const [name,value] of Object.entries(scalars))await set(name,value);
    await change('tcpFastOpen 操作','set');await change('tcpFastOpen 类型','number');await change('tcpFastOpen 值','-1.250e+1');
    await change('happyEyeballs 操作','use');
    for(const [name,value] of Object.entries({prioritizeIPv6:'false',tryDelayMs:'18446744073709551615',interleave:'4294967295',maxConcurrentTry:'0'}))await set(name,value);
    await change('customSockopt 操作','use');
    for(const [name,value] of Object.entries(custom)){await change(`${name} 操作`,'set',row(1));await change(`${name} 值`,value,row(1));}
    await change('trustedXForwardedFor 操作','set');
    for(const [i,value] of ['',' same, unsplit ',' same, unsplit '].entries())await change(`trustedXForwardedFor 行 ${i+1}`,value);
    await click('提交 Sockopt 到本地草稿');
    const target=parse(nextInput),actual=parse(submissions.at(-1));target[0].sockopt={...so,customSockopt:[{...target[0].sockopt.customSockopt[0],...custom},target[0].sockopt.customSockopt[1]]};
    assert.deepEqual(actual,target);for(const token of ['2.370','3.00','9007199254740993124','-1.250e+1'])assert.ok(submissions.at(-1).includes(token));
    await open();await use();await change('happyEyeballs 操作','unset');await click('提交 Sockopt 到本地草稿');const absent=parse(nextInput);delete absent[0].sockopt.happyEyeballs;assert.deepEqual(parse(submissions.at(-1)),absent);
  }
  console.log('Outbound Sockopt component: PASS (20 + HE4 + custom6, presence/tokens/ranges/lists/actions/cancel/invalid lifetime)');
}finally{if(renderer)await act(async()=>renderer.unmount());await vite.close();}

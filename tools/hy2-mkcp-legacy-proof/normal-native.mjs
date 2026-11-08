// Consume the original full Compile JSON and Client Blob/ZIP with two official
// local Cores. This material does not perform Push or confirm Node runtime.
import assert from 'node:assert/strict';
import {readFile,writeFile,open,readlink} from 'node:fs/promises';
import {spawn} from 'node:child_process';
import {resolve} from 'node:path';
import {createHash} from 'node:crypto';
import {createServer} from 'node:http';
import {createConnection} from 'node:net';
const hash=b=>createHash('sha256').update(b).digest('hex');
const coreHash='64d46afb80adea1bf97a0d467e83f4a9ac1ebd0995891e84bca3f1a1d1affb1d';
export async function normalNative(root,input,expected) {
 const core=resolve(root,'xray'),children=[],events=[],commands=[];
 let marker,serverPath,serverOriginal;
 const store=(name,value)=>writeFile(resolve(root,name),JSON.stringify(value,null,2)+'\n');
 async function command(program,args,label) {
  const began=new Date().toISOString(),c=spawn(program,args,{stdio:['ignore','pipe','pipe']}),out=[],err=[];
  c.stdout.on('data',b=>out.push(b));c.stderr.on('data',b=>err.push(b));
  const result=await new Promise((ok,reject)=>{c.once('error',reject);c.once('exit',(exit,signal)=>ok({program,args,pid:c.pid,began,ended:new Date().toISOString(),exit,signal,stdout:Buffer.concat(out).toString(),stderr:Buffer.concat(err).toString()}))});
  commands.push(result);await store(label+'-command.json',result);return result;
 }
 async function start(path,label) {
  assert.equal(hash(await readFile(core)),coreHash);
  const test=await command(core,['run','-test','-config',path],label+'-config-test');assert.equal(test.exit,0,test.stderr);
  const log=await open(resolve(root,label+'-core.log'),'a',0o600);
  const c=spawn(core,['run','-config',path],{detached:true,stdio:['ignore',log.fd,log.fd]});children.push(c);
  c.closed=new Promise(ok=>c.once('exit',(exit,signal)=>ok({pid:c.pid,exit,signal})));
  const spawned=new Promise((ok,reject)=>{c.once('spawn',ok);c.once('error',reject)});
  await log.close();await spawned;
  const stat=await readFile(`/proc/${c.pid}/stat`,'utf8');
  await store(label+'-pid.json',{pid:c.pid,argv:[core,'run','-config',path],starttime:stat.slice(stat.lastIndexOf(') ')+2).split(' ')[19],exe:await readlink(`/proc/${c.pid}/exe`),binary_sha256:coreHash,config_sha256:hash(await readFile(path))});
  return c;
 }
 async function stop(c) {
  if(c.exitCode===null&&c.signalCode===null)process.kill(-c.pid,'SIGTERM');
  return c.closed;
 }
 async function ready(port,c) {
  for(let n=0;n<100;n++) {
   assert.equal(c.exitCode,null,'Core exited during readiness');assert.equal(c.signalCode,null);
   const yes=await new Promise(ok=>{const socket=createConnection({host:'127.0.0.1',port});socket.once('connect',()=>{socket.destroy();ok(true)});socket.once('error',()=>ok(false))});
   if(yes)return;await new Promise(ok=>setTimeout(ok,50));
  }
  throw Error('Local Core TCP readiness timeout');
 }
 async function setup(path) {
  serverPath=path;serverOriginal=await readFile(path);
  const version=await command(core,['version'],'local-official-version');assert.equal(version.exit,0);assert.ok(version.stdout.includes('26.7.28'));
  const wantedUpload=await readFile(resolve(root,'upload.bin')),reply=await readFile(resolve(root,'expected-download.bin'));
  marker=createServer(async(req,res)=>{
   const chunks=[];for await(const b of req)chunks.push(b);const body=Buffer.concat(chunks),index=events.length;
   await writeFile(resolve(root,'marker-upload-'+index+'.bin'),body);
   const match=body.equals(wantedUpload);events.push({at:new Date().toISOString(),bytes:body.length,upload_match:match,sha256:hash(body),response_sha256:hash(reply)});
   await store('marker-events.json',events);res.writeHead(match?200:422,{'Content-Length':reply.length});res.end(reply);
  });
  await new Promise((ok,reject)=>{marker.once('error',reject);marker.listen(input.ports.marker,'127.0.0.1',ok)});
  const server=await start(path,'server');await ready(input.ports.api,server);
 }
 async function traffic(path,label,success) {
  const original=await readFile(path),before=events.length;
  const client=await start(path,label);
  let curl,ended;
  try {
   await ready(input.ports.socks,client);
   curl=await command('curl',['--silent','--show-error','--fail','--max-time','8','--noproxy','','--socks5-hostname','127.0.0.1:'+input.ports.socks,'--data-binary','@'+resolve(root,'upload.bin'),'--output',resolve(root,label+'-response.bin'),'http://127.0.0.1:'+input.ports.marker+'/mkcp-legacy'],label+'-traffic');
  } finally {ended=await stop(client);await store(label+'-exit.json',ended)}
  assert.deepEqual(await readFile(path),original);assert.deepEqual(await readFile(serverPath),serverOriginal);
  const after=events.length;let response=null;
  if(success)assert.equal(curl.exit,0,curl.stderr);
  try {const b=await readFile(resolve(root,label+'-response.bin'));response={bytes:b.length,sha256:hash(b)};if(success)assert.deepEqual(b,await readFile(resolve(root,'expected-download.bin')))}catch(e){if(e.code!=='ENOENT')throw e;if(success)throw e}
  await store(label+'-result.json',{success_expected:success,original_config_sha256:hash(original),server_config_sha256:hash(serverOriginal),curl,process_exit:ended,markers_before:before,markers_after:after,response});
  if(success){assert.equal(after,before+1);assert.equal(events[before].upload_match,true);assert.equal(events[before].sha256,expected.payloads['upload.bin'].sha256);assert.equal(response.sha256,expected.payloads['expected-download.bin'].sha256)}
  else {assert.notEqual(curl.exit,0);assert.equal(after,before)}
 }
 async function cleanup() {
  const exits=[];for(const c of [...children].reverse())exits.push(await stop(c));
  if(marker)await new Promise(ok=>marker.close(ok));
  await store('local-core-cleanup.json',{at:new Date().toISOString(),children:exits,marker_closed:!!marker,marker_count:events.length,commands,server_original_unchanged:serverPath?(await readFile(serverPath)).equals(serverOriginal):null});
 }
 return {setup,traffic,cleanup};
}

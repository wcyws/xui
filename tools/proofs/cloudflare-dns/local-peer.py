#!/usr/bin/env python3
"""Local Cloudflare wire peer, never cloud evidence. No credential logging.
Production SDK keeps its production URL; an explicit test-only CONNECT proxy
and local trust file route this isolated Controller's requests here.
"""
import argparse, json, pathlib, ssl, subprocess, threading, uuid
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import urlsplit, parse_qs

parser = argparse.ArgumentParser()
parser.add_argument('--run', required=True)
parser.add_argument('--port', type=int, default=47813)
a = parser.parse_args()
run = pathlib.Path(a.run).resolve(); run.mkdir(parents=True, exist_ok=True)
key, crt = run/'peer-key.pem', run/'peer-ca.pem'
if not crt.exists():
    subprocess.run(['openssl','req','-x509','-newkey','rsa:2048','-nodes','-days','2','-keyout',str(key),'-out',str(crt),'-subj','/CN=api.cloudflare.com','-addext','subjectAltName=DNS:api.cloudflare.com'],check=True,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
    key.chmod(0o600)
context = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER); context.load_cert_chain(crt,key)
lock = threading.Lock(); state_path = run/'peer-state.json'; events_path = run/'peer-events.jsonl'
records = json.loads(state_path.read_text()) if state_path.exists() else {}
def save():
    temp = state_path.with_suffix('.tmp'); temp.write_text(json.dumps(records,indent=2)+'\n'); temp.replace(state_path)
class Peer(BaseHTTPRequestHandler):
    protocol_version = 'HTTP/1.1'
    def log_message(self, *args): pass
    def reply(self, data, status=200):
        raw = json.dumps({'success':status<400,'errors':[],'messages':[],**data}).encode()
        self.send_response(status); self.send_header('Content-Type','application/json'); self.send_header('Content-Length',str(len(raw))); self.end_headers(); self.wfile.write(raw)
    def do_CONNECT(self):
        if self.path != 'api.cloudflare.com:443': self.send_error(403); return
        self.send_response(200); self.end_headers()
        self.connection = context.wrap_socket(self.connection,server_side=True)
        self.rfile = self.connection.makefile('rb'); self.wfile = self.connection.makefile('wb')
        self.close_connection = False
        while not self.close_connection: self.handle_one_request()
    def do_GET(self): self.process()
    def do_POST(self): self.process()
    def do_PATCH(self): self.process()
    def process(self):
        url = urlsplit(self.path); parts = url.path.strip('/').split('/')
        body = json.loads(self.rfile.read(int(self.headers.get('Content-Length','0'))) or '{}')
        # Only synthetic credentials belong in this peer process.
        if self.headers.get('Authorization') != 'Bearer local-dns-fixture': self.reply({'result':None,'errors':[{'code':10000,'message':'fixture authorization required'}]},403); return
        with lock:
            event={'method':self.command,'path':self.path,'body':body}
            with events_path.open('a') as f: f.write(json.dumps(event)+'\n')
            if len(parts) == 4 and parts[:3] == ['client','v4','zones']:
                self.reply({'result':{'id':parts[3],'name':'frt.cc.cd'}}); return
            if len(parts) not in (5,6) or parts[:3] != ['client','v4','zones'] or parts[4]!='dns_records': self.reply({'result':None},404); return
            ident = parts[5] if len(parts)==6 else None
            if self.command=='GET':
                if ident:
                    if ident not in records: self.reply({'result':None,'errors':[{'code':81044,'message':'missing'}]},404)
                    else: self.reply({'result':records[ident]})
                else:
                    fqdn=parse_qs(url.query).get('name.exact',[''])[0]
                    items=[r for r in records.values() if r['name']==fqdn]
                    # Exercise the SDK's own pagination, including empty last page.
                    page=int(parse_qs(url.query).get('page',['1'])[0]); items=items[(page-1)*2:page*2]
                    self.reply({'result':items,'result_info':{'page':page,'per_page':2,'count':len(items),'total_count':sum(r['name']==fqdn for r in records.values())}})
                return
            control_path=run/'peer-control.json'; control=json.loads(control_path.read_text()) if control_path.exists() else {}
            if control.get('reject_next_write'):
                control_path.write_text('{}'); self.reply({'result':None,'errors':[{'code':1004,'message':'local rejection'}]},403); return
            if self.command=='POST':
                if any(r['name']==body['name'] and r['type']==body['type'] and r['content']==body['content'] for r in records.values()):
                    self.reply({'result':None,'errors':[{'code':81057,'message':'duplicate'}]},400); return
                ident=uuid.uuid4().hex; records[ident]={'id':ident,'name':body['name'],'type':body['type'],'content':body['content'],'ttl':body['ttl'],'proxied':body['proxied'],'proxiable':True,'comment':'peer preserved comment','tags':['proof:preserve'],'settings':{'ipv4_only':False}}
            elif self.command=='PATCH':
                if ident not in records: self.reply({'result':None},404); return
                records[ident].update(body)
            else: self.reply({'result':None},405); return
            if records[ident]['proxied']: records[ident]['ttl']=1
            save()
            if control.get('drop_next_write'):
                control_path.write_text('{}'); self.close_connection=True; self.connection.shutdown(2); self.connection.close(); return
            self.reply({'result':records[ident]})
server=ThreadingHTTPServer(('127.0.0.1',a.port),Peer)
(run/'peer-ready.json').write_text(json.dumps({'proxy':f'http://127.0.0.1:{server.server_port}','ca':str(crt),'scope':'local protocol peer only'})+'\n')
server.serve_forever()

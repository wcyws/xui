#!/usr/bin/env python3
"""Normal HTTP/Task/VM proof. Profile is local 0600; credentials are never printed.
Preparation is explicit and replaces the authorized test VM's XUI state after backup.
Requires paramiko, built xnode/xnode-agent, and the normal running Controller.
The test LAN uses Fake-IP DNS: the explicit test Freedom rule permits only TCP
443 to 198.18.0.0/15. This is fixture configuration, not an executor bypass.
"""
import argparse, json, os, pathlib, shlex, time, urllib.request, urllib.error, uuid
import paramiko


def request(base, method, path, body=None):
    data=None if body is None else json.dumps(body).encode()
    req=urllib.request.Request(base+'/api/v1'+path,data=data,method=method,headers={'Content-Type':'application/json'})
    try:
        with urllib.request.urlopen(req, timeout=40) as r: envelope=json.load(r)
    except urllib.error.HTTPError as e:
        raise RuntimeError(f'{method} {path}: HTTP {e.code}') from None
    if not envelope.get('ok'): raise RuntimeError(f'{method} {path}: API failed')
    return envelope['data']

def task(base, task):
    deadline=time.monotonic()+300
    while time.monotonic()<deadline:
        got=request(base,'GET','/tasks/'+task['id'])
        if got['status'] not in ('queued','running'):return got
        time.sleep(1)
    raise RuntimeError('Task deadline exceeded')

def connect(profile):
    if os.stat(profile).st_mode & 0o077: raise RuntimeError('profile must be restricted to owner')
    d=json.load(open(profile));c=paramiko.SSHClient();c.set_missing_host_key_policy(paramiko.AutoAddPolicy())
    c.connect(d['host'],port=d.get('ssh_port') or 22,username=d['username'],password=d['password'],timeout=15)
    return d,c

def remote(c,command):
    _,out,err=c.exec_command("set -e\n"+command,timeout=300)
    value=out.read();error=err.read();code=out.channel.recv_exit_status()
    if code:raise RuntimeError(f'VM command failed with exit {code}')
    return value

def main():
    p=argparse.ArgumentParser();p.add_argument('--profile',required=True);p.add_argument('--base-url',required=True);p.add_argument('--out',required=True);p.add_argument('--prepare-vm',action='store_true');p.add_argument('--binaries');p.add_argument('--check',action='store_true');p.add_argument('--exercise-failures',action='store_true',help='Temporarily reject each selected test VM port, verify failure and recovery, then restore the firewall')
    args=p.parse_args();out=pathlib.Path(args.out);out.mkdir(parents=True,exist_ok=True);os.chmod(out,0o700)
    base=args.base_url.rstrip('/');d,c=connect(args.profile)
    if args.prepare_vm:
        identity=out/'identity.json'
        if identity.exists(): node_id=json.load(open(identity))['node_id']
        else:
            credential=request(base,'POST','/credentials',{'name':'Probe proof SSH','type':'password','username':d['username'],'secret':d['password']})
            node=request(base,'POST','/nodes',{'alias':'Two-ingress probe VM','host':d['host'],'port':d.get('ssh_port') or 22,'credential':credential['id']})
            node_id=node['ID'];identity.write_text(json.dumps({'node_id':node_id}))
        print('Persisted Node',node_id,flush=True)
        remote(c,'systemctl stop xnode-agent xray 2>/dev/null || true')
        remote(c,"""backup=/root/xui-probe-2056/backup-$(date +%s); mkdir -p "$backup"; for path in /var/lib/xui /etc/xui /opt/xui /usr/local/bin/xnode /usr/local/bin/xnode-agent /etc/systemd/system/xnode-agent.service /etc/systemd/system/xray.service; do if [ -e "$path" ]; then mkdir -p "$backup$(dirname "$path")"; mv "$path" "$backup$path"; fi; done; systemctl daemon-reload""")
        admitted=request(base,'POST',f'/nodes/{node_id}/bootstrap',{'node_release':'v0.1.3','core':{'type':'xray','version':'26.7.28','api_address':'127.0.0.1:10085'}})
        boot=task(base,admitted);(out/'bootstrap.json').write_text(json.dumps(boot,indent=2))
        if boot['status']!='succeeded':raise RuntimeError('normal bootstrap failed; inspect safe Task')
        sftp=c.open_sftp()
        for name in ['xnode','xnode-agent']:
            target='/root/xui-probe-2056/'+name;sftp.put(str(pathlib.Path(args.binaries)/name),target);sftp.chmod(target,0o755)
        sftp.close()
        remote(c,'install -m755 /root/xui-probe-2056/xnode /usr/local/bin/xnode; xnode upgrade -agent-binary /root/xui-probe-2056/xnode-agent >/root/xui-probe-2056/upgrade.log; systemctl restart xnode-agent')
        client='probe-'+uuid.uuid4().hex[:8]
        request(base,'POST','/clients',{'id':client,'name':'Probe existing user','email':client+'@example.test','vless_uuid':str(uuid.uuid4()),'hy2_auth':'probe-'+uuid.uuid4().hex,'xray_user_stat_identity':client+'@example.test'})
        request(base,'POST',f'/clients/{client}/assign',{'node_id':node_id,'inbound_ids':['probe-443','probe-8443'],'enabled':True})
        request(base,'PATCH',f'/clients/{client}/traffic-policy',{'quota_bytes':10000000000,'enabled':True})
        request(base,'PATCH',f'/nodes/{node_id}/traffic-policy',{'quota_bytes':10000000000,'node_usage_mode':'sum_in_out'})
        keys=remote(c,"find /opt/xui -type f -name xray -print").decode()
        binary=keys.strip().splitlines()[0]
        key_output=remote(c,shlex.quote(binary)+' x25519').decode()
        private=[line.split(':',1)[1].strip() for line in key_output.splitlines() if line.startswith('PrivateKey:')][0]
        inbounds=[]
        for id,port in [('probe-443',443),('probe-8443',8443)]:
            inbounds.append({'id':id,'tag':id,'protocol':'vless','listen':'0.0.0.0','port':port,'default_outbound_id':'direct','protocol_config':{'decryption':'none'},'transport':{'Kind':'raw','Raw':{}},'security':{'Kind':'reality','Reality':{'Target':'www.google.com:443','ServerNames':['www.google.com'],'PrivateKey':private,'ShortIDs':['aabbccdd']}}})
        request(base,'PATCH',f'/nodes/{node_id}/draft',{'inbounds':inbounds,'outbounds':[{'ID':'direct','Tag':'direct','Protocol':'freedom','Freedom':{'final_rules':[{'action':'allow','network':['tcp'],'port':[{'from':443,'to':443}],'ip':['198.18.0.0/15']}]}}],'core':{'core_type':'xray','target_version':'26.7.28','api_address':'127.0.0.1:10085'}})
        pushed=task(base,request(base,'POST',f'/nodes/{node_id}/push',{}));(out/'push.json').write_text(json.dumps(pushed,indent=2))
        if pushed['status']!='succeeded':raise RuntimeError('normal Push failed; inspect Task')
        selections=[{'node_id':node_id,'inbound_id':id,'client_id':client,'advertised':{'host':d['host'],'port':port},'tls':{'server_name':'www.google.com','reality_short_id':'aabbccdd'}} for id,port in [('probe-443',443),('probe-8443',8443)]]
        request(base,'PUT',f'/nodes/{node_id}/probe-selections',{'selections':selections})
        (out/'selection.json').write_text(json.dumps({'node_id':node_id,'client_id':client,'selections':selections},indent=2))
        print('Normal applied source and explicit two selections saved',flush=True)
    if args.check:
        fixture=json.load(open(out/'selection.json'));node_id=fixture['node_id']
        checked=task(base,request(base,'POST',f'/nodes/{node_id}/probe'))
        cards=request(base,'GET','/dashboard/nodes');card=next(x for x in cards if x['node_id']==node_id)
        stamp=str(time.time_ns());(out/('check-'+stamp+'.json')).write_text(json.dumps({'task':checked,'card':card},indent=2))
        print(json.dumps({'task':checked['status'],'management':card['management'],'results':[{'inbound':r['selection']['inbound_id'],'state':r['result']['state'] if r['result'] else None,'reason':r['result']['reason'] if r['result'] else None} for r in card['selections']]}),flush=True)
    if args.exercise_failures:
        fixture=json.load(open(out/'selection.json'));node_id=fixture['node_id']
        def check(label, failed_port=None):
            checked=task(base,request(base,'POST',f'/nodes/{node_id}/probe'))
            card=next(x for x in request(base,'GET','/dashboard/nodes') if x['node_id']==node_id)
            actual={r['selection']['inbound_id']:r['result']['state'] for r in card['selections']}
            expected={s['inbound_id']:('failed' if s['advertised']['port']==failed_port else 'success') for s in fixture['selections']}
            assert actual==expected, (label,actual)
            assert card['management']['state']=='ready'
            assert checked['status']==('failed' if failed_port else 'succeeded')
            (out/(label+'.json')).write_text(json.dumps({'task':checked,'card':card},indent=2))
            print(label,actual,checked['status'],flush=True)
        check('success')
        for selection in fixture['selections']:
            port=int(selection['advertised']['port'])
            rule=f'INPUT -p tcp --dport {port} -m comment --comment xui-probe-2056 -j REJECT'
            remote(c,'iptables -I '+rule)
            try: check('failure-'+str(port),port)
            finally: remote(c,'iptables -D '+rule)
            check('recovery-'+str(port))
        before=request(base,'GET',f'/nodes/{node_id}/probe-selections')
        for _ in range(3):
            request(base,'GET','/dashboard/nodes');request(base,'GET','/dashboard/summary');request(base,'GET',f'/nodes/{node_id}/probe-selections')
        after=request(base,'GET',f'/nodes/{node_id}/probe-selections')
        assert before==after
        (out/'get-only.json').write_text(json.dumps({'before':before,'after':after},indent=2))
    c.close()
if __name__=='__main__':main()

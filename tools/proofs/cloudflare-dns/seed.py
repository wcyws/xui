#!/usr/bin/env python3
"""Save a synthetic Node through normal APIs; no SSH/Node operation occurs."""
import argparse, json, pathlib, urllib.request
p=argparse.ArgumentParser();p.add_argument('--base',required=True);p.add_argument('--run',required=True);p.add_argument('--alias',default='Tern DNS Worker');a=p.parse_args()
def post(path,body):
    r=urllib.request.Request(a.base+path,data=json.dumps(body).encode(),headers={'Content-Type':'application/json'},method='POST')
    with urllib.request.urlopen(r) as response: return json.load(response)['data']
c=post('/api/v1/credentials',{'name':'DNS local unused SSH fixture','type':'password','username':'root','secret':'local-unused-fixture'})
n=post('/api/v1/nodes',{'alias':a.alias,'host':'127.0.0.1','port':9,'credential':c['id']})
pathlib.Path(a.run,'seed.json').write_text(json.dumps({'node_id':n['ID'],'alias':a.alias})+'\n')

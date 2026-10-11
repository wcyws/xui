import sqlite3,json,sys,pathlib
root=pathlib.Path(sys.argv[1]);db=sqlite3.connect(root/'controller.db');db.execute('PRAGMA busy_timeout=5000');mode=sys.argv[2]
if mode=='snapshot':
 schema=db.execute('SELECT type,name,tbl_name,sql FROM sqlite_master ORDER BY type,name').fetchall()
 tables={}
 def value(x):
  if isinstance(x,bytes):return {'type':'blob','hex':x.hex()}
  if isinstance(x,int):return {'type':'integer','decimal':str(x)}
  if isinstance(x,float):return {'type':'real','hex':x.hex()}
  return {'type':'null' if x is None else 'text','value':x}
 for typ,name,_,_ in schema:
  if typ!='table':continue
  q='"'+name.replace('"','""')+'"';cursor=db.execute('SELECT * FROM '+q+' ORDER BY rowid')
  tables[name]={'columns':[x[0] for x in cursor.description],'rows':[[value(v) for v in row] for row in cursor]}
 pathlib.Path(sys.argv[3]).write_text(json.dumps({'schema':schema,'tables':tables},indent=2))
elif mode=='fail':
 db.execute('ALTER TABLE node_observations RENAME TO proof_saved_observations');db.commit()
elif mode=='recover':
 db.execute('ALTER TABLE proof_saved_observations RENAME TO node_observations');db.commit()
elif mode=='raw':
 rows=db.execute('SELECT node_id,received_at,raw FROM node_observations').fetchall()
 for n,at,raw in rows:
  raw=bytes(raw);(root/'persisted-raw.json').write_bytes(raw)
  (root/'persisted-meta.json').write_text(json.dumps({'node_id':n,'received_at':at}))
else:raise RuntimeError(mode)

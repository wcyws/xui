"""Private, behavior-preserving Go overlay for GET vs default polling evidence."""
import json, pathlib, sys
root=pathlib.Path(sys.argv[1]).resolve(); repo=pathlib.Path(__file__).resolve().parents[2]
root.mkdir(parents=True,exist_ok=True)
replacements={}
for source, signatures in [('/usr/local/go/src/database/sql/sql.go',['func (db *DB) execDC(', 'func (db *DB) queryDC(']),(str(repo/'internal/controller/sshtransport/run.go'),['func (m *ConnectionManager) Run('])]:
 text=pathlib.Path(source).read_text()
 text=text.replace('import (','import (\n proofjson "encoding/json"\n proofos "os"\n proofruntime "runtime"\n prooftime "time"',1)
 for signature in signatures:
  start=text.index(signature);brace=text.index('{',start)+1
  kind='sql-exec' if 'execDC' in signature else 'sql-query' if 'queryDC' in signature else 'ssh-run'
  field='query' if kind.startswith('sql') else 'command'
  statement='''
 if proofPath := proofos.Getenv("XUI_OBSERVATION_PROOF_TRACE"); proofPath != "" {
  pcs:=make([]uintptr,40);n:=proofruntime.Callers(2,pcs);frames:=proofruntime.CallersFrames(pcs[:n]);stack:=[]string{}
  for {frame,more:=frames.Next();stack=append(stack,frame.Function);if !more {break}}
  raw,_:=proofjson.Marshal(map[string]any{"kind":"KIND","at":prooftime.Now().UTC(),"statement":FIELD,"stack":stack})
  f,e:=proofos.OpenFile(proofPath,proofos.O_CREATE|proofos.O_APPEND|proofos.O_WRONLY,0600);if e==nil {f.Write(append(raw,'\\n'));f.Close()}
 }
'''.replace('KIND',kind).replace('FIELD',field)
  text=text[:brace]+statement+text[brace:]
 dest=root/(pathlib.Path(source).parent.name+'-'+pathlib.Path(source).name);dest.write_text(text);replacements[source]=str(dest)
(root/'overlay.json').write_text(json.dumps({'Replace':replacements},indent=2))

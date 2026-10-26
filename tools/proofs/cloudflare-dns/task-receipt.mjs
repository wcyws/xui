import fs from 'node:fs';
import path from 'node:path';
import assert from 'node:assert/strict';

// A confirmed create belongs in the cleanup ledger even when its independent
// readback is unknown or the expected duplicate rejection is contradicted.
export function saveTaskReceipt(run, traces, task, want) {
 traces.push({task});
 fs.writeFileSync(path.join(run,'task-receipts.json'),JSON.stringify(traces,null,2));
 if(task.payload.operation==='create' && task.payload.mutation?.id) {
  const file=path.join(run,'own-record-ids.json');
  const ids=fs.existsSync(file)?JSON.parse(fs.readFileSync(file)):[];
  if(!ids.includes(task.payload.mutation.id)) ids.push(task.payload.mutation.id);
  fs.writeFileSync(file,JSON.stringify(ids,null,2));
  assert(ids.length<=3,'stop: this run has more than three confirmed create IDs');
 }
 assert.equal(task.payload.outcome,want);
 assert.equal(task.progress,want==='success'?100:0);
}

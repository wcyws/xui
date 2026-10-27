import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import assert from 'node:assert/strict';
import {saveTaskReceipt} from './task-receipt.mjs';

const run=fs.mkdtempSync(path.join(os.tmpdir(),'dns-receipt-'));
try {
 const traces=[];
 const receipt=(id,outcome)=>({id:'task-'+id,progress:outcome==='success'?100:0,payload:{operation:'create',mutation:{id},outcome}});
 assert.throws(()=>saveTaskReceipt(run,traces,receipt('readback-unknown','unknown'),'success'));
 assert.deepEqual(JSON.parse(fs.readFileSync(path.join(run,'own-record-ids.json'))),['readback-unknown']);
 assert.throws(()=>saveTaskReceipt(run,traces,receipt('unexpected-duplicate','success'),'failed'));
 assert.deepEqual(JSON.parse(fs.readFileSync(path.join(run,'own-record-ids.json'))),['readback-unknown','unexpected-duplicate']);
 assert.equal(JSON.parse(fs.readFileSync(path.join(run,'task-receipts.json'))).length,2);
 console.log('confirmed create IDs and safe Task receipts survive unknown readback and unexpected duplicate acceptance before outcome assertion stops the run');
} finally {fs.rmSync(run,{recursive:true});}

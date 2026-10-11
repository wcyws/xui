import assert from 'node:assert/strict';
import {createRequire} from 'node:module';
import {fileURLToPath} from 'node:url';
import path from 'node:path';
const repo=path.resolve(fileURLToPath(new URL('../..',import.meta.url)));const require=createRequire(repo+'/web/package.json');
const {createServer}=require('vite');const renderer=require('react-test-renderer');
const vite=await createServer({root:repo+'/web',server:{middlewareMode:true,hmr:false},optimizeDeps:{noDiscovery:true,include:[]},appType:'custom'});
globalThis.IS_REACT_ACT_ENVIRONMENT=true;
try{
 const rest=await vite.ssrLoadModule('/src/api/clientObservation.test.ts');await rest.testClientObservationREST(assert);
 const panel=await vite.ssrLoadModule('/src/features/traffic/ClientObservationPanel.test.tsx');await panel.testClientObservationPanel(assert,renderer);
 console.log('Client observation REST and component contracts passed');
}finally{await vite.close();}

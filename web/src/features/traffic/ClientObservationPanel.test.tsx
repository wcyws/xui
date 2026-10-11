import { ApiProvider } from '../../api';
import { unavailableApiClient } from '../../api/unavailableApiClient';
import type { ApiClient } from '../../api/ApiClient';
import type { ClientObservation } from '../../api/types';
import { ClientObservationPanel } from './ClientObservationPanel';
export async function testClientObservationPanel(assert: any, renderer: any) {
 const {create,act}=renderer;const pending:Array<{id:string;finish:(value:any)=>void}>=[];
 const makeApi=():ApiClient=>({...unavailableApiClient,getClientObservation:id=>new Promise(finish=>pending.push({id,finish}))});
 let api=makeApi(),id='A';let tree:any;
 const view=()=> <ApiProvider client={api}><input defaultValue="parent-edit" /><ClientObservationPanel clientId={id}/></ApiProvider>;
 const data=(client_id:string):ClientObservation=>({client_id,center_b:{value:{eligible:true,reason:'',expires_at:'2031-03-04T05:06:07.123456789Z'},unknown_reason:null,read_at:'2026-10-10T01:02:03.000000004Z'},nodes:[]});
 const text=(node:any):string=>typeof node==='string'?node:Array.isArray(node)?node.map(text).join(''):node?.children?text(node.children):'';
 const markup=()=>text(tree.toJSON());
 await act(()=>{tree=create(view());});assert.equal(pending.length,1);assert.equal(markup().includes('Reading B observation'),true);
 const oldA=pending[0];id='B';await act(()=>tree.update(view()));id='A';await act(()=>tree.update(view()));
 await act(()=>oldA.finish({ok:true,value:data('A')}));assert.equal(markup().includes('Center current B'),false);
 await act(()=>pending.at(-1)!.finish({ok:true,value:data('A')}));assert.equal(markup().includes('No current Bindings'),true);assert.equal(markup().includes('2031-03-04T05:06:07.123456789Z'),true);
 await act(()=>{void tree.root.findByType('button').props.onClick();});assert.equal(markup().includes('Center current B'),false);
 await act(()=>pending.at(-1)!.finish({ok:false,error:{phase:'fetch',cause:'internal',message:'read failed',code:'INTERNAL_ERROR',requestId:'failed'}}));assert.equal(markup().includes('B observation read failed'),true);assert.equal(markup().includes('INTERNAL_ERROR'),true);assert.equal(tree.root.findByType('input').props.defaultValue,'parent-edit');
 await act(()=>{void tree.root.findByType('button').props.onClick();});const oldSource=pending.at(-1)!;api=makeApi();await act(()=>tree.update(view()));const fresh=pending.at(-1)!;await act(()=>oldSource.finish({ok:true,value:data('wrong')}));assert.equal(markup().includes('Center current B'),false);await act(()=>fresh.finish({ok:true,value:data('A')}));
 await act(()=>{void tree.root.findByType('button').props.onClick();});const unmounted=pending.at(-1)!;await act(()=>tree.unmount());await act(()=>unmounted.finish({ok:true,value:data('A')}));
}

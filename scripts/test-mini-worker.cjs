// Fixture-only worker UX regressions. Never creates live work orders or payments.
const {test}=require('node:test'),assert=require('node:assert/strict'),fs=require('node:fs'),vm=require('node:vm'),path=require('node:path'),ts=require('typescript');
const base=path.resolve('apps/wechat-worker-mini/miniprogram');
const item=(id='item-1')=>({id,name:'水管维修',quantity:80,unit:'米',serviceDescription:'约定服务说明',serviceNotice:'注意事项',customerMedia:[],evidencePairs:[{unitNo:1}]});
const makeOrder=()=>({id:'work-1',workOrderNo:'WO-TEST',orderNo:'ORDER',status:'IN_SERVICE',version:2,appointmentAt:'2027-01-01T08:00:00+08:00',appointmentSlot:'08:00',appointmentSlotLabel:'08:00–10:00',serviceAddress:'测试街道',customerName:'测试客户',customerMobile:'13800138000',items:[item()]});
function setup(options={}){
 let state=structuredClone(options.order||makeOrder()),definition,serial=0;const modules=new Map(),storage={'fixpro.worker.accessToken':'account-a','fixpro.worker.profile':{id:'a'}},toasts=[],uploads=[],binds=[],replacements=[],deletions=[],previews=[],downloads=[],submissions=[],commands=[],reschedules=[],navigations=[],scroll=[];
 let chosen=options.files||[],confirm=true;const failed=new Set(options.failFiles||[]);let unknownBind=!!options.unknownBind;
 const services={
  getWorkOrder:async()=>structuredClone(state),uploadEvidence:async(id,file,progress)=>{uploads.push(file);progress?.(40);if(failed.delete(file))throw Error('网络中断');return{id:String(++serial),mediaType:file.includes('video')?'VIDEO':'IMAGE'}},
  bindEvidence:async(id,mediaId,stage,itemId,unitNo)=>{binds.push({mediaId,stage,itemId,unitNo});const i=state.items.find(i=>i.id===itemId);let p=i.evidencePairs.find(p=>p.unitNo===unitNo);if(!p){p={unitNo};i.evidencePairs.push(p)};const k=stage==='BEFORE'?'before':'after';if(p[k])throw Error('slot filled');p[k]={id:'e-'+mediaId,mediaId,stage,url:'/media/'+mediaId,mediaType:'IMAGE'};if(unknownBind){unknownBind=false;throw Error('响应丢失')}},
  replaceEvidence:async(id,eid,mediaId,old)=>{replacements.push({eid,mediaId,old});for(const i of state.items)for(const p of i.evidencePairs)for(const k of ['before','after'])if(p[k]?.id===eid)p[k]={...p[k],mediaId,url:'/media/'+mediaId}},
  deleteEvidence:async(id,eid,old,version)=>{deletions.push({eid,old,version});for(const i of state.items)for(const p of i.evidencePairs)for(const k of ['before','after'])if(p[k]?.id===eid){if(p[k].mediaId!==old)throw Error('照片已更换');delete p[k]}},
  submitCompletion:async(...args)=>{submissions.push(args);state.status='WAITING_QA_AUDIT'},commandWorkOrder:async(...args)=>commands.push(args),workerReturn:async()=>{},workerReschedule:async(...args)=>reschedules.push(args),
  listWorkOrders:async()=>({items:[],total:0}),getWorkerOverview:async()=>({summary:[],todos:[]}),...options.services,
 };
 const wx={
  getStorageSync:k=>storage[k],setStorageSync:(k,v)=>storage[k]=v,removeStorageSync:k=>delete storage[k],showToast:o=>toasts.push(o.title),
  chooseMedia:async()=>({tempFiles:chosen.map(p=>({tempFilePath:p,fileType:p.includes('video')?'video':'image',size:options.sizes?.[p]??1024}))}),
  getFileSystemManager:()=>({statSync:p=>({size:options.sizes?.[p]??1024})}),
  showModal:o=>{if((o.confirmText||'').length>4){o.fail?.({errMsg:'showModal:fail confirmText length should not larger than 4'});return}o.success({confirm,content:'已与客户沟通'})},showActionSheet:async()=>({tapIndex:0}),
  downloadFile:o=>{downloads.push(o);o.success({statusCode:200,tempFilePath:'/local'+o.url.split('/').at(-1)})},previewImage:o=>previews.push(o),previewMedia:o=>previews.push(o),
  navigateTo:async o=>navigations.push(o),switchTab:async o=>navigations.push(o),setClipboardData:o=>navigations.push(o),makePhoneCall:o=>navigations.push(o),pageScrollTo:o=>scroll.push(o.selector),stopPullDownRefresh(){},
 };
 function load(file){const absolute=path.resolve(file);if(absolute.endsWith('/services/work-orders.ts'))return services;if(absolute.endsWith('/config/env.ts'))return{getApiBaseUrl:()=> 'http://localhost:8080'};if(modules.has(absolute))return modules.get(absolute);const exports={};modules.set(absolute,exports);const source=ts.transpileModule(fs.readFileSync(absolute,'utf8'),{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2022}}).outputText;vm.runInNewContext(source,{exports,Error,console,wx,setInterval:()=>1,clearInterval(){},getCurrentPages:()=>[],Page:o=>definition=o,require:p=>load(path.resolve(path.dirname(absolute),p)+'.ts')});return exports}
 function page(relative='pages/work-order-detail/index.ts'){load(path.join(base,relative));const p={data:structuredClone(definition.data)};for(const[k,v]of Object.entries(definition))if(typeof v==='function')p[k]=v.bind(p);p.setData=function(patch){for(const[k,v]of Object.entries(patch)){const parts=k.replace(/\[(\d+)\]/g,'.$1').split('.');let dst=this.data;for(const part of parts.slice(0,-1))dst=dst[part];dst[parts.at(-1)]=v}};p.data.orderId='work-1';return p}
 return{page,services,wx,storage,toasts,uploads,binds,replacements,deletions,previews,downloads,submissions,commands,reschedules,navigations,scroll,workflow:()=>load(path.join(base,'services/workflow.ts')),files:v=>chosen=v,confirm:v=>confirm=v,state:()=>state,setState:v=>state=structuredClone(v)}
}
const event=(item='item-1',stage='BEFORE',extra={})=>({currentTarget:{dataset:{item,stage,...extra}}});
const settle=async()=>{for(let i=0;i<8;i++)await new Promise(r=>setImmediate(r))};

test('batch photos use distinct stage slots independent of purchased quantity and remain previewable',async()=>{
 const h=setup({files:['/a.jpg','/b.jpg']}),p=h.page();await p.load();await p.chooseMedia(event());assert.equal(h.binds.length,2);assert.deepEqual(h.binds.map(b=>b.unitNo),[1,2]);assert.equal(p.data.order.items[0].before.length,2);assert.equal(p.data.uploadBusy,false);assert.equal(p.data.missing.length,1);await settle();await p.previewMedia(event('item-1','BEFORE',{kind:'BEFORE',id:p.data.order.items[0].before[1].id}));assert.equal(h.previews[0].urls.length,2);assert.match(h.previews[0].current,/2$/);assert.ok(h.downloads.every(d=>d.header.Authorization==='Bearer account-a'))
})
test('media preparation sends compressed files, reuses them on retry, and blocks oversize videos',async()=>{
 const MB=1024*1024
 const h=setup({files:['/large.jpg','/video.mp4','/video-too-large.mp4'],sizes:{'/large.jpg':5*MB,'/small.jpg':512*1024,'/video.mp4':27*MB,'/video-small.mp4':12*MB,'/video-too-large.mp4':104*MB},failFiles:['/small.jpg']})
 let imageCalls=0, videoCalls=0
 h.wx.getImageInfo=async()=>({width:4000,height:3000})
 h.wx.compressImage=async options=>{imageCalls++;assert.equal(options.compressedWidth,2048);return{tempFilePath:'/small.jpg'}}
 h.wx.compressVideo=async()=>{videoCalls++;return{tempFilePath:'/video-small.mp4'}}
 const p=h.page()
 await p.load()
 await p.chooseMedia(event())
 assert.deepEqual(h.uploads,['/small.jpg','/video-small.mp4'])
 const queued=p.data.uploads.find(q=>q.path==='/small.jpg')
 assert.match(p.data.uploads.find(q=>q.path==='/video-too-large.mp4').error,/20 MB/)
 await p.retryUpload(event('','',{key:queued.key}))
 assert.deepEqual(h.uploads,['/small.jpg','/video-small.mp4','/small.jpg'])
 assert.equal(imageCalls,1)
 assert.equal(videoCalls,1)
})
test('partial failure keeps successful photos; retry sends only the failed file',async()=>{
 const h=setup({files:['/a.jpg','/b.jpg','/c.jpg'],failFiles:['/b.jpg']}),p=h.page();await p.load();await p.chooseMedia(event());assert.equal(p.data.order.items[0].before.length,2);const failed=p.data.uploads.find(q=>q.status==='failed');assert.ok(failed);await p.retryUpload(event('', '',{key:failed.key}));assert.equal(p.data.order.items[0].before.length,3);assert.deepEqual(h.uploads,['/a.jpg','/b.jpg','/c.jpg','/b.jpg']);assert.equal(h.binds.filter(b=>b.unitNo===1).length,1)
})
test('unknown binding result is reconciled without uploading or binding a second time',async()=>{
 const h=setup({files:['/a.jpg'],unknownBind:true}),p=h.page();await p.load();await p.chooseMedia(event());assert.equal(p.data.uploads[0].status,'failed');await p.retryUpload(event('','',{key:p.data.uploads[0].key}));assert.equal(h.uploads.length,1);assert.equal(h.binds.length,1);assert.equal(p.data.order.items[0].before.length,1)
})
test('replacement opens file selection directly; cancellation preserves the original photo',async()=>{
 const order=makeOrder();order.items[0].evidencePairs[0].before={id:'old-e',mediaId:'old-m',stage:'BEFORE',mediaType:'IMAGE',url:'/old'};
 const h=setup({order,files:['/new.jpg']}),p=h.page();await p.load();const choose=h.wx.chooseMedia;
 h.wx.chooseMedia=async()=>{throw {errMsg:'chooseMedia:fail cancel'}};
 await p.chooseMedia(event('item-1','BEFORE',{evidence:'old-e'}));assert.equal(h.uploads.length,0);assert.equal(p.data.order.items[0].before[0].mediaId,'old-m');assert.equal(p.data.uploadBusy,false);
 h.wx.chooseMedia=choose;await p.chooseMedia(event('item-1','BEFORE',{evidence:'old-e'}));assert.equal(h.replacements[0].eid,'old-e');assert.equal(h.replacements[0].old,'old-m');assert.equal(h.binds.length,0);assert.equal(p.data.order.items[0].before.length,1)
})
test('reviewed and finished work orders retain read-only galleries and video preview',async()=>{
 const order=makeOrder();order.status='WAITING_QA_AUDIT';order.items[0].evidencePairs[0].before={id:'video-e',mediaId:'video-m',stage:'BEFORE',mediaType:'VIDEO',url:'/video'};const h=setup({order}),p=h.page();await p.load();await settle();assert.equal(p.data.order.editableEvidence,false);assert.equal(h.downloads.length,0);await p.chooseMedia(event());assert.equal(h.uploads.length,0);await p.previewMedia(event('item-1','BEFORE',{kind:'BEFORE',id:'video-e'}));assert.equal(h.previews[0].sources[0].type,'video');order.status='FINISHED';h.setState(order);await p.load();assert.equal(p.data.order.items[0].before.length,1)
})
test('customer attachments support preview and failed downloads can be retried',async()=>{
 const order=makeOrder();order.items[0].customerMedia=[{id:'customer-photo',mediaType:'IMAGE',url:'/customer-photo'}];const h=setup({order});let fail=true;h.wx.downloadFile=o=>{if(fail)o.success({statusCode:500});else o.success({statusCode:200,tempFilePath:'/local-photo'})};const p=h.page();await p.load();await settle();assert.equal(p.data.order.items[0].customerMedia[0].failed,true);fail=false;await p.previewMedia(event('item-1','',{kind:'customer',id:'customer-photo'}));assert.equal(h.previews[0].current,'/local-photo')
})
test('completion draft survives page recreation, is isolated by account/work order and clears only on success',async()=>{
 const order=makeOrder();order.items[0].evidencePairs[0]={unitNo:1,before:{id:'b',mediaId:'b',url:'/b',stage:'BEFORE'},after:{id:'a',mediaId:'a',url:'/a',stage:'AFTER'}};const h=setup({order}),p=h.page();await p.load();p.updateSummary({detail:{value:'已完成维修，现场试水正常'}});const key=p.draftKey();p.onUnload();const q=h.page();await q.load();assert.equal(q.data.summary,'已完成维修，现场试水正常');await q.submit();assert.equal(h.submissions.length,1);assert.equal(h.storage[key],undefined);assert.equal(q.data.order.status,'WAITING_QA_AUDIT');assert.equal(q.data.order.editableEvidence,false);h.storage['fixpro.worker.profile']={id:'b'};h.storage['fixpro.worker.accessToken']='account-b';q.onShow();assert.equal(q.data.order,null);const r=h.page();assert.notEqual(r.draftKey(),key)
})
test('completion locates missing evidence and blocks incomplete upload queues, not just short summaries',async()=>{
 const h=setup({files:['/a.jpg'],failFiles:['/a.jpg']}),p=h.page();await p.load();p.updateSummary({detail:{value:'已处理完成并检查正常'}});await p.submit();assert.equal(h.submissions.length,0);assert.equal(h.scroll.at(-1),'#evidence-item-1');await p.chooseMedia(event());await p.submit();assert.equal(h.submissions.length,0);assert.equal(h.scroll.at(-1),'#evidence')
})
test('commands are locked before confirmation; uploader also blocks commands and completion',async()=>{
 const h=setup(),p=h.page();await p.load();let confirm;h.wx.showModal=o=>confirm=()=>o.success({confirm:true});const pending=p.command('START');await p.command('START');assert.equal(p.data.busy,true);confirm();await pending;assert.equal(h.commands.length,1);p.data.uploadBusy=true;await p.command('START');await p.submit();assert.equal(h.commands.length,1);assert.equal(h.submissions.length,0)
})
test('reschedule uses daytime picker and explicit customer confirmation with China timezone',async()=>{
 const h=setup(),p=h.page();await p.load();p.reschedule();assert.deepEqual(Array.from(p.data.daytimeSlots,x=>x.value),['08:00','10:00','12:00','14:00','16:00']);p.data.newDate='2030-01-01';p.data.newSlot='20:00';p.data.communicationConfirmed=true;await p.saveReschedule();assert.equal(h.reschedules.length,0);p.data.newSlot='10:00';p.data.communicationConfirmed=false;await p.saveReschedule();assert.equal(h.reschedules.length,0);p.confirmCommunication();await p.saveReschedule();assert.equal(h.reschedules[0][1],'2030-01-01T10:00:00+08:00')
})
test('slot allocation fills holes and respects 32 files per stage; one required pair for 80 units',()=>{
 const h=setup(),flow=h.workflow(),i=item();i.evidencePairs=[{unitNo:1,before:{id:'a'}},{unitNo:3,before:{id:'c'}}];assert.deepEqual(Array.from(flow.nextSlots(i,'BEFORE',[2])).slice(0,2),[4,5]);assert.equal(flow.missingEvidence(makeOrder()).length,2);assert.equal(flow.cardView({...makeOrder(),status:'ARRIVED'}).primary,'开始服务');assert.equal(flow.canEditEvidence('WAITING_QA_AUDIT'),false)
})
test('workbench status counts navigate to matching filter; lists support search/pagination and discard stale reads',async()=>{
 const h=setup();h.services.getWorkerOverview=async()=>({summary:[{key:'arrival',label:'待上门',value:101}],todos:[{...makeOrder(),status:'ARRIVED'}]});const bench=h.page('pages/workbench/index.ts');bench.onShow();await settle();assert.equal(bench.data.summary[0].value,101);await bench.openFilter({currentTarget:{dataset:{key:'arrival'}}});assert.equal(h.storage['fixpro.worker.orderFilter'],'arrival');assert.equal(h.navigations.at(-1).url,'/pages/work-orders/index');const calls=[];h.services.listWorkOrders=async(status,q,page)=>{calls.push({status,q,page});return{items:Array.from({length:page===1?20:1},(_,i)=>({...makeOrder(),id:String((page-1)*20+i)})),total:21}};const list=h.page('pages/work-orders/index.ts');list.onShow();await settle();assert.equal(calls[0].status,'arrival');list.loadMore();await settle();assert.equal(list.data.items.length,21);assert.equal(list.data.hasMore,false);list.inputKeyword({detail:{value:' 测试街道 '}});list.search();await settle();assert.equal(calls.at(-1).q,'测试街道');let resolve;h.services.listWorkOrders=()=>new Promise(r=>resolve=r);const old=list.load();h.services.listWorkOrders=async()=>({items:[{...makeOrder(),id:'latest'}],total:1});await list.load();resolve({items:[{...makeOrder(),id:'stale'}],total:1});await old;assert.equal(list.data.items[0].id,'latest')
})

test('an old refresh cannot erase newly uploaded evidence',async()=>{
 const h=setup({files:['/a.jpg']}),p=h.page();await p.load();const stale=structuredClone(h.state());let resolve,first=true;h.services.getWorkOrder=async()=>{if(first){first=false;return new Promise(r=>resolve=r)}return structuredClone(h.state())};const refreshing=p.load();await p.chooseMedia(event());assert.equal(p.data.order.items[0].before.length,1);resolve(stale);await refreshing;assert.equal(p.data.order.items[0].before.length,1);assert.equal(p.data.loading,false)
})
test('download callbacks cannot restore another account’s customer attachments',async()=>{
 const order=makeOrder();order.items[0].customerMedia=[{id:'private',url:'/private',mediaType:'IMAGE'}];const h=setup({order});let response;h.wx.downloadFile=o=>response=o;const p=h.page();await p.load();h.storage['fixpro.worker.accessToken']='account-b';p.onShow();response.success({statusCode:200,tempFilePath:'/private-local'});await settle();assert.equal(p.data.order,null)
})

test('delete confirms, locks duplicate taps, refreshes gallery and requires the missing photo before completion',async()=>{
 const order=makeOrder();order.items[0].evidencePairs[0].before={id:'old-e',mediaId:'old-m',stage:'BEFORE',url:'/old'};
 const h=setup({order}),p=h.page();await p.load();const e=event('item-1','BEFORE',{evidence:'old-e'});
 h.confirm(false);await p.deleteMedia(e);assert.equal(h.deletions.length,0);assert.equal(p.data.order.items[0].before.length,1);
 let confirm;h.wx.showModal=o=>confirm=()=>o.success({confirm:true});const pending=p.deleteMedia(e);await p.deleteMedia(e);assert.equal(p.data.busy,true);confirm();await pending;
 assert.equal(h.deletions.length,1);assert.equal(h.deletions[0].old,'old-m');assert.equal(p.data.order.items[0].before.length,0);assert.equal(p.data.missing.length,2);assert.equal(p.data.busy,false);
 p.updateSummary({detail:{value:'现场已经维修完成'}});await p.submit();assert.equal(h.submissions.length,0);
 h.files(['/new.jpg']);await p.chooseMedia(event());assert.equal(h.binds.at(-1).unitNo,1);assert.equal(p.data.order.items[0].before.length,1)
})
test('delete failure preserves photo; submitted evidence cannot be deleted',async()=>{
 const order=makeOrder();order.items[0].evidencePairs[0].before={id:'e',mediaId:'m',stage:'BEFORE',url:'/m'};
 const h=setup({order,services:{deleteEvidence:async()=>{throw Error('照片已被更换，请刷新')}}}),p=h.page();await p.load();await p.deleteMedia(event('item-1','BEFORE',{evidence:'e'}));assert.equal(p.data.order.items[0].before.length,1);assert.match(h.toasts.at(-1),/照片已被更换/);assert.equal(p.data.busy,false);
 order.status='WAITING_QA_AUDIT';h.setState(order);await p.load();await p.deleteMedia(event('item-1','BEFORE',{evidence:'e'}));assert.equal(h.deletions.length,0)
})

test('new visit keeps historical photos read-only and separates completion drafts',async()=>{
 const order=makeOrder();order.visitRound=2;order.visits=[{round:1,workerName:'原师傅',summary:'首次处理',reason:'再次处理'}];order.evidence=[{id:'history',mediaId:'old',visitRound:1,stage:'BEFORE',mediaType:'IMAGE',url:'/history'}];
 const h=setup({order}),p=h.page();await p.load();assert.equal(p.data.order.historyVisits[0].evidence.length,1);assert.equal(p.data.order.items[0].before.length,0);assert.match(p.draftKey(),/visit2$/);await p.previewHistory({currentTarget:{dataset:{id:'history'}}});assert.equal(h.previews[0].urls[0],'/localhistory');const key=p.draftKey();order.visitRound=3;h.setState(order);await p.load();assert.notEqual(p.draftKey(),key)
})

test('an upload selected for the preceding visit cannot bind to a new visit',async()=>{
 const h=setup({files:['/old-visit.jpg']}),p=h.page();await p.load();h.services.uploadEvidence=async()=>{const updated=h.state();updated.visitRound=2;h.setState(updated);return{id:'new-file'}};await p.chooseMedia(event());assert.equal(h.binds.length,0);assert.equal(p.data.uploads[0].status,'failed');assert.match(p.data.uploads[0].error,/上门安排已更新/)
})

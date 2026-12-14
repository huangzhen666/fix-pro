// Page logic regression using fixtures only. No live or real-payment orders are created.
const {test}=require('node:test'), assert=require('node:assert/strict'),fs=require('node:fs'),vm=require('node:vm'),ts=require('typescript');
class ApiError extends Error {constructor(code,message,status){super(message);this.code=code;this.status=status}}
const base='apps/wechat-mini/miniprogram/';
function legalConfigFor(wx){
 const exports={}
 const source=ts.transpileModule(fs.readFileSync(base+'services/legal-config.ts','utf8'),{compilerOptions:{module:ts.ModuleKind.CommonJS}}).outputText
 vm.runInNewContext(source,{wx,exports})
 return exports
}
function load(file,modules,wx){let page;const code=ts.transpileModule(fs.readFileSync(base+file,'utf8'),{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText;vm.runInNewContext(code,{exports:{},require:p=>p.endsWith('/guard')?{protectedPage:o=>page=o}:p.endsWith('/legal-config')?legalConfigFor(wx):modules[p.split('/').at(-1)]||{},wx,console,setTimeout,Error,getCurrentPages:()=>[]});page.setData=function(update,cb){for(const [key,value] of Object.entries(update)){const parts=key.replace(/\[(\d+)\]/g,'.$1').split('.');let obj=this.data;for(const p of parts.slice(0,-1))obj=obj[p];obj[parts.at(-1)]=value}cb?.()};return page}
const row=(id='1')=>({id,skuId:id,skuVersion:1,name:'水管维修',unit:'次',unitPrice:11800,quantity:1,subtotal:11800,coverImageUrl:'/cover',demandDescription:'',demandMedia:[],available:true,needsConfirmation:false});
function setup({ids=null,failLoad=false,create,envVersion='develop',items=[row('1'),row('2')]}={}){let reads=0,saves=0;const keys=[],payloads=[],scroll=[],saved=[];let firstFail=failLoad;const storage={'fixpro.checkoutCartItemIds':ids};const address={id:'a',city:'汉川市',detailAddress:'测试路6号',buildingDoor:'203室',contactName:'张三',contactMobile:'13800138000',isDefault:true};const wx={getAccountInfoSync:()=>({miniProgram:{envVersion}}),getStorageSync:k=>storage[k],removeStorageSync:k=>delete storage[k],showToast(){},redirectTo(){},navigateTo(){},navigateBack(){},showModal(){},pageScrollTo:o=>scroll.push(o.selector)};const page=load('pages/checkout/index.ts',{catalog:{getService:async id=>({...row(id),id,price:11800,publishedVersion:1})},session:{onSessionReset(){}},presentation:{mediaUrl:p=>p},demand:{demandFilled:items=>items.some(it=>it.demandDescription.trim()||it.demandMedia.length)},addresses:{listAddresses:async()=>[address],formatAddress:a=>a.city+a.detailAddress+a.buildingDoor},cart:{getCart:async()=>{reads++;if(firstFail){firstFail=false;throw Error('temporary')};return {items,itemCount:items.reduce((n,i)=>n+i.quantity,0),totalAmount:items.reduce((n,i)=>n+i.subtotal,0)}},saveDemand:async(...args)=>{saves++;saved.push(args)}},request:{request:async()=>({contactMobile:address.contactMobile}),ApiError,showApiError(){}},orders:{createOrder:async(payload,key)=>{keys.push(key);payloads.push(payload);return create?create(keys.length):{id:'new-order'}}}},wx);return {page,keys,payloads,scroll,storage,saved,counts:()=>({reads,saves})}}
function selectTime(page){page.openAppointmentPicker();page.chooseAppointmentSlot({currentTarget:{dataset:{value:'08:00'}}});page.confirmAppointmentPicker()}
test('default address and no notes: select daytime then submit direct service only',async()=>{const s=setup();await s.page.onLoad({skuId:'1',skuVersion:'1',quantity:'2'});assert.equal(s.page.data.loadError,'');assert.equal(s.page.data.hasDemand,false);assert.equal(s.counts().reads,0);assert.deepEqual(Array.from(s.page.data.appointmentSlots,x=>x.value),['08:00','10:00','12:00','14:00','16:00']);selectTime(s.page);await s.page.submit();assert.equal(s.payloads[0].directItem.quantity,2);assert.equal(s.payloads[0].directItem.demandDescription,'');assert.equal(s.payloads[0].cartItemIds,undefined)});
test('release checkout does not create an order while the legal publication is incomplete', async()=>{
 const s=setup({envVersion:'release'})
 await s.page.onLoad({skuId:'1',skuVersion:'1'})
 selectTime(s.page)
 await s.page.submit()
 assert.equal(s.keys.length,0)
 assert.equal(s.counts().saves,0)
})
test('retry preserves selected cart IDs after one-time storage was consumed',async()=>{const s=setup({ids:['2'],failLoad:true});await s.page.onLoad({});assert.equal(s.page.data.loadError,'temporary');await s.page.retryLoad();assert.equal(s.page.data.cart.items.length,1);assert.equal(s.page.data.cart.items[0].id,'2');assert.equal(s.page.data.totalText,'118.00');selectTime(s.page);await s.page.submit();assert.deepEqual(Array.from(s.payloads[0].cartItemIds),['2'])});
test('missing fields locate the correct row; cancelling appointment leaves confirmed value',async()=>{const s=setup();await s.page.onLoad({});await s.page.submit();assert.equal(s.scroll[0],'#appointment');selectTime(s.page);const original=s.page.data.appointmentSlot;s.page.openAppointmentPicker();s.page.chooseAppointmentSlot({currentTarget:{dataset:{value:'16:00'}}});s.page.cancelAppointmentPicker();assert.equal(s.page.data.appointmentSlot,original);s.page.data.selectedAddress=null;await s.page.submit();assert.equal(s.scroll.at(-1),'#service-address');assert.equal(s.keys.length,0)});
test('address return preserves draft and uploading prevents order creation',async()=>{const s=setup();await s.page.onLoad({});const draft=s.page.data.demandDraft;draft[0].demandDescription='上门前联系';s.page.demandChange({detail:{items:draft}});s.storage['fixpro.selectedAddress']={city:'汉川市',detailAddress:'另一地址',buildingDoor:'1号',contactName:'李四',contactMobile:'13900139000'};s.page.onShow();assert.equal(s.page.data.demandDraft[0].demandDescription,'上门前联系');selectTime(s.page);s.page.demandBusy({detail:{busy:true}});await s.page.submit();assert.equal(s.keys.length,0);s.page.demandBusy({detail:{busy:false}});await s.page.submit();assert.equal(s.counts().saves,2)});
test('unknown create result reuses key and skips saving deleted cart items on retry',async()=>{const s=setup({ids:['1'],create:n=>{if(n===1)throw new ApiError('NETWORK_ERROR','unknown');return {id:'created'}}});await s.page.onLoad({});selectTime(s.page);await s.page.submit();assert.equal(s.page.data.submissionUnknown,true);await s.page.submit();assert.equal(s.keys[0],s.keys[1]);assert.equal(s.counts().saves,1);assert.equal(s.page.data.submissionUnknown,false)});
test('background order refresh cannot silently advance a dirty demand draft version',async()=>{let version=1;const demand=()=>({orderId:'1',demandVersion:version,editable:true,readOnlyReason:'',items:[{itemId:'a',name:'服务',demandDescription:'原文',demandMedia:[]}]});const wx={showToast(){}};const page=load('pages/orders/detail.ts',{session:{onSessionReset(){}},demand:{getOrderDemand:async()=>demand()},request:{ApiError}},wx);page.data.orderId='1';await page.loadDemand();page.demandChange({detail:{items:[{...demand().items[0],demandDescription:'本机未保存'}]}});version=2;await page.loadDemand();assert.equal(page.data.demand.demandVersion,1);assert.equal(page.data.demandDraft[0].demandDescription,'本机未保存')});
function editorHarness({choose,upload,epoch=()=>0,mediaAPI={}}){
 let def;const events=[]
 const wx={chooseMedia:choose,showToast(){},getFileSystemManager:()=>({statSync:()=>({size:1024})}),...mediaAPI}
 const compile=file=>ts.transpileModule(fs.readFileSync(base+file,'utf8'),{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2020}}).outputText
 const media={}
 vm.runInNewContext(compile('services/upload-media.ts'),{exports:media,Error,wx})
 vm.runInNewContext(compile('components/demand-editor/index.ts'),{exports:{},Error,Component:o=>def=o,require:p=>p.endsWith('/cart')?{uploadDemand:upload}:p.endsWith('/session')?{sessionEpoch:epoch}:p.endsWith('/upload-media')?media:{download:async()=>'/temp/image'},wx,console})
 const obj={data:{...def.data,saving:false,conflict:false,previousItems:[],draft:[{itemId:'a',name:'服务A',demandDescription:'',demandMedia:[]},{itemId:'b',name:'服务B',demandDescription:'',demandMedia:[]}]},triggerEvent:(name,detail)=>events.push({name,detail})}
 for(const [key,fn] of Object.entries(def.methods))obj[key]=fn.bind(obj)
 obj.setData=function(update){for(const [key,value] of Object.entries(update)){const parts=key.replace(/\[(\d+)\]/g,'.$1').split('.');let dst=this.data;for(const part of parts.slice(0,-1))dst=dst[part];dst[parts.at(-1)]=value}}
 return {obj,events}
}
test('media picker cannot upload previous-session files after identity changes',async()=>{let epoch=0,resolve,uploads=0;const s=editorHarness({epoch:()=>epoch,choose:()=>new Promise(r=>resolve=r),upload:async()=>{uploads++;return{id:1,mediaType:'IMAGE'}}});const pending=s.obj.choose({currentTarget:{dataset:{id:'a'}}});epoch++;resolve({tempFiles:[{tempFilePath:'/private/file'}]});await pending;assert.equal(uploads,0);assert.equal(s.obj.data.uploading,false)});
test('failed upload is not a valid attachment and retry attaches by stable service ID',async()=>{let uploadCalls=0;const s=editorHarness({choose:async()=>({tempFiles:[{tempFilePath:'/file'}]}),upload:async()=>{if(++uploadCalls===1)throw Error('upload failed');return{id:7,mediaType:'IMAGE'}}});await s.obj.choose({currentTarget:{dataset:{id:'a'}}});assert.equal(s.obj.data.draft[0].demandMedia.length,0);assert.equal(s.obj.data.uploadError,'upload failed');s.obj.data.draft.reverse();await s.obj.retry();assert.equal(s.obj.data.draft[0].itemId,'b');assert.equal(s.obj.data.draft[0].demandMedia.length,0);assert.equal(s.obj.data.draft[1].demandMedia[0].id,'7');assert.equal(s.obj.data.pendingPath,'')});

test('customer attachments upload the smaller image and reject a video still oversized after compression',async()=>{
 const MB=1024*1024
 let file={tempFilePath:'/original.jpg',fileType:'image',size:4*MB}
 const uploads=[]
 const s=editorHarness({
  choose:async options=>{assert.deepEqual(Array.from(options.sizeType),['compressed']);return{tempFiles:[file]}},
  upload:async path=>{uploads.push(path);return{id:1,mediaType:'IMAGE'}},
  mediaAPI:{
   getImageInfo:async()=>({width:3000,height:4000}),
   compressImage:async options=>{assert.equal(options.compressedHeight,2048);return{tempFilePath:'/small.jpg'}},
   compressVideo:async()=>({tempFilePath:'/still-too-large.mp4'}),
   getFileSystemManager:()=>({statSync:path=>({size:path==='/small.jpg'?500*1024:22*MB})}),
  },
 })
 const event={currentTarget:{dataset:{id:'a'}}}
 await s.obj.choose(event)
 assert.deepEqual(uploads,['/small.jpg'])
 file={tempFilePath:'/video.mp4',fileType:'video',size:30*MB}
 await s.obj.choose(event)
 assert.deepEqual(uploads,['/small.jpg'])
 assert.match(s.obj.data.uploadError,/20 MB/)
 assert.equal(s.obj.data.pendingPath,'')
})

test('selected cart notes and image/video IDs reach checkout unchanged and remain editable',async()=>{
 const media=[{id:'image-7',mediaType:'IMAGE',url:'/private/image'},{id:'video-8',mediaType:'VIDEO',url:'/private/video'}];
 const items=[{...row('1'),demandDescription:'未选服务备注'}, {...row('2'),demandDescription:'先电话联系，门铃坏了',demandMedia:media}];
 const s=setup({ids:['2'],items}); await s.page.onLoad({}); assert.equal(s.page.data.cart.items.length,1); assert.equal(s.page.data.hasDemand,true); assert.equal(s.counts().saves,0);
 s.page.openDemand(); assert.equal(s.page.data.editorItems[0].demandDescription,'先电话联系，门铃坏了'); assert.deepEqual(Array.from(s.page.data.editorItems[0].demandMedia,m=>m.id),['image-7','video-8']);
 const draft=s.page.data.editorItems.map(i=>({...i,demandDescription:i.demandDescription+'，请自带梯子'})); s.page.saveDemandDraft({detail:{items:draft}}); assert.equal(s.page.data.showDemandEditor,false);
 selectTime(s.page); await s.page.submit(); assert.equal(s.saved.length,1); assert.equal(s.saved[0][0],'2'); assert.equal(s.saved[0][1],'先电话联系，门铃坏了，请自带梯子'); assert.deepEqual(Array.from(s.saved[0][2]),['image-7','video-8']); assert.deepEqual(Array.from(s.payloads[0].cartItemIds),['2']); assert.equal(items[0].demandDescription,'未选服务备注');
});

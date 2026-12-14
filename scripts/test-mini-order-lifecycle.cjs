const {test}=require('node:test')
const assert=require('node:assert/strict')
const vm=require('node:vm')
const fs=require('node:fs')
const ts=require('typescript')
const root='apps/wechat-mini/miniprogram/'
function harness(){
 let now=Date.parse('2026-11-20T02:00:00Z'),next=0,definition,confirm=true,cancelCalls=[]
 const timers=new Map(),toasts=[],navigations=[]
 class Clock extends Date{static now(){return now}}
 const wx={showModal:o=>o.success({confirm}),showToast:o=>toasts.push(o),navigateTo:o=>navigations.push(o),redirectTo:async o=>navigations.push(o),switchTab:async o=>navigations.push(o),getStorageSync(){throw Error('Unread storage must not drive real counts')},setStorageSync(){throw Error('Opening orders must not clear real counts')}}
 const context={Error,Date:Clock,setInterval:fn=>{const id=next++;timers.set(id,fn);return id},clearInterval:id=>timers.delete(id),setTimeout,console,wx,getCurrentPages:()=>[]}
 function load(file,deps){const module={exports:{}};vm.runInNewContext(ts.transpileModule(fs.readFileSync(root+file,'utf8'),{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2022}}).outputText,{...context,module,exports:module.exports,require:name=>{if(deps[name])return deps[name];throw Error(`Missing ${name}`)},Page:o=>{definition=o}});return module.exports}
 const lifecycle=load('services/order-lifecycle.ts',{'./orders':{cancelCustomerOrder:async id=>{cancelCalls.push(id)}}})
 const presentation=load('services/order-presentation.ts',{})
 const payment=load('services/payment.ts',{'./request':{},'../config/env':{}})
 function page(file,deps){deps={...deps,'../../services/payment':{isPaymentConfirmed:payment.isPaymentConfirmed,...deps['../../services/payment']}};load(file,{'../../services/order-presentation':presentation,'../../services/order-lifecycle':lifecycle,'../../services/guard':{protectedPage:o=>{definition=o}},...deps});const page={data:structuredClone(definition.data),setData(data,callback){Object.assign(this.data,data);callback?.()}};for(const[k,v]of Object.entries(definition))if(typeof v==='function')page[k]=v.bind(page);return page}
 return {page,lifecycle,wx,timers,toasts,navigations,cancelCalls,now:()=>now,advance:ms=>{now+=ms;for(const fn of [...timers.values()])fn()},confirm:v=>confirm=v,iso:delta=>new Date(now+delta).toISOString()}
}
const settle=async()=>{for(let i=0;i<8;i++)await new Promise(resolve=>setImmediate(resolve))}
test('countdown uses server clock, shows minutes/seconds, and never becomes negative',()=>{const h=harness(),owner={};h.lifecycle.setOrderClock(owner,h.iso(600000));let clock=h.lifecycle.orderCountdown(owner,h.iso(665000));assert.equal(clock.text,'1分05秒');h.advance(5000);assert.equal(h.lifecycle.orderCountdown(owner,h.iso(660000)).text,'1分00秒');h.advance(61000);clock=h.lifecycle.orderCountdown(owner,'2026-11-20T02:11:05Z');assert.equal(clock.seconds,0);assert.equal(clock.expired,true);assert.equal(clock.text,'0分00秒')})
test('timers are replaced/cleaned and expired refresh is throttled',()=>{const h=harness(),owner={};let ticks=0;h.lifecycle.startOrderClock(owner,()=>ticks++);assert.equal(h.timers.size,1);h.lifecycle.startOrderClock(owner,()=>ticks++);assert.equal(h.timers.size,1);assert.equal(h.lifecycle.shouldRefreshExpiredOrder(owner,true),true);assert.equal(h.lifecycle.shouldRefreshExpiredOrder(owner,true),false);h.advance(5000);assert.equal(h.lifecycle.shouldRefreshExpiredOrder(owner,true),true);h.lifecycle.stopOrderClock(owner);assert.equal(h.timers.size,0)})
test('cancel confirmation decline does not send a cancellation',async()=>{const h=harness();h.confirm(false);assert.equal(await h.lifecycle.confirmCancelCustomerOrder('12'),false);assert.equal(h.cancelCalls.length,0);h.confirm(true);assert.equal(await h.lifecycle.confirmCancelCustomerOrder('12'),true);assert.deepEqual(h.cancelCalls,['12'])})
test('profile keeps the actual unpaid count after opening and returning, then updates cancellation',async()=>{const h=harness();let count=51;const p=h.page('pages/profile/index.ts',{
 '../../services/session':{ensureReady:async()=>{},updateCustomer(){},onSessionReset(){},hasSession:()=>true,openLogin(){}},'../../services/request':{request:async()=>({displayName:'客户',mobileMasked:'138****0000'}),download:async()=>''},'../../services/cart':{getCart:async()=>({itemCount:0})},'../../services/addresses':{listAddresses:async()=>[]},'../../services/orders':{getCustomerOrderCounts:async()=>({pendingPayment:count,pendingService:0,inService:0,pendingRating:0,returned:0})}})
 await p.onShow();await settle();assert.equal(p.data.orderCounts.pendingPayment,51);p.openOrders({currentTarget:{dataset:{status:'PENDING_PAYMENT'}}});assert.equal(p.data.orderCounts.pendingPayment,51);p.onHide();assert.equal(h.timers.size,0);await p.onShow();await settle();assert.equal(p.data.orderCounts.pendingPayment,51);count=50;h.advance(5000);await settle();assert.equal(p.data.orderCounts.pendingPayment,50);p.onHide()
})
function orderDeps(h){let cancelled=false;const item={id:'1',orderNo:'TEST',status:'PENDING_CONFIRMATION',paymentRequired:true,paidAmount:0,totalAmount:100,canCancel:true,paymentExpiresAt:h.iso(2000),createdAt:h.iso(0),items:[],workOrders:[],itemCount:1};return {item,cancel:()=>{cancelled=true},isCancelled:()=>cancelled,deps:{'../../services/orders':{listCustomerOrders:async()=>({items:cancelled?[]:[item],serverNow:h.iso(0)})},'../../services/status':{statusLabel:v=>v}}}}
test('unpaid list exposes cancel without navigation, removes cancelled row and stops its timer',async()=>{const h=harness(),state=orderDeps(h);const p=h.page('pages/orders/index.ts',state.deps);state.deps['../../services/orders'].customerOrderStage=item=>item.status==='PENDING_CONFIRMATION'?'PENDING_PAYMENT':item.status;p.onLoad({status:'PENDING_PAYMENT'});p.onShow();await settle();assert.equal(p.data.items[0].countdownText,'0分02秒');state.cancel();await p.cancelOrder({currentTarget:{dataset:{id:'1'}}});assert.equal(p.data.items.length,0);assert.deepEqual(h.cancelCalls,['1']);assert.equal(h.navigations.length,0);p.onHide();assert.equal(h.timers.size,0);assert.match(fs.readFileSync(root+'pages/orders/index.wxml','utf8'),/catchtap="cancelOrder"/)})
test('returning from background recalculates expiry and asks server to remove expired rows',async()=>{const h=harness(),state=orderDeps(h);state.deps['../../services/orders'].customerOrderStage=()=> 'PENDING_PAYMENT';let requests=0;state.deps['../../services/orders'].listCustomerOrders=async()=>{requests++;return {items:h.now()>=Date.parse(state.item.paymentExpiresAt)?[]:[state.item],serverNow:h.iso(0)}};const p=h.page('pages/orders/index.ts',state.deps);p.onLoad({status:'PENDING_PAYMENT'});p.onShow();await settle();p.onHide();h.advance(5000);p.onShow();await settle();assert.equal(p.data.items.length,0);assert.equal(requests,2);p.onHide()})
test('detail countdown hides absolute deadline and cancellation does not wait for demand loading',async()=>{const h=harness();let cancelled=false;const detail={id:'1',orderNo:'T',status:'PENDING_CONFIRMATION',totalAmount:100,createdAt:h.iso(0),workOrders:[],items:[]};const deps={
 '../../services/session':{onSessionReset(){}},'../../services/demand':{getOrderDemand:()=>new Promise(()=>{}),updateOrderDemand(){}},'../../services/request':{ApiError:class extends Error{},download:async()=>''},
 '../../services/orders':{getCustomerOrder:async()=>({...detail,status:cancelled?'CANCELLED':detail.status}),getWorkOrderTimeline:async()=>({items:[]})},
 '../../services/payment':{getPayment:async()=>({required:true,status:cancelled?'CLOSED':'UNPAID',orderStatus:cancelled?'CANCELLED':'PENDING_CONFIRMATION',paidAmount:0,canCancel:!cancelled,expiresAt:h.iso(65000),serverNow:h.iso(0),payments:[]}),payOrder(){},waitPayment(){}}}
 const p=h.page('pages/orders/detail.ts',deps);p.data.orderId='1';p.onShow();await settle();assert.equal(p.data.countdownText,'1分05秒');assert.equal(p.data.payment.canCancel,true);cancelled=true;await p.cancelOrder();assert.deepEqual(h.cancelCalls,['1']);assert.equal(p.data.order.status,'CANCELLED');assert.equal(p.data.cancelling,false);p.onHide();assert.equal(h.timers.size,0);const template=fs.readFileSync(root+'pages/orders/detail.wxml','utf8');assert.doesNotMatch(template,/支付截止/);assert.match(template,/bindtap="cancelOrder"/)
})
test('active detail countdown reaches zero and refreshes server cancellation without a negative timer',async()=>{const h=harness();const expires=h.iso(2000);const p=h.page('pages/orders/detail.ts',{
 '../../services/session':{onSessionReset(){}},'../../services/demand':{getOrderDemand:async()=>({items:[],editable:true})},'../../services/request':{ApiError:class extends Error{},download:async()=>''},
 '../../services/orders':{getCustomerOrder:async()=>({id:'1',status:h.now()>=Date.parse(expires)?'CANCELLED':'PENDING_CONFIRMATION',totalAmount:100,createdAt:h.iso(0),workOrders:[],items:[]})},
 '../../services/payment':{getPayment:async()=>({required:true,status:h.now()>=Date.parse(expires)?'CLOSED':'UNPAID',orderStatus:h.now()>=Date.parse(expires)?'CANCELLED':'PENDING_CONFIRMATION',paidAmount:0,canCancel:h.now()<Date.parse(expires),expiresAt:expires,serverNow:h.iso(0),payments:[]})}})
 p.data.orderId='1';p.onShow();await settle();assert.equal(p.data.countdownText,'0分02秒');h.advance(2500);assert.equal(p.data.paymentExpired,true);await settle();assert.equal(p.data.order.status,'CANCELLED');assert.equal(p.data.payment.canCancel,false);p.onHide()
})
test('pagination can reach orders beyond the first fifty',async()=>{const h=harness();const pages=[];const p=h.page('pages/orders/index.ts',{
 '../../services/status':{statusLabel:v=>v},'../../services/orders':{customerOrderStage:()=> 'PENDING_PAYMENT',listCustomerOrders:async(status,page)=>{pages.push(page);return{items:Array.from({length:page===1?50:1},(_,i)=>({id:String((page-1)*50+i+1),status:'PENDING_CONFIRMATION',paymentRequired:true,paidAmount:0,totalAmount:100,canCancel:true})),total:51,serverNow:h.iso(0)}}}})
 p.onLoad({status:'PENDING_PAYMENT'});p.onShow();await settle();assert.equal(p.data.hasMore,true);p.loadMore();await settle();assert.equal(p.data.items.length,51);assert.equal(p.data.hasMore,false);assert.deepEqual(pages,[1,2]);p.onHide()
})

test('unpaid cashier is focused, defers notes until requested and opens success page after server-confirmed payment',async()=>{
 const h=harness();let paid=false,demandReads=0,payCalls=0;const titles=[];h.wx.setNavigationBarTitle=o=>titles.push(o.title)
 const detail={id:'cashier',orderNo:'TEST-CASHIER',status:'PENDING_CONFIRMATION',totalAmount:23456,createdAt:h.iso(0),workOrders:[],items:[{name:'水管维修',quantity:2},{name:'漏水检测',quantity:1},{name:'防水维修',quantity:1}]}
 const p=h.page('pages/orders/detail.ts',{
  '../../services/session':{onSessionReset(){}},'../../services/demand':{getOrderDemand:async()=>{demandReads++;return{items:[],editable:true}}},'../../services/request':{ApiError:class extends Error{},download:async()=>''},
  '../../services/orders':{getCustomerOrder:async()=>({...detail})},
  '../../services/payment':{getPayment:async()=>({required:true,status:paid?'PAID':'UNPAID',orderStatus:'PENDING_CONFIRMATION',paidAmount:paid?23456:0,totalAmount:23456,canCancel:!paid,expiresAt:h.iso(65000),serverNow:h.iso(0),payments:[]}),payOrder:async()=>{payCalls++;paid=true},waitPayment:async()=>({status:'PAID',totalAmount:23456,paidAmount:23456})}
 })
 p.data.orderId='cashier';p.onShow();await settle();assert.equal(p.data.paymentPending,true);assert.equal(p.data.showPaymentDetails,false);assert.equal(p.data.order.totalAmountText,'234.56');assert.equal(p.data.paymentServiceSummary,'水管维修 × 2、漏水检测 × 1 等3项服务');assert.equal(demandReads,0);assert.equal(payCalls,0);assert.equal(titles.at(-1),'订单支付')
 p.togglePaymentDetails();await settle();assert.equal(p.data.showPaymentDetails,true);assert.equal(demandReads,1);p.togglePaymentDetails();assert.equal(p.data.showPaymentDetails,false)
 await p.pay();await settle();assert.equal(payCalls,1);assert.equal(p.data.paymentResultReady,true);assert.equal(p.data.paying,false);assert.equal(h.navigations.at(-1).url,'/pages/checkout/result?id=cashier');assert.equal(demandReads,1);p.onHide()
})

test('payment cancellation/failure keeps cashier retryable and blocks duplicate payment and cancellation',async()=>{
 const h=harness();let fail,payCalls=0;const p=h.page('pages/orders/detail.ts',{
  '../../services/session':{onSessionReset(){}},'../../services/demand':{getOrderDemand:async()=>({items:[],editable:true})},'../../services/request':{ApiError:class extends Error{},download:async()=>''},
  '../../services/orders':{getCustomerOrder:async()=>({id:'1',status:'PENDING_CONFIRMATION',totalAmount:100,createdAt:h.iso(0),workOrders:[],items:[]})},
  '../../services/payment':{getPayment:async()=>({required:true,status:'UNPAID',orderStatus:'PENDING_CONFIRMATION',paidAmount:0,canCancel:true,expiresAt:h.iso(65000),serverNow:h.iso(0),payments:[]}),payOrder:()=>{payCalls++;return new Promise((_,reject)=>fail=reject)},waitPayment:async()=>({paidAmount:0})}
 })
 p.data.orderId='1';p.onShow();await settle();const paying=p.pay();await p.pay();await p.cancelOrder();assert.equal(payCalls,1);assert.equal(h.cancelCalls.length,0);fail(Error('已取消付款，订单仍待支付'));await paying;assert.equal(p.data.paying,false);assert.equal(p.data.paymentPending,true);assert.equal(p.data.showPaymentDetails,false);assert.match(h.toasts.at(-1).title,/取消付款/);p.onHide()
})

function cashier(h,{getPayment,payOrder=async()=>{},waitPayment=async()=>({})}={}){
 return h.page('pages/orders/detail.ts',{
  '../../services/session':{onSessionReset(){}},'../../services/demand':{getOrderDemand:async()=>({items:[],editable:true})},'../../services/request':{ApiError:class extends Error{},download:async()=>''},
  '../../services/orders':{getCustomerOrder:async()=>({id:'success-order',status:'PENDING_CONFIRMATION',totalAmount:100,createdAt:h.iso(0),workOrders:[],items:[]})},
  '../../services/payment':{getPayment,payOrder,waitPayment}
 })
}
const paidOverview={required:true,status:'PAID',totalAmount:100,paidAmount:100,orderStatus:'PENDING_CONFIRMATION',payments:[]}
test('already confirmed checkout goes to result once; opening paid order directly stays on its detail',async()=>{
 for(const fromCheckout of [true,false]){
  const h=harness(),p=cashier(h,{getPayment:async()=>paidOverview});p.onLoad({id:'success-order',pay:fromCheckout?'1':undefined});await settle()
  if(fromCheckout){assert.equal(h.navigations.length,1);assert.equal(h.navigations[0].url,'/pages/checkout/result?id=success-order');await p.load();assert.equal(h.navigations.length,1)}
  else{assert.equal(h.navigations.length,0);assert.equal(p.data.paymentPending,false)}
  p.onHide()
 }
})
test('result navigation failure is retryable without charging twice or expanding full detail',async()=>{
 const h=harness();let payCalls=0,attempts=0;h.wx.redirectTo=async o=>{if(++attempts===1)throw Error('navigation failed');h.navigations.push(o)}
 const p=cashier(h,{getPayment:async()=>({...paidOverview,status:'UNPAID',paidAmount:0,canCancel:true}),payOrder:async()=>{payCalls++},waitPayment:async()=>paidOverview});p.data.orderId='success-order';p.onShow();await settle();await p.pay();assert.equal(p.data.paymentResultReady,true);assert.equal(p.data.paymentPending,true);assert.equal(p.data.paying,false);assert.equal(h.navigations.length,0);await p.pay();assert.equal(payCalls,1);assert.equal(h.navigations.length,1);p.onHide()
})
test('success result rechecks server, presents two actions and opens order without a cashier redirect loop',async()=>{
 const h=harness();let reads=0;const p=h.page('pages/checkout/result.ts',{'../../services/payment':{getPayment:async id=>{reads++;assert.equal(id,'success-order');return paidOverview}},'../../services/session':{onSessionReset(){}}})
 await p.onLoad({id:'success-order',status:'PAID',amount:'999999'});p.onShow();assert.equal(reads,1);assert.equal(p.data.confirmed,true);assert.equal(p.data.title,'下单成功');await p.viewOrder();assert.equal(h.navigations.at(-1).url,'/pages/orders/detail?id=success-order');await p.goHome();assert.equal(h.navigations.at(-1).url,'/pages/home/index')
})
test('result never treats unpaid, partial receipt, refunded or closed orders as new success',async()=>{
 for(const payment of [{...paidOverview,status:'UNPAID'},{...paidOverview,paidAmount:1},{...paidOverview,status:'REFUNDED'},{...paidOverview,status:'CLOSED',orderStatus:'CANCELLED'}]){
  const h=harness(),p=h.page('pages/checkout/result.ts',{'../../services/payment':{getPayment:async()=>payment},'../../services/session':{onSessionReset(){}}});await p.onLoad({id:'1',status:'PAID'});assert.equal(p.data.confirmed,false);assert.notEqual(p.data.title,'下单成功')
 }
})
test('result supports delayed receipt retry and ignores late responses after unload',async()=>{
 const h=harness();let confirmed=false,resolve;const p=h.page('pages/checkout/result.ts',{'../../services/payment':{getPayment:async()=>confirmed?paidOverview:{...paidOverview,status:'UNPAID',paidAmount:0}},'../../services/session':{onSessionReset(){}}});await p.onLoad({id:'1'});assert.equal(p.data.retryable,true);confirmed=true;await p.load();assert.equal(p.data.confirmed,true)
 const q=h.page('pages/checkout/result.ts',{'../../services/payment':{getPayment:()=>new Promise(r=>resolve=r)},'../../services/session':{onSessionReset(){}}});const pending=q.onLoad({id:'2'});q.onUnload();resolve(paidOverview);await pending;assert.equal(q.data.confirmed,false)
})
test('missing result ID and request failure do not show a fabricated success',async()=>{
 const h=harness();let reads=0;const p=h.page('pages/checkout/result.ts',{'../../services/payment':{getPayment:async()=>{reads++;throw Error('temporary network failure')}},'../../services/session':{onSessionReset(){}}});await p.onLoad({status:'PAID'});assert.equal(reads,0);assert.equal(p.data.confirmed,false);assert.equal(p.data.retryable,false);await p.onLoad({id:'1'});assert.equal(p.data.confirmed,false);assert.equal(p.data.retryable,true);assert.equal(p.data.loading,false)
})

test('late payment callback cannot navigate after the cashier was unloaded',async()=>{
 const h=harness();let resolve,queries=0;const p=cashier(h,{getPayment:async()=>({...paidOverview,status:'UNPAID',paidAmount:0}),payOrder:()=>new Promise(r=>resolve=r),waitPayment:async()=>{queries++;return paidOverview}});p.data.orderId='success-order';p.onShow();await settle();const pending=p.pay();p.onUnload();resolve();await pending;assert.equal(h.navigations.length,0);assert.equal(queries,0)
})

test('rating refreshes server state and no longer submits an already rated work order',async()=>{
 const h=harness();let rated=false,calls=0;
 h.wx.showModal=o=>o.success({confirm:true,content:'5 regression checked'});
 const p=h.page('pages/orders/detail.ts',{
  '../../services/session':{onSessionReset(){}},'../../services/demand':{getOrderDemand:async()=>({items:[],editable:false})},'../../services/request':{ApiError:class extends Error{},download:async()=>''},
  '../../services/orders':{getCustomerOrder:async()=>({id:'1',status:'COMPLETED',totalAmount:100,createdAt:h.iso(0),items:[],workOrders:[{id:'w',status:'FINISHED',version:1,rated,evidence:[]}]}),getWorkOrderTimeline:async()=>({items:[]}),rateWorkOrder:async()=>{calls++;rated=true}},
  '../../services/payment':{getPayment:async()=>({required:true,status:'PAID',orderStatus:'COMPLETED',paidAmount:100,totalAmount:100,payments:[]})}
 });p.data.orderId='1';p.onShow();await settle();assert.equal(p.data.order.workOrders[0].rated,false);
 p.rating({currentTarget:{dataset:{workId:'w'}}});p.selectRating({currentTarget:{dataset:{stars:5}}});await p.submitRating();assert.equal(p.data.order.workOrders[0].rated,true);assert.equal(calls,1);
 await p.rating({currentTarget:{dataset:{workId:'w'}}});assert.equal(calls,1);p.onHide()
})

test('customer problems never present as completed, and historical visit photos remain separate',async()=>{
 const h=harness();const p=h.page('pages/orders/detail.ts',{
 '../../services/session':{onSessionReset(){}},'../../services/demand':{getOrderDemand:async()=>({items:[],editable:true})},'../../services/request':{ApiError:class extends Error{},download:async url=>{if(url==='/bad')throw Error('network');return '/local'+url}},
 '../../services/orders':{getCustomerOrder:async()=>({id:'1',status:'FULFILLING',totalAmount:100,createdAt:h.iso(0),items:[],workOrders:[{id:'w',status:'REWORK_REQUIRED',version:1,visitRound:2,visits:[{round:1,workerName:'原师傅'}],evidence:[{id:'old',visitRound:1,stage:'BEFORE',url:'/old'},{id:'new',visitRound:2,stage:'AFTER',url:'/bad'}]}]}),getWorkOrderTimeline:async()=>({items:[]})},
 '../../services/payment':{getPayment:async()=>({required:false,status:'PAID',orderStatus:'FULFILLING',paidAmount:100,totalAmount:100,payments:[]})}
 });p.data.orderId='1';p.onShow();await settle();assert.equal(p.data.order.stageLabel,'问题处理中');const w=p.data.order.workOrders[0];assert.equal(w.presentation.needsAcceptance,false);assert.equal(w.currentEvidence.length,1);assert.equal(w.currentEvidence[0].failed,true);assert.equal(w.historyVisits[0].evidence[0].id,'old');assert.equal(p.data.showOrderDetails,false);p.onHide()
})
test('rating requires tapping stars, accepts optional text and locks submission while preserving failed drafts',async()=>{
 const h=harness();let calls=0,finish;const p=h.page('pages/orders/detail.ts',{
 '../../services/session':{onSessionReset(){}},'../../services/demand':{getOrderDemand:async()=>({items:[],editable:false})},'../../services/request':{ApiError:class extends Error{},download:async()=>''},
 '../../services/orders':{getCustomerOrder:async()=>({id:'1',status:'COMPLETED',totalAmount:100,createdAt:h.iso(0),items:[],workOrders:[{id:'w',status:'FINISHED',version:1,evidence:[]}]}),getWorkOrderTimeline:async()=>({items:[]}),rateWorkOrder:()=>{calls++;return new Promise((_,reject)=>finish=reject)}},
 '../../services/payment':{getPayment:async()=>({required:false,status:'PAID',orderStatus:'COMPLETED',paidAmount:100,totalAmount:100,payments:[]})}
 });p.data.orderId='1';p.onShow();await settle();p.rating({currentTarget:{dataset:{workId:'w'}}});await p.submitRating();assert.equal(calls,0);p.selectRating({currentTarget:{dataset:{stars:4}}});p.inputRating({detail:{value:'师傅很细心'}});const pending=p.submitRating();await p.submitRating();p.closeRating();assert.equal(calls,1);assert.equal(p.data.ratingWorkId,'w');finish(Error('暂时无法提交'));await pending;assert.equal(p.data.ratingContent,'师傅很细心');assert.equal(p.data.ratingStars,4);assert.equal(p.data.ratingBusy,false);assert.match(p.data.ratingError,/暂时/);p.onHide()
})

test('slow photos do not block order information and late downloads cannot change a hidden page',async()=>{
 const h=harness();let downloaded;const p=h.page('pages/orders/detail.ts',{
 '../../services/session':{onSessionReset(){}},'../../services/demand':{getOrderDemand:async()=>({items:[],editable:false})},'../../services/request':{ApiError:class extends Error{},download:()=>new Promise(resolve=>downloaded=resolve)},
 '../../services/orders':{getCustomerOrder:async()=>({id:'1',status:'FULFILLING',totalAmount:100,createdAt:h.iso(0),items:[],workOrders:[{id:'w',status:'WAITING_ACCEPTANCE',version:1,evidence:[{id:'photo',url:'/slow',stage:'AFTER'}]}]}),getWorkOrderTimeline:async()=>({items:[]})},
 '../../services/payment':{getPayment:async()=>({required:false,status:'PAID',orderStatus:'FULFILLING',paidAmount:100,totalAmount:100,payments:[]})}
 });p.data.orderId='1';p.onShow();await settle();assert.equal(p.data.loading,false);assert.equal(p.data.order.stageLabel,'请确认服务结果');assert.equal(p.data.order.workOrders[0].currentEvidence[0].loading,true);p.onHide();downloaded('/late');await settle();assert.equal(p.data.order.workOrders[0].currentEvidence[0].url,'')
})

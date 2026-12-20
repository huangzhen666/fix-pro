const {test}=require('node:test')
const assert=require('node:assert/strict')
const vm=require('node:vm')
const fs=require('node:fs')
const ts=require('typescript')
function load(file,wx,dependencies={}){const module={exports:{}};const source=ts.transpileModule(fs.readFileSync(file,'utf8'),{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2022}}).outputText;vm.runInNewContext(source,{module,exports:module.exports,require:name=>{if(dependencies[name])return dependencies[name];throw new Error(name)},wx,setTimeout,console});return module.exports}
const path='apps/wechat-mini/miniprogram/services/payment.ts'
const overview={required:true,status:'UNPAID',totalAmount:100,paidAmount:0,refundedAmount:0,refundReserved:0,payments:[],mockEnabled:true,wechatEnabled:false}
function service({tools=true,url='http://localhost:8080',state=overview,outcome=0,wx={}}={}){const calls=[];const request=async r=>{calls.push(r);if(r.method==='GET')return state;if(r.url.endsWith('/mock'))return {accepted:true};return {payment:{channel:r.data.channel},ticket:'ticket',cloudEnv:'env',cloudFunction:'actual-fn'}};return {calls,api:load(path,{showActionSheet:o=>o.success({tapIndex:outcome}),...wx},{'./request':{request},'../config/env':{isDevtools:()=>tools,getApiBaseUrl:()=>url}})}}
test('both apps use the configured simulator API, with a localhost fallback', () => {
  let platform = 'devtools', version = 'develop'
  const wx = {getDeviceInfo: () => ({platform}), getAccountInfoSync: () => ({miniProgram: {envVersion: version}})}
  const dependencies = {'./deployment': {deployment: {trial: 'https://staging.test.invalid', release: 'https://api.test.invalid'}}}
  for (const app of ['wechat-mini', 'wechat-worker-mini']) {
    const file = `apps/${app}/miniprogram/config/env.ts`
    const env = load(file, wx, dependencies)
    const override = load(file, wx, {'./deployment': {
      deployment: {...dependencies['./deployment'].deployment, devtools: 'https://devtools-api.test.invalid'},
    }})
    platform = 'devtools'; version = 'develop'
    assert.equal(env.getApiBaseUrl(), 'http://localhost:8080')
    assert.equal(override.getApiBaseUrl(), 'https://devtools-api.test.invalid')
    platform = 'ios'
    assert.equal(env.getApiBaseUrl(), 'https://staging.test.invalid')
    assert.equal(override.getApiBaseUrl(), 'https://staging.test.invalid')
    version = 'release'; platform = 'devtools'
    assert.equal(env.getApiBaseUrl(), 'https://api.test.invalid')
    assert.equal(override.getApiBaseUrl(), 'https://api.test.invalid')
    assert.throws(() => load(file, wx, {'./deployment': {deployment: {}}}).getApiBaseUrl(), /服务地址暂未配置/)
  }
})
test('release config rejects local and placeholder hosts', () => {
  const {origin} = require('./configure-mini-release.cjs')
  for (const url of ['http://example.cn', 'https://api.example.com', 'https://127.0.0.1', 'https://localhost', 'https://api.company.com/v1']) {
    assert.throws(() => origin(url, '正式 API'))
  }
  assert.equal(origin('https://api.company.com/', '正式 API'), 'https://api.company.com')
})
test('explicit local success writes mock transaction and never opens real cashier',async()=>{const s=service({wx:{requestPayment:()=>{throw Error('real payment must not run')}}});await s.api.payOrder('1');assert.equal(s.calls[1].data.channel,'MOCK');assert.equal(s.calls[2].data.outcome,'SUCCESS')})
test('simulated cancel, failure and pending never report paid',async()=>{for(const outcome of [1,2,3]){const s=service({outcome});await assert.rejects(()=>s.api.payOrder('1'));assert.notEqual(s.calls[2].data.outcome,'SUCCESS')}})
test('disabled simulator and remote services never silently enable mock',async()=>{for(const options of [{state:{...overview,mockEnabled:false}},{url:'https://api.example.com'}]){const s=service(options);await assert.rejects(()=>s.api.payOrder('1'));assert.equal(s.calls.length,1)}})
test('phone cannot fall back to local mock',async()=>{const s=service({tools:false});await assert.rejects(()=>s.api.payOrder('1'));assert.equal(s.calls.length,1)})
test('phone uses real prepay and cancellation never writes mock success',async()=>{let paymentCalls=0;const s=service({tools:false,url:'https://staging.example.com',state:{...overview,mockEnabled:false,wechatEnabled:true},wx:{cloud:{init(){},callHTTPFunction:async o=>{assert.equal(o.path,'/wx-pay/prepay');return {data:{code:0,data:{data:{timeStamp:'1',nonceStr:'nonce',package:'prepay_id=test',signType:'RSA',paySign:'signature'}}}}}},requestPayment:o=>{paymentCalls++;o.fail({errMsg:'requestPayment:fail cancel'})}}});await assert.rejects(()=>s.api.payOrder('1'));assert.equal(s.calls[1].data.channel,'WECHAT');assert.equal(paymentCalls,1);assert.equal(s.calls.some(r=>r.url.endsWith('/mock')),false)})

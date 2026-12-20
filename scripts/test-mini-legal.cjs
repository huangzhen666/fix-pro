const assert = require('node:assert/strict')
const { test } = require('node:test')
const fs = require('node:fs')
const path = require('node:path')
const vm = require('node:vm')
const ts = require('typescript')

const root = path.resolve('apps/wechat-mini/miniprogram')
const read = file => fs.readFileSync(path.resolve(root, file), 'utf8')

function harness() {
  let loginCalls = 0
  let privacyOpens = 0
  let page
  const titles = [], links = []
  const wx = {
    getAccountInfoSync: () => ({ miniProgram: { envVersion: 'release' } }),
    switchTab() {},
    navigateTo: ({ url }) => links.push(url),
    setNavigationBarTitle: ({ title }) => titles.push(title),
    openPrivacyContract: () => { privacyOpens++ },
  }
  const mocks = {
    '../../services/request': { showApiError() {} },
    '../../services/session': {
      phoneLogin: async () => { loginCalls++ },
      hasSession: () => true,
    },
  }
  const cache = new Map()
  function load(relative) {
    const file = path.resolve(root, relative)
    if (cache.has(file)) return cache.get(file)
    const exports = {}
    cache.set(file, exports)
    const script = ts.transpileModule(read(file), {
      compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022 },
    }).outputText
    vm.runInNewContext(script, {
      exports, wx, Page: definition => { page = definition },
      require: request => mocks[request] ?? load(path.resolve(path.dirname(file), request + '.ts')),
    })
    return exports
  }
  function open(file) {
    load(file)
    page = { ...page, data: structuredClone(page.data), setData(change) { Object.assign(this.data, change) } }
    return page
  }
  return { open, links, titles, loginCalls: () => loginCalls, privacyOpens: () => privacyOpens }
}

test('正式版显示两份协议提示，微信返回手机号授权码即可登录', async () => {
  const h = harness()
  const login = h.open('pages/login/index.ts')
  login.onLoad({})
  login.terms()
  login.privacy()
  assert.deepEqual(h.links, ['/pages/legal/index?document=terms', '/pages/legal/index?document=privacy'])
  assert.match(read('pages/login/index.wxml'), /登录即表示你同意/)
  assert.doesNotMatch(read('pages/login/index.wxml'), /checkbox|termsAccepted|legalReady/)
  await login.login({ detail: { errMsg: 'getPhoneNumber:fail cancel' } })
  assert.equal(h.loginCalls(), 0)
  await login.login({ detail: { code: 'test-phone-authorization' } })
  assert.equal(h.loginCalls(), 1)
})

test('微信发起隐私授权时继续展示官方隐私指引并处理选择', () => {
  const h = harness()
  const login = h.open('pages/login/index.ts')
  login.onLoad({})
  const decisions = []
  login.requestPrivacy(result => decisions.push(result.event))
  login.privacy()
  assert.equal(h.privacyOpens(), 1)
  login.privacyDeclined()
  login.requestPrivacy(result => decisions.push(result.event))
  login.privacyAgreed()
  assert.deepEqual(decisions, ['disagree', 'agree'])
})

test('两份静态协议可查阅，首页无协议或营业执照入口', () => {
  const manifest = JSON.parse(read('app.json'))
  assert.ok(manifest.pages.includes('pages/legal/index'))
  const home = read('pages/home/index.wxml')
  assert.doesNotMatch(home, /pages\/legal|经营主体与资质/)
  assert.doesNotMatch(home, /showBusinessLicence|营业执照/)
  const profile = read('pages/profile/index.wxml')
  assert.deepEqual([...profile.matchAll(/document=(\w+)/g)].map(match => match[1]), ['terms', 'privacy'])
  assert.doesNotMatch(read('pages/legal/index.wxml'), /复制全文|联系公司客服|<button/)
  const h = harness()
  const legal = h.open('pages/legal/index.ts')
  legal.onLoad({ document: 'operator' })
  assert.equal(h.titles.at(-1), '用户协议')
  const terms = legal.data.document.sections.flatMap(section => section.paragraphs).join('\n')
  assert.match(terms, /不收空跑费或取消费/)
  assert.match(terms, /已完成且符合约定的部分，其余实付款原路退回/)
  assert.doesNotMatch(terms, /审阅稿|生效日期|经营主体与资质/)
  legal.onLoad({ document: 'privacy' })
  assert.equal(h.titles.at(-1), '隐私协议')
  const privacy = legal.data.document.sections.flatMap(section => section.paragraphs).join('\n')
  assert.match(privacy, /懂修匠（湖北）科技服务有限公司/)
  assert.match(privacy, /15897706069/)
  assert.match(privacy, /订单结束后 90 天，上传满 7 天/)
  assert.match(privacy, /撤回同意或注销账户/)
})

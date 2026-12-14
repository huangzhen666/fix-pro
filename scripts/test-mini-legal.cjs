const assert = require('node:assert/strict')
const { test } = require('node:test')
const fs = require('node:fs')
const path = require('node:path')
const vm = require('node:vm')
const ts = require('typescript')

const root = path.resolve('apps/wechat-mini/miniprogram')

function harness(envVersion, approved = false) {
  let calls = 0
  let page
  const titles = [], links = [], clipboard = [], contacts = []
  const wx = {
    getAccountInfoSync: () => ({ miniProgram: { envVersion } }),
    switchTab() {},
    navigateTo: ({ url }) => links.push(url),
    setNavigationBarTitle: ({ title }) => titles.push(title),
    setClipboardData: ({ data }) => clipboard.push(data),
    makePhoneCall: ({ phoneNumber }) => contacts.push(phoneNumber),
  }
  const mocks = {
    '../../services/request': { showApiError() {} },
    '../../services/session': {
      phoneLogin: async () => { calls++ },
      hasSession: () => true,
    },
  }
  const cache = new Map()
  function load(relative) {
    const file = path.resolve(root, relative)
    if (cache.has(file)) return cache.get(file)
    const exports = {}
    cache.set(file, exports)
    const script = ts.transpileModule(fs.readFileSync(file, 'utf8'), {
      compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022 },
    }).outputText
    vm.runInNewContext(script, {
      exports, wx, Page: definition => { page = definition },
      require: request => mocks[request] ?? load(path.resolve(path.dirname(file), request + '.ts')),
    })
    return exports
  }
  const config = load('services/legal-config.ts')
  if (approved) Object.assign(config.legalConfig, {
    registeredAddress: '测试登记住所',
    termsVersion: '1.0', termsDate: '2027-01-01',
    privacyVersion: '1.0', privacyDate: '2027-01-01',
    retentionSchedule: '测试保存期限', reviewedForRelease: true,
  })
  function open(file) {
    load(file)
    page = { ...page, data: structuredClone(page.data), setData(change) { Object.assign(this.data, change) } }
    return page
  }
  return { open, config, links, titles, clipboard, contacts, calls: () => calls }
}

test('login requires explicit agreement and keeps the privacy notice separate', async () => {
  const h = harness('develop')
  const login = h.open('pages/login/index.ts')
  login.onLoad({})
  login.terms()
  login.privacy()
  assert.deepEqual(h.links, ['/pages/legal/index?document=terms', '/pages/legal/index?document=privacy'])
  const event = { detail: { code: 'test-phone-authorization' } }
  await login.login(event)
  assert.equal(h.calls(), 0)
  login.acceptTerms({ detail: { value: ['terms'] } })
  await login.login(event)
  assert.equal(h.calls(), 1)
})

test('release login requires an approved legal configuration as well as agreement', async () => {
  for (const approved of [false, true]) {
    const h = harness('release', approved)
    const login = h.open('pages/login/index.ts')
    login.onLoad({})
    login.acceptTerms({ detail: { value: ['terms'] } })
    await login.login({ detail: { code: 'test-phone-authorization' } })
    assert.equal(h.calls(), approved ? 1 : 0)
  }
})

test('documents are public routes, carry the draft state, and can be copied in full', () => {
  const manifest = JSON.parse(fs.readFileSync(path.join(root, 'app.json'), 'utf8'))
  assert.ok(manifest.pages.includes('pages/legal/index'))
  const h = harness('release')
  const legal = h.open('pages/legal/index.ts')
  legal.onLoad({ document: '__invalid__' })
  assert.equal(h.titles.at(-1), '用户服务协议')
  legal.copyDocument()
  assert.match(h.clipboard.at(-1), /版本 1\.0 · 审阅稿/)
  assert.match(h.clipboard.at(-1), /超出原订单的项目不在现场提供或收费/)
  assert.match(h.clipboard.at(-1), /上门不另收费。将来如在小程序上架可单独购买的检测服务，按下单时显示并确认的价格收费/)
  assert.match(h.clipboard.at(-1), /实付金额全额原路退回。即使师傅已经出发、到场，或临时无法联系到你，也不收空跑费或取消费/)
  assert.match(h.clipboard.at(-1), /仅按订单明细结算已经实际完成且符合约定的部分，剩余实付金额原路退回/)
  assert.match(h.clipboard.at(-1), /质保随服务项目而定。经营者如提供额外质保，应在你下单前/)
  legal.onLoad({ document: 'privacy' })
  legal.callContact()
  assert.deepEqual(h.contacts, ['15897706069'])
  legal.copyDocument()
  assert.match(h.clipboard.at(-1), /版本 1\.0 · 审阅稿/)
  assert.match(h.clipboard.at(-1), /查阅、更正、删除、撤回和注销/)
  assert.match(h.clipboard.at(-1), /个人信息权利请求由公司客服受理/)
  assert.match(h.clipboard.at(-1), /订单结束后 90 天。上传满 7 天仍未被/)
  assert.match(h.clipboard.at(-1), /首发使用的外部服务为微信小程序/)
  assert.match(h.clipboard.at(-1), /生产数据库、附件使用的阿里云 OSS 存储空间和支付使用的腾讯云 CloudBase 环境均部署在中国内地/)
  legal.onLoad({ document: 'operator' })
  legal.copyDocument()
  assert.match(h.clipboard.at(-1), /懂修匠（湖北）科技服务有限公司/)
  assert.match(h.clipboard.at(-1), /91420984MAKM9JRX60/)
  assert.match(h.clipboard.at(-1), /霍城大道138号永和安门业公司内2栋1号厂房/)
  assert.match(h.clipboard.at(-1), /营业执照列明的许可经营项目　住宅室内装饰装修、建设工程施工/)
  assert.match(h.clipboard.at(-1), /小程序首发服务　全屋保洁/)
  assert.match(h.clipboard.at(-1), /住宅室内装饰装修、建设工程施工暂不纳入小程序首发服务/)
})

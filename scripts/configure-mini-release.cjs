const fs = require('node:fs')
const path = require('node:path')
const { isIP } = require('node:net')

const prefix = 'export const deployment = '
const root = path.resolve(__dirname, '..', 'apps')
const customerFile = path.join(root, 'wechat-mini/miniprogram/config/deployment.ts')
const workerFile = path.join(root, 'wechat-worker-mini/miniprogram/config/deployment.ts')

function read(file) {
  const source = fs.readFileSync(file, 'utf8')
  if (!source.startsWith(prefix)) throw new Error('部署配置格式错误')
  return JSON.parse(source.slice(prefix.length))
}

function origin(raw, label) {
  let url
  try { url = new URL(raw) } catch { throw new Error(`${label} 需要配置 HTTPS 域名`) }
  const host = url.hostname.replace(/^\[|\]$/g, '')
  if (url.protocol !== 'https:' || url.pathname !== '/' || url.port || url.username || url.password ||
      url.search || url.hash || !host.includes('.') || isIP(host) ||
      /(^|\.)(localhost|example\.(com|net|org|cn)|invalid|test)$/.test(host)) {
    throw new Error(`${label} 需要可用于微信合法域名的 HTTPS 根地址`)
  }
  return url.origin
}

function run(mode) {
  const customer = read(customerFile)
  const worker = read(workerFile)
  if (mode === '--write') {
    customer.trial = origin(process.env.MINI_TRIAL_API_URL ?? customer.trial, '客户体验 API')
    customer.release = origin(process.env.MINI_RELEASE_API_URL ?? customer.release, '客户正式 API')
    worker.trial = origin(process.env.WORKER_TRIAL_API_URL ?? process.env.MINI_TRIAL_API_URL ?? (worker.trial || customer.trial), '师傅体验 API')
    worker.release = origin(process.env.WORKER_RELEASE_API_URL ?? process.env.MINI_RELEASE_API_URL ?? (worker.release || customer.release), '师傅正式 API')
    fs.writeFileSync(customerFile, prefix + JSON.stringify(customer, null, 2) + '\n')
    fs.writeFileSync(workerFile, prefix + JSON.stringify(worker, null, 2) + '\n')
    console.log('已写入两端公开部署配置。请运行 npm run release:check 核验。')
    return
  }
  if (mode !== '--check') throw new Error('使用 --write 或 --check')
  origin(customer.trial, '客户体验 API')
  origin(customer.release, '客户正式 API')
  origin(worker.trial, '师傅体验 API')
  origin(worker.release, '师傅正式 API')
  console.log('客户端和师傅端 HTTPS 地址已通过本地校验')
}

if (require.main === module) {
  try { run(process.argv[2]) } catch (error) {
    console.error(error.message)
    process.exitCode = 1
  }
}

module.exports = { origin }

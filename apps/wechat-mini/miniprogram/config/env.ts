import { deployment } from './deployment'

export function isDevtools(): boolean {
 try { return wx.getDeviceInfo().platform === 'devtools' } catch { return false }
}

export function getApiBaseUrl(): string {
  const version = wx.getAccountInfoSync().miniProgram.envVersion
  if (version === 'develop' && isDevtools()) return deployment.devtools || 'http://localhost:8080'
  const url = version === 'release' ? deployment.release : deployment.trial
  if (!url) throw new Error('服务地址暂未配置，请联系公司客服')
  return url
}

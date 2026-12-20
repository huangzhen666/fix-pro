import { deployment } from './deployment'

export function getApiBaseUrl(): string {
  const version = wx.getAccountInfoSync().miniProgram.envVersion
  if (version === 'develop' && wx.getDeviceInfo?.().platform === 'devtools') return deployment.devtools || 'http://localhost:8080'
  const url = version === 'release' ? deployment.release : deployment.trial
  if (!url) throw new Error('服务地址暂未配置，请联系公司客服')
  return url
}

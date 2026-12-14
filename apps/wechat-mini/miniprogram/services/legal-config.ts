interface LegalConfig {
  businessModel: '' | 'self-operated'
  operatorName: string
  registrationNumber: string
  registeredAddress: string
  companyType: string
  establishedOn: string
  registrationAuthority: string
  registeredServiceScope: string
  registeredPermitScope: string
  launchServiceName: string
  serviceContact: string
  privacyContact: string
  termsVersion: string
  termsDate: string
  privacyVersion: string
  privacyDate: string
  retentionSchedule: string
  reviewedForRelease: boolean
}

// Enter verified public information only. Keep release approval off until the
// WeChat privacy notice and the actual operating procedures match these texts.
export const legalConfig: LegalConfig = {
  businessModel: 'self-operated',
  operatorName: '懂修匠（湖北）科技服务有限公司',
  registrationNumber: '91420984MAKM9JRX60',
  registeredAddress: '湖北省孝感市汉川市经济开发区霍城大道138号永和安门业公司内2栋1号厂房',
  companyType: '有限责任公司（自然人投资或控股）',
  establishedOn: '2026年9月15日',
  registrationAuthority: '汉川市市场监督管理局',
  registeredServiceScope: '住宅水电安装维护服务、家用电器安装服务、日用电器修理、家具安装和维修服务、日用产品修理、室内木门窗安装服务。',
  registeredPermitScope: '住宅室内装饰装修、建设工程施工（除核电站建设经营、民用机场建设）。',
  launchServiceName: '全屋保洁',
  serviceContact: '15897706069',
  privacyContact: '15897706069',
  termsVersion: '1.0',
  termsDate: '',
  privacyVersion: '1.0',
  privacyDate: '',
  retentionSchedule: '现场照片和视频。已关联订单或工单的影像，通常保留至订单结束后 90 天。上传满 7 天仍未被购物车、订单、工单或相关记录引用的影像，到期清理。售后、争议尚未处理完毕或依法仍需保存的，仅保留必要影像，相关处理结束且无需继续保存时删除。',
  reviewedForRelease: false,
}

export function legalReleaseReady(config: LegalConfig = legalConfig): boolean {
  return config.reviewedForRelease && config.businessModel === 'self-operated' && [
    config.operatorName, config.registrationNumber, config.registeredAddress,
    config.serviceContact, config.privacyContact, config.launchServiceName, config.termsVersion,
    config.termsDate, config.privacyVersion, config.privacyDate, config.retentionSchedule,
  ].every(value => value.trim().length > 0)
}

export function legalActionsAvailable(): boolean {
  return wx.getAccountInfoSync().miniProgram.envVersion !== 'release' || legalReleaseReady()
}

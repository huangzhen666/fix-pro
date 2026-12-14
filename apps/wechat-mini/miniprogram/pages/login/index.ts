import { showApiError } from '../../services/request'
import { phoneLogin, hasSession } from '../../services/session'
import { registerPrivacyListener, finishPrivacy, queuePrivacy, type PrivacyResolve } from '../../services/privacy'
import { legalActionsAvailable } from '../../services/legal-config'
import { openLegalDocument } from '../../services/legal-documents'
Page({
  data: { busy: false, error: '', returnUrl: '/pages/profile/index', showPrivacy: false, privacyTitle: '隐私保护指引', termsAccepted: false, legalReady: false },
  onLoad(options) {
    this.setData({ legalReady: legalActionsAvailable() })
    let target = '/pages/profile/index'
    try { if (options.returnUrl) target = decodeURIComponent(options.returnUrl) } catch { /* keep safe default */ }
    if (/^\/pages\/[a-z/-]+(?:\?[^#]*)?$/.test(target) && !target.startsWith('/pages/login/')) this.setData({ returnUrl: target })
    registerPrivacyListener()
    wx.getPrivacySetting?.({ success: r => this.setData({ privacyTitle: r.privacyContractName || '隐私保护指引' }) })
  },
  browse() { wx.switchTab({ url: '/pages/home/index' }) },
  onUnload() { finishPrivacy(this, false) },
  requestPrivacy(resolve: PrivacyResolve) {
    queuePrivacy(this, resolve)
    this.setData({ showPrivacy: true, error: '' })
  },
  stopPropagation() { /* keep taps inside the privacy dialog */ },
  privacyDeclined() {
    this.setData({ showPrivacy: false, error: '' })
    finishPrivacy(this, false)
  },
  privacy() {
    if (!this.data.showPrivacy || !wx.openPrivacyContract) { openLegalDocument('privacy'); return }
    wx.openPrivacyContract({ fail: () => openLegalDocument('privacy') })
  },
  privacyAgreed() {
    this.setData({ showPrivacy: false, error: '' })
    finishPrivacy(this, true)
  },
  terms() { openLegalDocument('terms') },
  acceptTerms(e: WechatMiniprogram.CheckboxGroupChange) {
    this.setData({ termsAccepted: e.detail.value.includes('terms'), error: '' })
  },
  promptTerms() {
    this.setData({ error: this.data.legalReady ? '请先阅读并勾选同意用户服务协议' : '正式协议暂未公示，请稍后再试' })
  },
  async login(e: any) {
    if (this.data.busy) return
    if (!this.data.legalReady || !this.data.termsAccepted) { this.promptTerms(); return }
    if (!e.detail.code) {
      const cancelled = /deny|cancel|privacy permission/i.test(e.detail.errMsg || '')
      this.setData({ error: cancelled ? '' : '未取得手机号授权，请重试' })
      return
    }
    this.setData({ busy: true, error: '' })
    try { await phoneLogin(e.detail.code); if (!hasSession()) return; const target = this.data.returnUrl; const tabs = ['/pages/home/index', '/pages/services/index', '/pages/profile/index']; if (tabs.includes(target.split('?')[0])) wx.switchTab({ url: target.split('?')[0] }); else wx.redirectTo({ url: target }) }
    catch (e) { this.setData({ error: e instanceof Error ? e.message : '登录失败，请重试' }); showApiError(e) }
    finally { this.setData({ busy: false }) }
  },
})

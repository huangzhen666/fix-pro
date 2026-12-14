import { legalDocuments, legalDocumentsAreDrafts, type LegalDocumentType } from '../../services/legal-documents'
import { legalConfig } from '../../services/legal-config'

Page({
  data: {
    document: legalDocuments.terms,
    isDraft: legalDocumentsAreDrafts,
    contactPhone: '',
    contactLabel: '',
  },
  onLoad(options) {
    const requested = options.document
    const document: LegalDocumentType = requested === 'privacy' || requested === 'operator' ? requested : 'terms'
    const phone = document === 'privacy' ? legalConfig.privacyContact : legalConfig.serviceContact
    this.setData({
      document: legalDocuments[document],
      contactPhone: /^1\d{10}$/.test(phone) ? phone : '',
      contactLabel: document === 'privacy' ? '拨打隐私受理电话' : '拨打售后电话',
    })
    wx.setNavigationBarTitle({ title: legalDocuments[document].title })
  },
  callContact() {
    if (this.data.contactPhone) wx.makePhoneCall({ phoneNumber: this.data.contactPhone })
  },
  copyDocument() {
    const { title, version, effectiveDate, sections } = this.data.document
    const heading = [
      version && `版本 ${version}`,
      this.data.isDraft ? '审阅稿 · 待正式公示' : `生效日期 ${effectiveDate}`,
    ].filter(Boolean).join(' · ')
    const text = [title, heading, ...sections.map(section => [section.title, ...section.paragraphs].join('\n'))].join('\n\n')
    wx.setClipboardData({ data: text, fail: () => wx.showToast({ title: '暂时无法复制，请重试', icon: 'none' }) })
  },
})

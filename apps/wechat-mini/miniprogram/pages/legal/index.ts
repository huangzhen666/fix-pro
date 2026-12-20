import { legalDocuments } from '../../services/legal-documents'

Page({
  data: {
    document: legalDocuments.terms,
  },
  onLoad(options) {
    const document = legalDocuments[options.document === 'privacy' ? 'privacy' : 'terms']
    this.setData({ document })
    wx.setNavigationBarTitle({ title: document.title })
  },
})

import { protectedPage } from '../../services/guard'
import { getPayment, isPaymentConfirmed } from '../../services/payment'
import { onSessionReset } from '../../services/session'

const requests = new WeakMap<object, number>()
const shownPages = new WeakSet<object>()
protectedPage({
  data: { orderId: '', loading: true, confirmed: false, title: '正在确认支付结果', message: '请稍候…', retryable: false, navigating: false },
  async onLoad(options: { id?: string }) {
    this.setData({ orderId: String(options.id || '') })
    await this.load()
  },
  onShow() {
    if (!shownPages.has(this)) { shownPages.add(this); return }
    if (!this.data.loading && this.data.orderId) void this.load()
  },
  onHide() { requests.set(this, (requests.get(this) || 0) + 1); this.setData({ loading: false, navigating: false }) },
  onUnload() { requests.set(this, (requests.get(this) || 0) + 1) },
  async load() {
    const generation = (requests.get(this) || 0) + 1
    requests.set(this, generation)
    this.setData({ loading: true, confirmed: false, retryable: false, title: '正在确认支付结果', message: '请稍候…' })
    try {
      if (!this.data.orderId) throw new Error('订单信息缺失，请返回我的订单查看')
      const payment = await getPayment(this.data.orderId)
      if (requests.get(this) !== generation) return
      if (isPaymentConfirmed(payment)) {
        this.setData({ confirmed: true, title: '下单成功', message: '已付款，您可在订单中查看上门安排' })
      } else if (payment.status === 'CLOSED' || payment.orderStatus === 'CANCELLED') {
        this.setData({ title: '订单已关闭', message: '请在订单详情中查看当前状态' })
      } else {
        this.setData({ title: '支付结果确认中', message: '请稍后重新确认，或前往订单查看', retryable: true })
      }
    } catch (error) {
      if (requests.get(this) === generation) this.setData({ title: '暂时无法确认支付结果', message: error instanceof Error ? error.message : '请稍后重试，或前往订单查看', retryable: !!this.data.orderId })
    } finally { if (requests.get(this) === generation) this.setData({ loading: false }) }
  },
  async viewOrder() {
    if (!this.data.orderId || this.data.navigating) return
    this.setData({ navigating: true })
    try { await wx.redirectTo({ url: `/pages/orders/detail?id=${encodeURIComponent(this.data.orderId)}` }) }
    catch { wx.showToast({ title: '订单打开失败，请重试', icon: 'none' }) }
    finally { this.setData({ navigating: false }) }
  },
  async goHome() {
    if (this.data.navigating) return
    this.setData({ navigating: true })
    try { await wx.switchTab({ url: '/pages/home/index' }) }
    catch { wx.showToast({ title: '首页打开失败，请重试', icon: 'none' }) }
    finally { this.setData({ navigating: false }) }
  },
})

onSessionReset(() => {
  for (const page of getCurrentPages()) {
    if (page.route !== 'pages/checkout/result') continue
    requests.set(page, (requests.get(page) || 0) + 1)
    page.setData({ orderId: '', loading: false, confirmed: false, retryable: false, title: '请重新登录后查看订单', message: '', navigating: false })
  }
})

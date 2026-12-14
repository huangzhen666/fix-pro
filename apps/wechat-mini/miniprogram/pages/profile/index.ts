import { startOrderClock, stopOrderClock } from '../../services/order-lifecycle'
import { ensureReady, updateCustomer, onSessionReset, hasSession, openLogin, type CustomerProfile } from '../../services/session'
import { request, download } from '../../services/request'
import { getCart } from '../../services/cart'
import { listAddresses, type CustomerAddress } from '../../services/addresses'
import { getCustomerOrderCounts } from '../../services/orders'

type OrderCounts = { pendingAcceptance?:number; pendingPayment: number; pendingService: number; inService: number; pendingRating: number; returned: number }
const emptyOrderCounts: OrderCounts = { pendingAcceptance:0, pendingPayment: 0, pendingService: 0, inService: 0, pendingRating: 0, returned: 0 }
let profileEpoch = 0
onSessionReset(() => {
  profileEpoch++
  for(const page of getCurrentPages()) if(page.route==='pages/profile/index'){stopOrderClock(page);page.setData({orderCounts:{...emptyOrderCounts}})}
})

Page({
  data: { displayName: '点击登录', mobileMasked: '', avatarPath: '', cartCount: 0, defaultAddress: null as CustomerAddress | null, orderCounts: emptyOrderCounts },
  async onShow() {
    stopOrderClock(this)
    const epoch = ++profileEpoch
    this.setData({ displayName: '点击登录', mobileMasked: '', avatarPath: '', cartCount: 0, defaultAddress: null, orderCounts: hasSession() ? this.data.orderCounts : {...emptyOrderCounts} })
    if (!hasSession()) return
    try { await ensureReady() } catch { return }
    let customer: CustomerProfile
    try { customer = await request<CustomerProfile>({ url: '/api/v1/mini/profile' }); if(epoch!==profileEpoch)return; updateCustomer(customer) } catch { return }
    this.setData({ displayName: customer.displayName, mobileMasked: customer.mobileMasked })
    if (customer.avatarUrl) download(customer.avatarUrl).then(avatarPath => this.setData({ avatarPath })).catch(() => {})
    Promise.all([getCart(), listAddresses()]).then(([cart, addresses]) => this.setData({ cartCount: cart.itemCount, defaultAddress: addresses.find(item => item.isDefault) || addresses[0] || null })).catch(() => {})
    if(epoch !== profileEpoch)return
    startOrderClock(this, () => { void this.refreshOrderCounts(epoch) }, 5000)
  },
  onHide() { profileEpoch++; stopOrderClock(this) },
  onUnload() { profileEpoch++; stopOrderClock(this) },
  async refreshOrderCounts(epoch = profileEpoch) {
    try { const counts = await getCustomerOrderCounts(); if(epoch === profileEpoch)this.setData({orderCounts: counts}) } catch { /* Keep the last confirmed counts on temporary network failure. */ }
  },
  editProfile() { if (!hasSession()) { openLogin('/pages/profile/edit'); return }; wx.navigateTo({ url: '/pages/profile/edit' }) },
  openCart() { wx.navigateTo({ url: '/pages/cart/index' }) },
  openOrders(e?: any) {
    const status = e?.currentTarget?.dataset?.status as string | undefined
    wx.navigateTo({ url: status ? `/pages/orders/index?status=${status}` : '/pages/orders/index' })
  },
  openAddresses() { wx.navigateTo({ url: '/pages/addresses/index' }) },
})

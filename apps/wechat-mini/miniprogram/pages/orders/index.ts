import { protectedPage } from '../../services/guard'
import { listCustomerOrders, customerOrderStage, type CustomerOrderSummary } from '../../services/orders'
import { statusLabel } from '../../services/status'
import { setOrderClock, orderCountdown, startOrderClock, stopOrderClock, shouldRefreshExpiredOrder, confirmCancelCustomerOrder } from '../../services/order-lifecycle'

type OrderItem = CustomerOrderSummary & { amountText:string;countdownText:string;paymentExpired:boolean;createdAtText:string }
function createdAtText(value: string) {
  const date = new Date(value)
  if (!Number.isFinite(date.getTime())) return ''
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth()+1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`
}
const visiblePages = new WeakSet<object>()
const loads = new WeakMap<object, number>()
protectedPage({
  data: { loading: true, page:0, hasMore:false, cancellingId:'', statusFilter: '', items: [] as OrderItem[] },
  onLoad(options: Record<string, string>) { this.setData({ statusFilter:options?.status || '' }); const titles:Record<string,string>={PENDING_ACCEPTANCE:'待验收',PENDING_RATING:'待评价',PENDING_PAYMENT:'待付款',FULFILLING:'服务进行中'};wx.setNavigationBarTitle?.({title:titles[options?.status] || '我的订单'}) },
  onShow() { visiblePages.add(this); void this.load() },
  onHide() { visiblePages.delete(this); loads.set(this,(loads.get(this)||0)+1); stopOrderClock(this) },
  onUnload() { visiblePages.delete(this); loads.set(this,(loads.get(this)||0)+1); stopOrderClock(this) },
  onReachBottom() { this.loadMore() },
  loadMore() { if(this.data.hasMore && !this.data.loading) void this.load(true) },
  async load(append = false) {
    if(append && this.data.loading)return
    const page=append ? this.data.page+1 : 1
    const generation=(loads.get(this)||0)+1
    loads.set(this,generation)
    this.setData({ loading: true })
    try {
      const result = await listCustomerOrders(this.data.statusFilter,page)
      if(loads.get(this)!==generation)return
      setOrderClock(this,result.serverNow)
      const received = result.items.map(item => ({ ...item, createdAtText:createdAtText(item.createdAt), statusText:['取消申请处理中','售后处理中','退款处理中','已退款'].includes(item.statusText || '') ? item.statusText || '' : (item.pendingIssueCount || 0)>0 ? '问题处理中' : (item.pendingAcceptanceCount || 0)>0 ? '待验收' : item.status==='FULFILLING' ? '服务进行中' : item.statusText || statusLabel(item.status), amountText:(item.totalAmount/100).toFixed(2),countdownText:'',paymentExpired:false }))
      const items=append ? [...this.data.items,...received.filter(item=>!this.data.items.some(previous=>previous.id===item.id))] : received
      this.setData({ items,page,hasMore:items.length<result.total })
      if(visiblePages.has(this))startOrderClock(this,()=>this.tickPayments())
    } catch (e) {
      if(loads.get(this)===generation)wx.showToast({ title:e instanceof Error ? e.message : '订单加载失败', icon:'none' })
    } finally { if(loads.get(this)===generation)this.setData({loading:false}) }
  },
  tickPayments() {
    let expired=false
    const items=this.data.items.map(item=>{
      const active=customerOrderStage(item)==='PENDING_PAYMENT'
      const clock=orderCountdown(this,active?item.paymentExpiresAt:undefined)
      expired=expired || active && clock.expired
      return {...item,countdownText:clock.text,paymentExpired:clock.expired}
    })
    this.setData({items})
    if(shouldRefreshExpiredOrder(this,expired) && !this.data.loading && !this.data.cancellingId)void this.load()
  },
  async cancelOrder(e: WechatMiniprogram.BaseEvent) {
    const id=String(e.currentTarget.dataset.id)
    if(this.data.cancellingId || !this.data.items.find(item=>item.id===id)?.canCancel)return
    this.setData({cancellingId:id})
    try { if(await confirmCancelCustomerOrder(id))wx.showToast({title:'订单已取消',icon:'success'}) }
    catch(error){wx.showToast({title:error instanceof Error?error.message:'取消失败，请重试',icon:'none'})}
    finally{this.setData({cancellingId:''});await this.load()}
  },
  openDetail(e: WechatMiniprogram.BaseEvent) { wx.navigateTo({url:`/pages/orders/detail?id=${e.currentTarget.dataset.id}`}) },
})

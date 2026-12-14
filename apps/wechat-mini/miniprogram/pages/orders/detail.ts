import { workPresentation } from '../../services/order-presentation'
import { setOrderClock, orderCountdown, startOrderClock, stopOrderClock, shouldRefreshExpiredOrder, confirmCancelCustomerOrder } from '../../services/order-lifecycle'
import { onSessionReset } from '../../services/session'
import { getOrderDemand, updateOrderDemand, type OrderDemand, type DemandDraftItem } from '../../services/demand'
import { ApiError } from '../../services/request'
import { getPayment, payOrder, waitPayment, isPaymentConfirmed, type PaymentOverview } from '../../services/payment'
import { protectedPage } from '../../services/guard'
import { getCustomerOrder, getWorkOrderTimeline, acceptWorkOrder, rateWorkOrder, repeatCustomerOrder, requestOrderSupport, type CustomerOrderDetail, type CustomerTimelineEvent, type CustomerWorkOrder } from '../../services/orders'
import { download } from '../../services/request'

const visibleOrderPages = new WeakSet<object>()
const orderLoads = new WeakMap<object,number>()
const openingResults = new WeakSet<object>()
const paymentRuns = new WeakMap<object, number>()

type StageKey = 'ORDER_PLACED' | 'DISPATCHED' | 'PREPARING' | 'COMPLETED'
type FlowState = 'done' | 'current' | 'pending'

interface FlowStep {
  key: StageKey
  index: number
  label: string
  state: FlowState
  timeText: string
  description: string
  visible: boolean
  last: boolean
}

type CustomerEvidenceView = CustomerWorkOrder['evidence'][number] & {label:string;sourceUrl:string;failed:boolean;loading:boolean}
type CustomerWorkOrderView = Omit<CustomerWorkOrder,'evidence'> & {
  evidence:CustomerEvidenceView[]
  presentation: ReturnType<typeof workPresentation>
  currentEvidence: CustomerEvidenceView[]
  historyVisits: any[]
  flowSteps: FlowStep[]
  timelineSteps: FlowStep[]
  currentStageLabel: string
  appointmentText: string
  acceptanceDueText: string
  scheduleChanged: boolean
  pendingSupport: boolean
}

type CustomerOrderView = Omit<CustomerOrderDetail, 'workOrders'> & {
  workOrders: CustomerWorkOrderView[]
  statusHint: string
  stageLabel: string
  totalAmountText: string
  createdAtText: string
  appointmentText: string
  canRequestCancel: boolean
  supportHistory: {id:string; label:string; reason:string; response?:string}[]
}

const stageMeta: Array<{ key: StageKey; label: string }> = [
  { key: 'ORDER_PLACED', label: '下单成功' },
  { key: 'DISPATCHED', label: '派单' },
  { key: 'PREPARING', label: '服务准备' },
  { key: 'COMPLETED', label: '服务完成' },
]

const stageIndexByStatus: Record<string, number> = {
  PENDING_PAYMENT: 0,
  PENDING_CONFIRMATION: 0,
  FULFILLING: 1,
  PENDING_DISPATCH: 0,
  PENDING_ACCEPT: 1,
  PENDING_ARRIVAL: 2,
  ARRIVED: 2,
  IN_SERVICE: 2,
  WAITING_COMPLETION_REVIEW: 3,
  WAITING_ACCEPTANCE: 3,
  WAITING_QA_AUDIT: 3,
  WAITING_DIRECTOR_AUDIT: 3,
  WAITING_CUSTOMER_SERVICE_CONFIRMATION: 3,
  SECOND_VISIT_PENDING: 3,
  REWORK_REQUIRED: 3,
  FINISHED: 3,
  FINISHED_WITH_REVIEW_EXCEPTION: 3,
  COMPLETED: 3,
  CANCELLED: 0,
}

const dispatchCodes = new Set(['ASSIGNED', 'REASSIGNED'])
const prepareCodes = new Set(['WORK_ORDER_ACCEPT', 'WORK_ORDER_ARRIVE', 'WORK_ORDER_START'])
const completedCodes = new Set([
  'COMPLETION_SUBMITTED',
  'COMPLETION_APPROVED',
  'CUSTOMER_ACCEPTED',
  'CUSTOMER_AUTO_ACCEPTED',
  'CUSTOMER_SERVICE_NO_SECOND_VISIT',
])

function pad(value: number) { return String(value).padStart(2, '0') }

function formatDateTime(value?: string) {
  if (!value) return ''
  const valueAt=Date.parse(value)
  const date = new Date(valueAt+8*3600000)
  if (Number.isNaN(date.getTime())) return value.replace('T', ' ').slice(0, 16)
  return `${date.getUTCFullYear()}-${pad(date.getUTCMonth() + 1)}-${pad(date.getUTCDate())} ${pad(date.getUTCHours())}:${pad(date.getUTCMinutes())}`
}

function appointmentDisplay(value?:string,slot?:string) {
  if (slot && /^\d{2}:\d{2}$/.test(slot)) slot = `${slot}–${pad(Number(slot.slice(0,2))+2)}:00`
  return value ? `${formatDateTime(value).slice(0,10)}${slot ? ` · ${slot.replace('-', '–')}` : ''}` : ''
}
function stageOrder(stage:string) { return stage==='BEFORE'?0:stage==='AFTER'?1:2 }

function evidenceLabel(item: CustomerWorkOrder['evidence'][number]) {
  const stage = item.stage === 'BEFORE' ? '施工前' : item.stage === 'AFTER' ? '施工后' : item.stage
  return item.itemName && item.unitNo ? `${item.itemName} · 第${item.unitNo}个 · ${stage}` : stage
}

function firstEvent(events: CustomerTimelineEvent[], codes: Set<string>) {
  return events.find(event => codes.has(event.code))
}

function lastEvent(events: CustomerTimelineEvent[], codes: Set<string>) {
  return [...events].reverse().find(event => codes.has(event.code))
}

function currentStageIndex(work: CustomerWorkOrder) {
  // The current work-order status is authoritative. Historical events describe
  // what happened before a worker return or system recall and must not advance
  // the flow after the order has been sent back to dispatch.
  return Math.min(stageIndexByStatus[work.status] ?? 0, stageMeta.length - 1)
}

function buildFlow(work: CustomerWorkOrder, orderCreatedAt: string, events: CustomerTimelineEvent[]) {
  const current = currentStageIndex(work)
  const placed = firstEvent(events, new Set(['WORK_ORDER_CREATED']))
  const dispatched = lastEvent(events, dispatchCodes)
  const preparing = firstEvent(events, prepareCodes)
  const completed = firstEvent(events, completedCodes)
  const appointment = appointmentDisplay(work.appointmentAt,work.appointmentSlotLabel)
  const descriptions: Record<StageKey, string> = {
    ORDER_PLACED: '您的服务订单已下单成功',
    DISPATCHED: dispatched?.note || (work.assigneeName ? `已安排服务师傅：${work.assigneeName}` : '已为您安排服务师傅'),
    PREPARING: work.assigneeName ? `${work.assigneeName}正在准备服务${appointment ? `，预约时间：${appointment}` : ''}` : `服务师傅正在准备${appointment ? `，预约时间：${appointment}` : ''}`,
    COMPLETED: work.completionSummary || '本次服务已完成，请及时验收并评价',
  }
  const times: Record<StageKey, string> = {
    ORDER_PLACED: formatDateTime(placed?.createdAt || orderCreatedAt),
    DISPATCHED: formatDateTime(dispatched?.createdAt),
    PREPARING: formatDateTime(preparing?.createdAt),
    COMPLETED: formatDateTime(completed?.createdAt),
  }
  const steps = stageMeta.map((stage, index): FlowStep => ({
    ...stage,
    index: index + 1,
    state: index < current ? 'done' : index === current ? 'current' : 'pending',
    timeText: times[stage.key],
    description: descriptions[stage.key],
    visible: index <= current,
    last: index === stageMeta.length - 1,
  }))
  return { steps, current, appointment }
}

const demandAttempts = new WeakMap<object, { signature: string; key: string }>()

protectedPage({
  data: { supportBusy: false, showOrderDetails:false, showHistory:false, ratingWorkId:'', ratingStars:0, ratingContent:'', ratingBusy:false, ratingError:'', starOptions:[1,2,3,4,5], enteredFromCheckout:false, paymentResultReady:false, paymentPending:false, showPaymentDetails:false, paymentServiceSummary:'', cancelling:false, countdownText:'', paymentExpired:false, demand: null as OrderDemand | null, demandLoading: false, demandLoadError: '', showDemandEditor: false, editorItems: [] as DemandDraftItem[], demandDraft: [] as DemandDraftItem[], demandDirty: false, demandSaving: false, demandUploading: false, demandSaveError: '', demandConflict: false, previousDemand: [] as DemandDraftItem[], paying:false, payment:null as PaymentOverview|null, paymentLabel:'', loading: true, orderId: '', order: null as CustomerOrderView | null, acceptingWorkOrderId: '', reordering: false },

  onLoad(query: { id?: string; pay?:string }) {
    if (query.id) this.setData({ orderId: query.id, enteredFromCheckout: query.pay === '1' }, () => this.load())
  },

  onShow() { visibleOrderPages.add(this); if(this.data.orderId && !this.data.paying) void this.load() },
  onHide() { visibleOrderPages.delete(this); orderLoads.set(this,(orderLoads.get(this)||0)+1); stopOrderClock(this) },
  onUnload() { paymentRuns.set(this, (paymentRuns.get(this) || 0) + 1); visibleOrderPages.delete(this); orderLoads.set(this,(orderLoads.get(this)||0)+1); stopOrderClock(this) },
  tickPayment() {
    const active=this.data.order?.status==='PENDING_CONFIRMATION' && this.data.payment?.required && this.data.payment.status==='UNPAID'
    const clock=orderCountdown(this,active ? this.data.payment?.expiresAt : undefined)
    this.setData({countdownText:clock.text,paymentExpired:clock.expired})
    if(shouldRefreshExpiredOrder(this,!!active && clock.expired) && !this.data.paying && !this.data.cancelling) void this.load()
  },
  async cancelOrder() {
    if(this.data.cancelling || this.data.paying || !this.data.payment?.canCancel)return
    this.setData({cancelling:true})
    try { if(await confirmCancelCustomerOrder(this.data.orderId))wx.showToast({title:'订单已取消',icon:'success'}) }
    catch(e){wx.showToast({title:e instanceof Error?e.message:'取消失败，请重试',icon:'none'})}
    finally{this.setData({cancelling:false});await this.load()}
  },

  async load() {
    const generation=(orderLoads.get(this)||0)+1; orderLoads.set(this,generation)
    try {
      const [detail,payment] = await Promise.all([getCustomerOrder(this.data.orderId),getPayment(this.data.orderId)])
      if(orderLoads.get(this)!==generation)return
      setOrderClock(this,payment.serverNow)
      this.setData({payment,paymentLabel:({CLOSED:'已关闭',UNPAID:'待支付',EXEMPT:'历史订单免付',PAID:'已支付',PARTIALLY_REFUNDED:'部分退款',REFUNDED:'已退款',REFUNDING:'退款处理中'} as Record<string,string>)[payment.status]||payment.status})
      const workOrders = await Promise.all(detail.workOrders.map(async work => {
        const timeline = await getWorkOrderTimeline(work.id).catch(() => ({items:[] as CustomerTimelineEvent[]}))
        const evidence:CustomerEvidenceView[] = work.evidence.map(item=>({...item,sourceUrl:item.url,url:'',label:evidenceLabel(item),failed:false,loading:true}))
        const flow = buildFlow(work, detail.createdAt, timeline.items)
        const timelineSteps = flow.steps.filter(step => step.visible).map((step, index, visibleSteps) => ({ ...step, last: index === visibleSteps.length - 1 }))
        return {
          ...work,
          evidence,
          presentation: workPresentation(work),
          currentEvidence: evidence.filter(item => (item.visitRound || 1) === (work.visitRound || 1)).sort((a,b)=>stageOrder(a.stage)-stageOrder(b.stage)),
          historyVisits: (work.visits || []).map(visit => ({ ...visit, appointmentText: appointmentDisplay(visit.appointmentAt, visit.appointmentSlot), evidence: evidence.filter(item => (item.visitRound || 1) === visit.round).sort((a,b)=>stageOrder(a.stage)-stageOrder(b.stage)) })),
          flowSteps: flow.steps,
          timelineSteps,
          currentStageLabel: workPresentation(work).title,
          appointmentText: flow.appointment,
          acceptanceDueText: formatDateTime(work.acceptanceDueAt),
          scheduleChanged: timeline.items.some(e => ['RESCHEDULED','WORKER_RESCHEDULE_REQUESTED','FOLLOWUP_SCHEDULED','SYSTEM_RECALLED_NO_SERVICE'].includes(e.code)),
          pendingSupport: (detail.supportRequests || []).some(request => request.workOrderId === work.id && request.status === 'PENDING'),
        }
      }))
      if(orderLoads.get(this)!==generation)return
      if(payment.orderStatus) detail.status=payment.orderStatus
      const showSuccess = (this.data.enteredFromCheckout || this.data.paymentPending || this.data.paymentResultReady) && isPaymentConfirmed(payment)
      const paymentPending = detail.status === 'PENDING_CONFIRMATION' && payment.required && payment.status === 'UNPAID'
      const services = detail.items.slice(0, 2).map(item => `${item.name} × ${item.quantity}`)
      const paymentServiceSummary = services.join('、') + (detail.items.length > 2 ? ` 等${detail.items.length}项服务` : '')
      const currentWork = [...workOrders].sort((a,b)=>a.presentation.priority-b.presentation.priority)[0]
      const appointmentText = workOrders[0]?.appointmentText || (appointmentDisplay(detail.appointmentAt,detail.appointmentSlotLabel) || '待确认')
      const support = detail.supportRequests || []
      const cancellationPending = support.some(item => item.kind === 'CANCEL' && item.status === 'PENDING')
      const canRequestCancel = !cancellationPending && payment.paidAmount > payment.refundedAmount &&
        ['PENDING_CONFIRMATION','FULFILLING'].includes(detail.status) &&
        workOrders.every(work => (work.visitRound || 1) === 1 && ['PENDING_DISPATCH','PENDING_ACCEPT','PENDING_ARRIVAL','ARRIVED'].includes(work.status))
      const supportHistory = support.map(item => ({
        ...item,
        label: item.kind === 'CANCEL'
          ? ({ PENDING: '取消申请处理中', APPROVED: '取消申请已通过', REJECTED: '取消申请未通过' }[item.status] || '取消申请')
          : ({ PENDING: '服务问题待处理', APPROVED: '将安排再次上门', RESOLVED: '服务问题已处理' }[item.status] || '服务问题'),
      }))
      let stageLabel = detail.status==='PENDING_CONFIRMATION' && payment.required && payment.paidAmount<detail.totalAmount ? '待支付' : detail.status === 'CANCELLED' ? (detail.statusText || '已取消') : detail.status === 'COMPLETED' ? '服务已完成' : currentWork?.presentation.title || '正在安排服务'
      let statusHint = detail.status==='COMPLETED' ? (workOrders.every(w=>w.rated) ? '本次服务记录已保存，感谢您的信任。' : '本次服务已结束，欢迎评价服务体验。') : detail.status==='CANCELLED' ? detail.cancelReason || '本次订单已取消。' : currentWork?.presentation.hint || '上门安排确定后，可在这里查看。'
      if (cancellationPending) {
        stageLabel = '取消申请处理中'
        statusHint = '取消结果将在这里更新，原上门安排暂时有效。'
      } else if (detail.status === 'COMPLETED' && support.some(item => item.kind === 'AFTER_SALE' && item.status === 'PENDING')) {
        stageLabel = '售后处理中'
        statusHint = '问题已提交，处理进度将在这里更新。'
      } else if (detail.status === 'CANCELLED' && payment.status === 'REFUNDING') {
        stageLabel = '退款处理中'
      } else if (detail.status === 'CANCELLED' && payment.status === 'REFUNDED') {
        stageLabel = '已退款'
      }
      this.setData({ paymentPending: paymentPending || showSuccess, paymentResultReady: showSuccess, paymentServiceSummary, order: { ...detail, workOrders, stageLabel, statusHint, totalAmountText: (detail.totalAmount / 100).toFixed(2), createdAtText: formatDateTime(detail.createdAt), appointmentText, canRequestCancel, supportHistory } })
      if (!paymentPending && !showSuccess) void this.loadEvidence(generation)
      if (showSuccess) { stopOrderClock(this); await this.openOrderSuccess(); return }
      wx.setNavigationBarTitle?.({ title: paymentPending ? '订单支付' : '订单进度' })
      if (!paymentPending || this.data.showPaymentDetails) void this.loadDemand()
      if(visibleOrderPages.has(this))startOrderClock(this, () => this.tickPayment())
    } catch (e) {
      wx.showToast({ title: e instanceof Error ? e.message : '订单加载失败', icon: 'none' })
    } finally {
      this.setData({ loading: false })
    }
  },

  updateEvidence(workId:string,id:string,url:string,failed:boolean) {
    if(!this.data.order)return
    const workOrders=this.data.order.workOrders.map(work=>{
      if(work.id!==workId)return work
      const evidence=work.evidence.map(media=>media.id===id?{...media,url,failed,loading:false}:media)
      return {...work,evidence,currentEvidence:evidence.filter(media=>(media.visitRound||1)===(work.visitRound||1)).sort((a,b)=>stageOrder(a.stage)-stageOrder(b.stage)),historyVisits:work.historyVisits.map(visit=>({...visit,evidence:evidence.filter(media=>(media.visitRound||1)===visit.round).sort((a,b)=>stageOrder(a.stage)-stageOrder(b.stage))}))}
    })
    this.setData({order:{...this.data.order,workOrders}})
  },
  async loadEvidence(generation:number) {
    const queue=(this.data.order?.workOrders || []).flatMap(work=>work.evidence.map(media=>({workId:work.id,media})))
    await Promise.all(Array.from({length:3},async()=>{
      while(queue.length && orderLoads.get(this)===generation){const item=queue.shift()!;try {const url=await download(item.media.sourceUrl);if(orderLoads.get(this)===generation)this.updateEvidence(item.workId,item.media.id,url,false)}catch{if(orderLoads.get(this)===generation)this.updateEvidence(item.workId,item.media.id,'',true)}}
    }))
  },
  togglePaymentDetails() {
    const showPaymentDetails = !this.data.showPaymentDetails
    this.setData({ showPaymentDetails })
    if (showPaymentDetails && (!this.data.demand || this.data.demandLoadError) && !this.data.demandLoading) void this.loadDemand()
  },

  async loadDemand() {
    this.setData({ demandLoading: true })
    try {
      const demand = await getOrderDemand(this.data.orderId)
      if (this.data.showDemandEditor || this.data.demandDirty || this.data.demandSaving) {
        // Keep the version that this draft was based on; otherwise a background refresh could hide a conflict.
        if (!demand.editable) this.setData({ demandConflict: true, demandSaveError: demand.readOnlyReason })
        return
      }
      this.setData({ demand, demandLoadError: '', demandDraft: demand.items, editorItems: demand.items })
    } catch { this.setData({ demandLoadError: '备注暂时无法加载，点击重试' }) }
    finally { this.setData({ demandLoading: false }) }
  },
  async openDemand() {
    if (this.data.demandSaving || this.data.demandLoading) return
    if (!this.data.demandDirty) await this.loadDemand()
    if (!this.data.demand || (!this.data.demandDirty && this.data.demandLoadError)) return
    if (!this.data.demand.editable) { wx.showToast({ title: this.data.demand.readOnlyReason, icon: 'none' }); return }
    this.setData({ editorItems: this.data.demandDraft, showDemandEditor: true })
  },
  demandChange(e: WechatMiniprogram.CustomEvent<{ items: DemandDraftItem[] }>) { this.setData({ demandDraft: e.detail.items, demandDirty: true }) },
  demandBusy(e: WechatMiniprogram.CustomEvent<{ busy: boolean }>) { this.setData({ demandUploading: e.detail.busy }) },
  closeDemand() { if (!this.data.demandSaving && !this.data.demandUploading) this.setData({ showDemandEditor: false }) },
  async refreshDemand() {
    const previousDemand = JSON.parse(JSON.stringify(this.data.demandDraft)) as DemandDraftItem[]
    try {
      const demand = await getOrderDemand(this.data.orderId)
      this.setData({ demand, previousDemand, editorItems: demand.items, demandDraft: demand.items, demandSaveError: '', demandConflict: false })
      demandAttempts.delete(this)
      if (!demand.editable) this.setData({ demandSaveError: demand.readOnlyReason, demandConflict: true })
    } catch { this.setData({ demandSaveError: '加载失败，上次输入已保留，请重试' }) }
  },
  async saveOrderDemand(e: WechatMiniprogram.CustomEvent<{ items: DemandDraftItem[] }>) {
    if (this.data.demandSaving || this.data.demandUploading || !this.data.demand?.editable || this.data.demandConflict) return
    this.setData({ demandSaving: true, demandSaveError: '', demandDraft: e.detail.items })
    const signature = JSON.stringify({ version: this.data.demand.demandVersion, items: e.detail.items.map(item => ({ id: item.itemId, text: item.demandDescription, media: item.demandMedia.map(media => media.id) })) })
    let attempt = demandAttempts.get(this)
    if (!attempt || attempt.signature !== signature) { attempt = { signature, key: `${Date.now()}-${Math.random().toString(16).slice(2)}` }; demandAttempts.set(this, attempt) }
    try {
      const demand = await updateOrderDemand(this.data.orderId, this.data.demand.demandVersion, e.detail.items, attempt.key)
      this.setData({ demand, demandDraft: demand.items, editorItems: demand.items, demandDirty: false, showDemandEditor: false, previousDemand: [] })
      demandAttempts.delete(this)
      wx.showToast({ title: '备注已保存', icon: 'success' }); await this.load()
    } catch (error) {
      const conflict = error instanceof ApiError && ['ORDER_DEMAND_VERSION_CONFLICT', 'ORDER_DEMAND_READ_ONLY'].includes(error.code)
      this.setData({ demandSaveError: error instanceof Error ? error.message : '保存失败，输入已保留，请重试', demandConflict: conflict })
    } finally { this.setData({ demandSaving: false }) }
  },
  async previewDemand(e: WechatMiniprogram.BaseEvent) {
    const item = this.data.demand?.items.find(item => item.itemId === String(e.currentTarget.dataset.item))
    const media = item?.demandMedia.find(media => media.id === String(e.currentTarget.dataset.media))
    if (!media) return
    try { const url = await download(`/api/v1/mini/media/${media.id}/content`); if (media.mediaType === 'VIDEO') wx.previewMedia({ sources: [{ url, type: 'video' }] }); else wx.previewImage({ urls: [url] }) }
    catch { wx.showToast({ title: '资料暂时无法预览，请重试', icon: 'none' }) }
  },

  async openOrderSuccess() {
    if (openingResults.has(this)) return false
    openingResults.add(this)
    try {
      await wx.redirectTo({ url: `/pages/checkout/result?id=${encodeURIComponent(this.data.orderId)}` })
      return true
    } catch {
      openingResults.delete(this)
      wx.showToast({ title: '结果页打开失败，请点击重试', icon: 'none' })
      return false
    }
  },

  async pay() {
    if (this.data.paying || this.data.cancelling) return
    if (this.data.paymentResultReady) { await this.openOrderSuccess(); return }
    if (this.data.paymentExpired) return
    const run = (paymentRuns.get(this) || 0) + 1
    paymentRuns.set(this, run)
    this.setData({ paying: true })
    let opened = false
    try {
      await payOrder(this.data.orderId)
      if (paymentRuns.get(this) !== run) return
      const result = await waitPayment(this.data.orderId)
      if (paymentRuns.get(this) !== run) return
      if (isPaymentConfirmed(result)) {
        stopOrderClock(this)
        this.setData({ paymentResultReady: true })
        opened = await this.openOrderSuccess()
      } else wx.showToast({ title: '支付结果确认中，请稍后刷新', icon: 'none' })
    } catch (e) { if (paymentRuns.get(this) === run) wx.showToast({ title: e instanceof Error ? e.message : '支付未完成，请查询订单', icon: 'none' }) }
    finally {
      if (paymentRuns.get(this) === run) {
        this.setData({ paying: false })
        if (!opened && !this.data.paymentResultReady) await this.load()
      }
    }
  },

  async reorder() {
    const order = this.data.order
    if (!order || order.status !== 'CANCELLED' || !order.cancelReason || this.data.reordering) return
    const result = await new Promise<WechatMiniprogram.ShowModalSuccessCallbackResult>(resolve => wx.showModal({ title: '重新下单', content: '将原订单的服务和补充信息复制到购物车，当前购物车内容会保留，是否继续？', success: resolve }))
    if (!result.confirm) return
    this.setData({ reordering: true })
    try {
      const copied = await repeatCustomerOrder(order.id)
      wx.showToast({ title: `已复制${copied.itemsCopied}项服务`, icon: 'success' })
      setTimeout(() => wx.navigateTo({ url: '/pages/cart/index' }), 400)
    } catch (e) {
      wx.showToast({ title: e instanceof Error ? e.message : '重新下单失败', icon: 'none' })
    } finally {
      this.setData({ reordering: false })
    }
  },

  async acceptance(e: any) {
    const workId = String(e.currentTarget.dataset.workId)
    const work = this.data.order?.workOrders.find(item => item.id === workId)
    if (!work || this.data.acceptingWorkOrderId || (work.customerAcceptanceStatus && work.customerAcceptanceStatus !== 'PENDING')) return
    const decision = e.currentTarget.dataset.decision as 'ACCEPT' | 'REJECT'
    if(!['ACCEPT','REJECT'].includes(decision))return
    const generation=paymentRuns.get(this)||0
    this.setData({acceptingWorkOrderId:work.id})
    try {
      let reason=''
      const result=await new Promise<WechatMiniprogram.ShowModalSuccessCallbackResult>((resolve,reject)=>wx.showModal(decision==='REJECT' ? {title:'反馈服务问题',editable:true,placeholderText:'请说明未解决的问题，方便师傅继续处理',success:resolve,fail:reject} : {title:'确认完成',content:'确认本次服务已完成吗？',success:resolve,fail:reject}))
      if(!result.confirm || (paymentRuns.get(this)||0)!==generation)return
      if(decision==='REJECT'){reason=result.content?.trim() || '';if(!reason){wx.showToast({title:'请填写需要继续处理的问题',icon:'none'});return}}
      await acceptWorkOrder(work.id,decision,work.version,reason)
      if((paymentRuns.get(this)||0)!==generation)return
      wx.showToast({title:decision==='ACCEPT'?'已确认完成':'问题已反馈',icon:'success'});await this.load()
    } catch(e) { if((paymentRuns.get(this)||0)===generation)wx.showToast({title:e instanceof Error?e.message:'操作失败，请重试',icon:'none'}) }
    finally { if((paymentRuns.get(this)||0)===generation)this.setData({acceptingWorkOrderId:''}) }
  },

  async submitSupport(event: WechatMiniprogram.BaseEvent) {
    const order = this.data.order
    if (!order || this.data.supportBusy) return
    const workId = String(event.currentTarget.dataset.workId || '')
    this.setData({ supportBusy: true })
    try {
      const result = await new Promise<WechatMiniprogram.ShowModalSuccessCallbackResult>((resolve,reject) => wx.showModal({
        title: workId ? '反馈服务问题' : '申请取消订单',
        editable: true,
        placeholderText: workId ? '请描述需要处理的问题' : '请填写取消原因',
        success: resolve,
        fail: reject,
      }))
      if (!result.confirm || !visibleOrderPages.has(this) || this.data.order?.id !== order.id) return
      const reason = (result.content || '').trim()
      if (!reason || Array.from(reason).length > 512) { wx.showToast({ title: '请填写原因（最多512字）', icon: 'none' }); return }
      await requestOrderSupport(order.id, workId ? 'AFTER_SALE' : 'CANCEL', reason, workId || undefined)
      if (visibleOrderPages.has(this) && this.data.order?.id === order.id) {
        wx.showToast({ title: '已提交', icon: 'success' })
        await this.load()
      }
    } catch (error) {
      if (visibleOrderPages.has(this)) wx.showToast({ title: error instanceof Error ? error.message : '提交失败，请重试', icon: 'none' })
    } finally { this.setData({ supportBusy: false }) }
  },
  toggleOrderDetails() { this.setData({showOrderDetails:!this.data.showOrderDetails}) },
  toggleHistory() { this.setData({showHistory:!this.data.showHistory}) },
  async previewEvidence(e:WechatMiniprogram.BaseEvent) {
    const work=this.data.order?.workOrders.find(w=>w.id===String(e.currentTarget.dataset.workId))
    const media=work?.evidence.find(m=>m.id===String(e.currentTarget.dataset.id)) as any
    if(!media)return
    const generation=orderLoads.get(this)
    try { const url=media.url || await download(media.sourceUrl); if(orderLoads.get(this)!==generation)return;this.updateEvidence(work!.id,media.id,url,false); if(media.mediaType==='VIDEO')wx.previewMedia({sources:[{url,type:'video'}]});else wx.previewImage({urls:[url]}) }
    catch { wx.showToast({title:'照片暂时无法打开，请重试',icon:'none'}) }
  },
  rating(e: any) {
    const workId = String(e.currentTarget.dataset.workId)
    const work = this.data.order?.workOrders.find(item => item.id === workId)
    if (!work || work.rated || this.data.ratingBusy) return
    this.setData({ratingWorkId:workId,ratingStars:0,ratingContent:'',ratingError:''})
  },
  closeRating() { if(!this.data.ratingBusy)this.setData({ratingWorkId:''}) },
  selectRating(e:WechatMiniprogram.BaseEvent) { if(!this.data.ratingBusy)this.setData({ratingStars:Number(e.currentTarget.dataset.stars),ratingError:''}) },
  inputRating(e:WechatMiniprogram.CustomEvent<{value:string}>) { this.setData({ratingContent:e.detail.value}) },
  async submitRating() {
    const work=this.data.order?.workOrders.find(item=>item.id===this.data.ratingWorkId)
    if(!work || work.rated || this.data.ratingBusy || this.data.ratingStars<1 || this.data.ratingStars>5)return
    const generation=paymentRuns.get(this)||0
    this.setData({ratingBusy:true,ratingError:''})
    try {
      await rateWorkOrder(work.id,this.data.ratingStars,this.data.ratingContent.trim(),work.version)
      if((paymentRuns.get(this)||0)!==generation)return
      this.setData({ratingWorkId:''});wx.showToast({title:'评价已提交',icon:'success'});await this.load()
    } catch(e) { if((paymentRuns.get(this)||0)===generation)this.setData({ratingError:e instanceof Error?e.message:'评价失败，内容已保留，请重试'}) }
    finally { if((paymentRuns.get(this)||0)===generation)this.setData({ratingBusy:false}) }
  },

})

onSessionReset(() => {
  for (const page of getCurrentPages()) {
    if (page.route !== 'pages/orders/detail') continue
    demandAttempts.delete(page)
    paymentRuns.set(page, (paymentRuns.get(page) || 0) + 1)
    openingResults.delete(page)
    visibleOrderPages.delete(page); orderLoads.set(page,(orderLoads.get(page)||0)+1); stopOrderClock(page)
    page.setData({ ratingWorkId:'',ratingStars:0,ratingContent:'',ratingBusy:false,ratingError:'',acceptingWorkOrderId:'',showOrderDetails:false,showHistory:false,paying:false, enteredFromCheckout:false, paymentResultReady:false, paymentPending:false, showPaymentDetails:false, paymentServiceSummary:'', payment:null, countdownText:'', paymentExpired:false, cancelling:false, order: null, demand: null, demandDraft: [], editorItems: [], previousDemand: [], showDemandEditor: false, demandDirty: false, demandSaving: false, demandUploading: false })
  }
})

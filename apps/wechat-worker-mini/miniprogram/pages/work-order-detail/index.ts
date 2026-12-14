import { bindEvidence, commandWorkOrder, getWorkOrder, submitCompletion, uploadEvidence, replaceEvidence, deleteEvidence, workerReschedule, workerReturn, type WorkOrder, type WorkOrderItem } from '../../services/work-orders'
import { getApiBaseUrl } from '../../config/env'
import { cardView, markDemandRead, nextSlots, missingEvidence, daytimeSlots, chinaDate, type Stage, type GalleryMedia } from '../../services/workflow'
import { prepareMediaUpload } from '../../services/upload-media'

type UploadItem = { visitRound:number; key: string; itemId: string; itemName: string; stage: Stage; unitNo: number; path: string; size: number; prepared?: boolean; mediaType: string; mediaId: string; status: string; progress: number; error: string; evidenceId?: string; previousMediaId?: string }
type CachedMedia = { localUrl: string; failed: boolean; loading: boolean }
type ItemView = WorkOrderItem & { before: GalleryMedia[]; after: GalleryMedia[]; expanded: boolean; pending: UploadItem[] }
type OrderView = Omit<ReturnType<typeof cardView>, 'items'> & { items: ItemView[]; historyVisits:any[] }
type Control = { dead: boolean; revision: number; token: string; media: Map<string, CachedMedia>; downloads: Map<string, Promise<string>>; raw?: WorkOrder; timer?: ReturnType<typeof setInterval>; serial: number; expanded: Set<string> }
const controls = new WeakMap<object, Control>()
function control(page: object) {
  let value = controls.get(page)
  if (!value) { value = { dead: false, revision: 0, token: wx.getStorageSync<string>('fixpro.worker.accessToken') || '', media: new Map(), downloads: new Map(), serial: 0, expanded: new Set() }; controls.set(page, value) }
  return value
}
function alive(page: object) { const c = control(page); return !c.dead && c.token === (wx.getStorageSync<string>('fixpro.worker.accessToken') || '') }
function message(error: unknown, fallback: string) { return error instanceof Error ? error.message : typeof (error as { errMsg?: string })?.errMsg === 'string' ? (error as { errMsg: string }).errMsg : fallback }
function modal(options: WechatMiniprogram.ShowModalOption) { return new Promise<WechatMiniprogram.ShowModalSuccessCallbackResult>((resolve, reject) => wx.showModal({ ...options, success: resolve, fail: reject })) }
function cancelled(error: any) { return String(error?.errMsg || '').includes('cancel') }

Page({
  data: {
    showHistory:false, loading: true, busy: false, submitting: false, error: '', order: null as OrderView | null, orderId: '', summary: '', draftSaved: false, draftError: '',
    uploads: [] as UploadItem[], missing: [] as ReturnType<typeof missingEvidence>, uploadBusy: false,
    showReschedule: false, dateStart: chinaDate(), dateEnd: chinaDate(Date.now() + 30 * 86400000), newDate: '', newSlot: '', daytimeSlots, communicationConfirmed: false,
  },
  onLoad(query: { id?: string }) { this.setData({ orderId: String(query.id || '') }); void this.load() },
  onShow() {
    const c = control(this)
    if (c.token !== (wx.getStorageSync<string>('fixpro.worker.accessToken') || '')) {
      this.stopReminderTimer(); c.dead = true; c.revision++; c.media.clear(); this.setData({ order: null, uploads: [], summary: '', busy: false, uploadBusy: false }); return
    }
    this.stopReminderTimer()
    c.timer = setInterval(() => { if (alive(this) && c.raw) this.renderOrder() }, 60000)
    if (c.raw && !this.data.busy && !this.data.uploadBusy && !this.data.showReschedule) void this.load()
  },
  onHide() { this.stopReminderTimer() },
  onUnload() { this.stopReminderTimer(); const c = control(this); c.dead = true; c.revision++; c.media.clear() },
  onPullDownRefresh() { this.load().finally(() => wx.stopPullDownRefresh()) },
  stopReminderTimer() { const c = control(this); if (c.timer !== undefined) clearInterval(c.timer); c.timer = undefined },
  draftKey() {
    const profile = wx.getStorageSync<{ id?: string | number }>('fixpro.worker.profile')
    // An account-specific fallback also isolates drafts when the profile cache is absent.
    let hash = 2166136261
    for (const char of control(this).token) hash = Math.imul(hash ^ char.charCodeAt(0), 16777619)
    return `fixpro.worker.completion.${profile?.id || (hash >>> 0)}.${this.data.orderId}${(control(this).raw?.visitRound || 1)>1 ? `.visit${control(this).raw!.visitRound}` : ''}`
  },
  acknowledgeDemand() {
    const order = control(this).raw
    if (!order || !alive(this)) return
    markDemandRead(order)
    this.renderOrder()
  },
  renderOrder() {
    const c = control(this), raw = c.raw
    if (!raw || !alive(this)) return
    const items = (raw.items || []).map(item => {
      const gallery = (stage: Stage): GalleryMedia[] => (item.evidencePairs || []).flatMap(pair => {
        const media = stage === 'BEFORE' ? pair.before : pair.after
        return media ? [{ ...media, unitNo: pair.unitNo, mediaType: media.mediaType || 'IMAGE', ...(c.media.get(media.url) || { localUrl: '', failed: false, loading: false }) }] : []
      })
      return { ...item, customerMedia: (item.customerMedia || []).map(media => ({ ...media, ...(c.media.get(media.url) || { localUrl: '', failed: false, loading: false }) })), before: gallery('BEFORE'), after: gallery('AFTER'), expanded: c.expanded.has(item.id), pending: this.data.uploads.filter(q => q.itemId === item.id && q.status !== 'done') }
    })
    const historyVisits=(raw.visits || []).map(visit=>({...visit,evidence:(raw.evidence || []).filter(e=>(e.visitRound || 1)===visit.round).map(media=>({...media,mediaType:media.mediaType || 'IMAGE',...(c.media.get(media.url)||{localUrl:'',loading:false,failed:false})}))}))
    this.setData({ order: { ...cardView(raw), items, historyVisits }, missing: missingEvidence(raw) })
  },
  async load(force = false) {
    if (!alive(this) || ((this.data.uploadBusy || this.data.busy) && force !== true)) return
    const c = control(this), revision = ++c.revision
    this.setData({ loading: !this.data.order, error: '' })
    try {
      if (!this.data.orderId) throw new Error('工单信息缺失，请返回工单列表')
      const order = await getWorkOrder(this.data.orderId)
      if (!alive(this) || c.revision !== revision) return
      c.raw = order
      const draft = wx.getStorageSync<{ summary?: string }>(this.draftKey())
      if (order.status === 'IN_SERVICE') this.setData({ summary: typeof draft?.summary === 'string' ? draft.summary : order.completionSummary || '', draftSaved: typeof draft?.summary === 'string' })
      else { wx.removeStorageSync(this.draftKey()); this.setData({ summary: '', draftSaved: false }) }
      this.renderOrder(); void this.loadImages()
    } catch (error) { if (alive(this) && c.revision === revision) this.setData({ error: message(error, '工单加载失败，请重试') }) }
    finally { if (alive(this) && c.revision === revision) this.setData({ loading: false }) }
  },
  async downloadMedia(url: string): Promise<string> {
    const c = control(this), cached = c.media.get(url)
    if (cached?.localUrl) return cached.localUrl
    const existing = c.downloads.get(url)
    if (existing) return existing
    const pending = (async () => {
      c.media.set(url, { localUrl: '', failed: false, loading: true }); this.renderOrder()
      try {
        const localUrl = await new Promise<string>((resolve, reject) => wx.downloadFile({ url: /^https?:\/\//i.test(url) ? url : `${getApiBaseUrl()}${url}`, header: c.token ? { Authorization: `Bearer ${c.token}` } : {}, success: result => result.statusCode === 200 ? resolve(result.tempFilePath) : reject(new Error('图片或视频暂时无法加载')), fail: reject }))
        if (!alive(this)) throw new Error('登录状态已变化')
        c.media.set(url, { localUrl, failed: false, loading: false }); this.renderOrder(); return localUrl
      } catch (error) { if (alive(this)) { c.media.set(url, { localUrl: '', failed: true, loading: false }); this.renderOrder() }; throw error }
      finally { c.downloads.delete(url) }
    })()
    c.downloads.set(url, pending)
    return pending
  },
  async loadImages() {
    const media = (this.data.order?.items || []).flatMap(item => [...item.customerMedia, ...item.before, ...item.after]).filter(m => m.mediaType === 'IMAGE' && !control(this).media.has(m.url))
    const pending = [...media]
    await Promise.all(Array.from({ length: 3 }, async () => {
      while (pending.length && alive(this)) { const next = pending.shift()!; try { await this.downloadMedia(next.url) } catch { /* A failed tile remains retryable. */ } }
    }))
  },
  async previewMedia(e: any) {
    if (!alive(this)) return
    const item = this.data.order?.items.find(i => i.id === String(e.currentTarget.dataset.item))
    if (!item) return
    const kind = String(e.currentTarget.dataset.kind)
    const list = kind === 'customer' ? item.customerMedia : kind === 'BEFORE' ? item.before : item.after
    const media = list.find(m => m.id === String(e.currentTarget.dataset.id))
    if (!media) return
    try {
      const local = await this.downloadMedia(media.url)
      if (!alive(this)) return
      if (media.mediaType === 'VIDEO') { wx.previewMedia({ sources: [{ url: local, type: 'video' }] }); return }
      const urls = list.filter(m => m.mediaType === 'IMAGE').map(m => control(this).media.get(m.url)?.localUrl || '').filter(Boolean)
      if (alive(this)) wx.previewImage({ current: local, urls: urls.length ? urls : [local] })
    } catch (error) { if (alive(this)) wx.showToast({ title: message(error, '加载失败，请点击重试'), icon: 'none' }) }
  },
  toggleHistory() { this.setData({showHistory:!this.data.showHistory}) },
  async previewHistory(e:any) {
    const media=control(this).raw?.evidence?.find(m=>m.id===String(e.currentTarget.dataset.id))
    if(!media || !alive(this))return
    try { const url=await this.downloadMedia(media.url); if(!alive(this))return; if(media.mediaType==='VIDEO')wx.previewMedia({sources:[{url,type:'video'}]});else wx.previewImage({urls:[url]}) }
    catch(error){if(alive(this))wx.showToast({title:message(error,'加载失败，请重试'),icon:'none'})}
  },
  toggleContract(e: any) { const c = control(this), id = String(e.currentTarget.dataset.id); if (c.expanded.has(id)) c.expanded.delete(id); else c.expanded.add(id); this.renderOrder() },
  callCustomer() { const phoneNumber = this.data.order?.customerMobile; if (phoneNumber) wx.makePhoneCall({ phoneNumber }) },
  copyAddress() { const data = this.data.order?.serviceAddress; if (data) wx.setClipboardData({ data }) },
  async chooseMedia(e: any) {
    if (!alive(this) || this.data.busy || this.data.uploadBusy || !this.data.order?.editableEvidence) return
    const item = this.data.order.items.find(i => i.id === String(e.currentTarget.dataset.item))
    const stage = String(e.currentTarget.dataset.stage) as Stage
    if (!item || !['BEFORE', 'AFTER'].includes(stage)) return
    const evidenceId = String(e.currentTarget.dataset.evidence || '')
    const old = [...item.before, ...item.after].find(m => m.id === evidenceId)
    if (old && this.data.uploads.some(q => q.evidenceId === old.id && q.status !== 'done')) { wx.showToast({ title: '请先重试或移除此凭证的更正任务', icon: 'none' }); return }
    const reserved = this.data.uploads.filter(q => q.itemId === item.id && q.stage === stage && q.status !== 'done').map(q => q.unitNo)
    const slots = old ? [old.unitNo!] : nextSlots(item, stage, reserved)
    if (!slots.length) { wx.showToast({ title: '每个阶段最多上传32份凭证', icon: 'none' }); return }
    control(this).revision++; this.setData({ loading: false, uploadBusy: true })
    try {
      const chosen = await wx.chooseMedia({ count: Math.min(old ? 1 : 9, slots.length), mediaType: ['image', 'video'], sizeType: ['compressed'], sourceType: ['album', 'camera'] })
      if (!alive(this)) return
      const added: UploadItem[] = chosen.tempFiles.slice(0, slots.length).map((file, index) => ({ visitRound:this.data.order!.visitRound || 1, key: `upload-${++control(this).serial}`, itemId: item.id, itemName: item.name, stage, unitNo: slots[index], path: file.tempFilePath, size: file.size, mediaType: file.fileType === 'video' ? 'VIDEO' : 'IMAGE', mediaId: '', status: 'queued', progress: 0, error: '', ...(old ? { evidenceId: old.id, previousMediaId: old.mediaId } : {}) }))
      this.setData({ uploads: [...this.data.uploads.filter(q => q.status !== 'done'), ...added] }); this.renderOrder()
      await this.processUploads(added.map(q => q.key))
    } catch (error) { if (alive(this) && !cancelled(error)) wx.showToast({ title: message(error, '未能选择文件，请重试'), icon: 'none' }) }
    finally { if (alive(this)) this.setData({ uploadBusy: false }) }
  },
  async deleteMedia(e: any) {
    if (!alive(this) || this.data.busy || this.data.uploadBusy || !this.data.order?.editableEvidence) return
    const item = this.data.order.items.find(i => i.id === String(e.currentTarget.dataset.item))
    const media = item && [...item.before, ...item.after].find(m => m.id === String(e.currentTarget.dataset.evidence))
    if (!media) return
    if (this.data.uploads.some(q => q.evidenceId === media.id && q.status !== 'done')) { wx.showToast({ title: '请先重试或移除该照片的更换任务', icon: 'none' }); return }
    control(this).revision++; this.setData({ loading: false, busy: true })
    try {
      const result = await modal({ title: '删除这份凭证？', content: media.unitNo === 1 ? '删除后请重新上传该位置的凭证，补齐后才能提交完工。' : '删除后将从本次服务照片中移除。', confirmText: '删除', confirmColor: '#C43B3B' })
      if (!result.confirm || !alive(this)) return
      const fresh = await getWorkOrder(this.data.orderId)
      if (!alive(this)) return
      await deleteEvidence(this.data.orderId, media.id, media.mediaId, fresh.version)
      if (alive(this)) wx.showToast({ title: '已删除', icon: 'success' })
    } catch (error) { if (alive(this)) wx.showToast({ title: message(error, '删除失败，请重试'), icon: 'none' }) }
    finally { if (alive(this)) { await this.load(true); if (alive(this)) this.setData({ busy: false }) } }
  },
  updateUpload(key: string, fields: Partial<UploadItem>) {
    if (!alive(this)) return
    this.setData({ uploads: this.data.uploads.map(q => q.key === key ? { ...q, ...fields } : q) }); this.renderOrder()
  },
  async processUploads(keys: string[]) {
    for (const key of keys) {
      if (!alive(this)) return
      const entry = this.data.uploads.find(q => q.key === key)
      if (!entry) continue
      let mediaId = entry.mediaId
      try {
        if (!mediaId) {
          let path = entry.path
          if (!entry.prepared) {
            this.updateUpload(key, { status: 'preparing', error: '' })
            path = await prepareMediaUpload(path, entry.mediaType === 'VIDEO' ? 'video' : 'image', entry.size)
            if (!alive(this)) return
          }
          this.updateUpload(key, { path, prepared: true, status: 'uploading', error: '', progress: 0 })
          const uploaded = await uploadEvidence(this.data.orderId, path, progress => this.updateUpload(key, { progress }))
          if (!alive(this)) return
          mediaId = String(uploaded.id)
        }
        this.updateUpload(key, { mediaId, status: 'uploading', progress: 100, error: '' })
        const fresh = await getWorkOrder(this.data.orderId)
        if (!alive(this)) return
        control(this).raw = fresh; this.renderOrder()
        if ((fresh.visitRound || 1)!==entry.visitRound) throw new Error('上门安排已更新，请移除此项并重新选择本次照片')
        if (!cardView(fresh).editableEvidence) throw new Error('工单状态已更新，凭证已转为只读')
        const service = fresh.items?.find(i => i.id === entry.itemId)
        const pair = service?.evidencePairs.find(p => p.unitNo === entry.unitNo)
        const bound = entry.stage === 'BEFORE' ? pair?.before : pair?.after
        if (bound?.mediaId !== mediaId) {
          if (entry.evidenceId) await replaceEvidence(this.data.orderId, entry.evidenceId, mediaId, entry.previousMediaId!, fresh.version)
          else { if (bound) throw new Error('该位置已更新，请移除此项后重新添加'); await bindEvidence(this.data.orderId, mediaId, entry.stage, entry.itemId, entry.unitNo, fresh.version) }
        }
        const latest = await getWorkOrder(this.data.orderId)
        if (!alive(this)) return
        control(this).raw = latest; this.updateUpload(key, { status: 'done', progress: 100 }); void this.loadImages()
      } catch (error) { if (alive(this)) this.updateUpload(key, { status: 'failed', error: message(error, '上传失败，点击重试') }) }
    }
  },
  async retryUpload(e: any) {
    if (!alive(this) || this.data.busy || this.data.uploadBusy || !this.data.order?.editableEvidence) return
    control(this).revision++; this.setData({ loading: false, uploadBusy: true }); try { await this.processUploads([String(e.currentTarget.dataset.key)]) } finally { if (alive(this)) this.setData({ uploadBusy: false }) }
  },
  async discardUpload(e: any) {
    if (this.data.uploadBusy || this.data.busy) return
    this.setData({ uploads: this.data.uploads.filter(q => q.key !== String(e.currentTarget.dataset.key)) }); this.renderOrder(); await this.load()
  },
  async primaryAction() { if (this.data.order?.status === 'IN_SERVICE') await this.submit(); else await this.command(this.data.order?.command || '') },
  async command(command: string) {
    if (!alive(this) || this.data.busy || this.data.uploadBusy || !this.data.order) return
    if (!['ACCEPT', 'REJECT', 'ARRIVE', 'START'].includes(command)) return
    control(this).revision++; this.setData({ loading: false, busy: true })
    const order = this.data.order
    try {
      const names: Record<string, string> = { ACCEPT: '接单', REJECT: '拒绝接单', ARRIVE: '标记已到达', START: '开始服务' }
      const result = await modal(command === 'REJECT' ? { title: '拒绝接单', editable: true, placeholderText: '请说明无法接单的原因' } : { title: `确认${names[command]}`, content: command === 'ACCEPT' ? '请确认能按预约时间提供服务。' : command === 'ARRIVE' ? '请确认已到达客户服务地址。' : '请确认现在开始提供服务。' })
      if (!result.confirm || !alive(this)) return
      if (command === 'REJECT' && !result.content?.trim()) { wx.showToast({ title: '请填写拒单原因', icon: 'none' }); return }
      await commandWorkOrder(order.id, command as 'ACCEPT', order.version, result.content?.trim() || '')
      if (alive(this)) wx.showToast({ title: '操作成功', icon: 'success' })
    } catch (error) { if (alive(this)) wx.showToast({ title: message(error, '操作失败，请重试'), icon: 'none' }) }
    finally { if (alive(this)) { await this.load(true); if (alive(this)) this.setData({ busy: false }) } }
  },
  async moreActions() {
    if (this.data.busy || this.data.uploadBusy || !this.data.order) return
    const pending = this.data.order.status === 'PENDING_ACCEPT'
    try {
      const result = await wx.showActionSheet({ itemList: pending ? ['拒绝接单', '与客户协商改期', '退回调度'] : ['与客户协商改期', '退回调度'] })
      if (!alive(this)) return
      const action = result.tapIndex - (pending ? 1 : 0)
      if (action < 0) await this.command('REJECT')
      else if (action === 0) this.reschedule()
      else await this.returnWorkOrder()
    } catch { /* Dismissing the menu does not change the work order. */ }
  },
  reschedule() {
    if (this.data.busy || this.data.uploadBusy) return
    const existing = this.data.order?.appointmentAt ? chinaDate(Date.parse(this.data.order.appointmentAt)) : ''
    this.setData({ showReschedule: true, newDate: existing >= chinaDate() ? existing : chinaDate(Date.now() + 86400000), newSlot: '', communicationConfirmed: false, dateStart: chinaDate(), dateEnd: chinaDate(Date.now() + 30 * 86400000) })
  },
  closeReschedule() { if (!this.data.busy) this.setData({ showReschedule: false }) },
  selectDate(e: any) { this.setData({ newDate: e.detail.value }) },
  selectSlot(e: any) { this.setData({ newSlot: String(e.currentTarget.dataset.value) }) },
  confirmCommunication() { this.setData({ communicationConfirmed: !this.data.communicationConfirmed }) },
  async saveReschedule() {
    if (!alive(this) || this.data.busy || this.data.uploadBusy || !this.data.order) return
    if (!this.data.newDate || !daytimeSlots.some(s => s.value === this.data.newSlot) || !this.data.communicationConfirmed) { wx.showToast({ title: '请选择时间并确认已与客户沟通', icon: 'none' }); return }
    if (Date.parse(`${this.data.newDate}T${this.data.newSlot}:00+08:00`) <= Date.now()) { wx.showToast({ title: '请选择尚未开始的时间段', icon: 'none' }); return }
    control(this).revision++; this.setData({ loading: false, busy: true })
    try {
      await workerReschedule(this.data.order.id, `${this.data.newDate}T${this.data.newSlot}:00+08:00`, this.data.newSlot, this.data.order.version)
      if (alive(this)) { this.setData({ showReschedule: false }); wx.showToast({ title: '已更新上门时间', icon: 'success' }) }
    } catch (error) { if (alive(this)) wx.showToast({ title: message(error, '改期失败，请重试'), icon: 'none' }) }
    finally { if (alive(this)) { await this.load(true); if (alive(this)) this.setData({ busy: false }) } }
  },
  async returnWorkOrder() {
    if (!alive(this) || this.data.busy || this.data.uploadBusy || !this.data.order) return
    control(this).revision++; this.setData({ loading: false, busy: true }); const order = this.data.order
    try {
      const reason = await modal({ title: '退回调度', editable: true, placeholderText: '请说明需要重新安排师傅的原因' })
      if (!reason.confirm || !alive(this)) return
      if (!reason.content?.trim()) { wx.showToast({ title: '请填写退回原因', icon: 'none' }); return }
      const confirm = await modal({ title: '确认退回？', content: '退回后由调度员重新安排，您将不再处理此工单。' })
      if (!confirm.confirm || !alive(this)) return
      await workerReturn(order.id, order.version, reason.content.trim())
      if (alive(this)) await wx.switchTab({ url: '/pages/work-orders/index' })
    } catch (error) { if (alive(this)) wx.showToast({ title: message(error, '退回失败，请重试'), icon: 'none' }) }
    finally { if (alive(this)) { await this.load(true); if (alive(this)) this.setData({ busy: false }) } }
  },
  updateSummary(e: WechatMiniprogram.Input) {
    this.setData({ summary: e.detail.value })
    if (!alive(this)) return
    try { wx.setStorageSync(this.draftKey(), { summary: e.detail.value }); this.setData({ draftSaved: true, draftError: '' }) }
    catch { this.setData({ draftSaved: false, draftError: '草稿暂未保存，请勿退出页面' }) }
  },
  async submit() {
    if (!alive(this) || this.data.busy || this.data.submitting || this.data.uploadBusy || this.data.order?.status !== 'IN_SERVICE') return
    if (this.data.uploads.some(q => q.status !== 'done')) { wx.showToast({ title: '请先重试或移除上传失败的文件', icon: 'none' }); wx.pageScrollTo({ selector: '#evidence', duration: 200 }); return }
    if (this.data.missing.length) { wx.showToast({ title: '请补齐服务前后凭证', icon: 'none' }); wx.pageScrollTo({ selector: `#evidence-${this.data.missing[0].itemId}`, duration: 200 }); return }
    if (Array.from(this.data.summary.trim()).length < 5) { wx.showToast({ title: '请填写至少5字的处理结果', icon: 'none' }); wx.pageScrollTo({ selector: '#completion', duration: 200 }); return }
    control(this).revision++; this.setData({ loading: false, busy: true, submitting: true })
    try {
      await submitCompletion(this.data.order.id, this.data.summary.trim(), this.data.order.version)
      if (alive(this)) { wx.removeStorageSync(this.draftKey()); this.setData({ draftSaved: false, summary: '' }); wx.showToast({ title: '已提交完工审核', icon: 'success' }) }
    } catch (error) { if (alive(this)) wx.showToast({ title: message(error, '提交失败，草稿已保留'), icon: 'none' }) }
    finally { if (alive(this)) { await this.load(true); if (alive(this)) this.setData({ busy: false, submitting: false }) } }
  },
})

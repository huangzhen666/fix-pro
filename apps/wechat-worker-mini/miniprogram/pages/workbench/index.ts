import { getWorkerOverview, type WorkerCount, type WorkOrder } from '../../services/work-orders'
import { cardView, filters } from '../../services/workflow'
const reads = new WeakMap<object, number>()
const identities = new WeakMap<object, string>()
Page({
  data: { loading: true, error: '', summary: [] as WorkerCount[], todos: [] as WorkOrder[] },
  onShow() {
    const token = wx.getStorageSync<string>('fixpro.worker.accessToken') || ''
    if (identities.get(this) !== token) { identities.set(this, token); this.setData({ summary: [], todos: [] }) }
    void this.load()
  },
  onHide() { reads.set(this, (reads.get(this) || 0) + 1) },
  onUnload() { reads.set(this, (reads.get(this) || 0) + 1) },
  onPullDownRefresh() { this.load().finally(() => wx.stopPullDownRefresh()) },
  async load() {
    const token = wx.getStorageSync<string>('fixpro.worker.accessToken') || '', generation = (reads.get(this) || 0) + 1
    reads.set(this, generation); this.setData({ loading: true, error: '' })
    const current = () => reads.get(this) === generation && token === (wx.getStorageSync<string>('fixpro.worker.accessToken') || '')
    try { const result = await getWorkerOverview(); if (current()) this.setData({ summary: result.summary, todos: result.todos.map(cardView) }) }
    catch (error) { if (current()) this.setData({ error: error instanceof Error ? error.message : '待办加载失败，请重试' }) }
    finally { if (current()) this.setData({ loading: false }) }
  },
  async openFilter(e: any) {
    const key = String(e.currentTarget.dataset.key || '')
    if (!filters.some(f => f.key === key)) return
    wx.setStorageSync('fixpro.worker.orderFilter', key)
    try { await wx.switchTab({ url: '/pages/work-orders/index' }) } catch { wx.showToast({ title: '工单列表打开失败，请重试', icon: 'none' }) }
  },
  open(e: any) { wx.navigateTo({ url: `/pages/work-order-detail/index?id=${encodeURIComponent(String(e.currentTarget.dataset.id))}` }) },
})

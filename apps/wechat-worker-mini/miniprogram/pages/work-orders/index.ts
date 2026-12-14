import { listWorkOrders, type WorkOrder } from '../../services/work-orders'
import { cardView, filters } from '../../services/workflow'
const reads = new WeakMap<object, number>()
const identities = new WeakMap<object, string>()
Page({
  data: { loading: false, loadingMore: false, error: '', items: [] as WorkOrder[], filters, selectedFilter: '', keyword: '', appliedKeyword: '', page: 0, hasMore: false },
  onShow() {
    const token = wx.getStorageSync<string>('fixpro.worker.accessToken') || ''
    if (identities.get(this) !== token) { identities.set(this, token); this.setData({ items: [], selectedFilter: '', keyword: '', appliedKeyword: '', page: 0 }) }
    const selected = wx.getStorageSync('fixpro.worker.orderFilter')
    if (typeof selected === 'string' && filters.some(f => f.key === selected)) { this.setData({ selectedFilter: selected, keyword: '', appliedKeyword: '' }); wx.removeStorageSync('fixpro.worker.orderFilter') }
    void this.load()
  },
  onHide() { reads.set(this, (reads.get(this) || 0) + 1); this.setData({ loading: false, loadingMore: false }) },
  onUnload() { reads.set(this, (reads.get(this) || 0) + 1) },
  onPullDownRefresh() { this.load().finally(() => wx.stopPullDownRefresh()) },
  onReachBottom() { this.loadMore() },
  inputKeyword(e: any) { this.setData({ keyword: e.detail.value }) },
  search() { this.setData({ appliedKeyword: this.data.keyword.trim() }); void this.load() },
  selectFilter(e: any) { const key = String(e.currentTarget.dataset.key); if (!filters.some(f => f.key === key)) return; this.setData({ selectedFilter: key, items: [], page: 0 }); void this.load() },
  loadMore() { if (this.data.hasMore && !this.data.loading && !this.data.loadingMore) void this.load(true) },
  open(e: any) { wx.navigateTo({ url: `/pages/work-order-detail/index?id=${encodeURIComponent(String(e.currentTarget.dataset.id))}` }) },
  async load(append = false) {
    // bindtap passes an event, which is never an append request.
    append = append === true
    const generation = (reads.get(this) || 0) + 1, token = wx.getStorageSync<string>('fixpro.worker.accessToken') || ''
    const page = append ? this.data.page + 1 : 1
    reads.set(this, generation); this.setData({ loading: !append, loadingMore: append, error: '' })
    const current = () => reads.get(this) === generation && token === (wx.getStorageSync<string>('fixpro.worker.accessToken') || '')
    try {
      const result = await listWorkOrders(this.data.selectedFilter, this.data.appliedKeyword, page)
      if (!current()) return
      const map = new Map((append ? this.data.items : []).map(item => [item.id, item]))
      result.items.map(cardView).forEach(item => map.set(item.id, item))
      const items = [...map.values()]
      this.setData({ items, page, hasMore: result.items.length > 0 && items.length < result.total })
    } catch (error) { if (current()) this.setData({ error: error instanceof Error ? error.message : '工单加载失败，请重试' }) }
    finally { if (current()) this.setData({ loading: false, loadingMore: false }) }
  },
})

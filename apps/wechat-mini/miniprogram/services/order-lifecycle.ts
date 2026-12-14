import { cancelCustomerOrder } from './orders'

const timers = new WeakMap<object, ReturnType<typeof setInterval>>()
const offsets = new WeakMap<object, number>()
const refreshes = new WeakMap<object, number>()
export function setOrderClock(owner: object, serverNow?: string) {
  const server = Date.parse(serverNow || '')
  offsets.set(owner, Number.isFinite(server) ? server - Date.now() : 0)
}
export function orderCountdown(owner: object, deadline?: string) {
  const expires = Date.parse(deadline || '')
  if (!Number.isFinite(expires)) return { seconds: 0, text: '', expired: false }
  const seconds = Math.max(0, Math.ceil((expires - Date.now() - (offsets.get(owner) || 0)) / 1000))
  return { seconds, text: `${Math.floor(seconds / 60)}分${String(seconds % 60).padStart(2, '0')}秒`, expired: seconds === 0 }
}
export function startOrderClock(owner: object, tick: () => void, interval = 1000) {
  stopOrderClock(owner)
  timers.set(owner, setInterval(tick, interval))
  tick()
}
export function stopOrderClock(owner: object) {
  const timer = timers.get(owner)
  if (timer !== undefined) clearInterval(timer)
  timers.delete(owner)
}
export function shouldRefreshExpiredOrder(owner: object, expired: boolean): boolean {
  if (!expired) return false
  const previous = refreshes.get(owner)
  if (previous !== undefined && Date.now() - previous < 5000) return false
  refreshes.set(owner, Date.now())
  return true
}
export async function confirmCancelCustomerOrder(id: string): Promise<boolean> {
  const result = await new Promise<WechatMiniprogram.ShowModalSuccessCallbackResult>((resolve, reject) => wx.showModal({
    title: '取消订单', content: '确定取消这笔未付款订单吗？取消后可重新下单。', confirmText: '取消订单', cancelText: '继续付款', success: resolve, fail: reject,
  }))
  if (!result.confirm) return false
  await cancelCustomerOrder(id)
  return true
}

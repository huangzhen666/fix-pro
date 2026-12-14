import type { WorkOrder, WorkOrderItem, Evidence } from './work-orders'
import { workOrderStatusLabel } from './status'
import { acceptanceReminder, scheduleNotice } from './appointment'
export const filters = [
  { key: '', label: '全部' }, { key: 'PENDING_ACCEPT', label: '待接单' }, { key: 'arrival', label: '待上门' },
  { key: 'IN_SERVICE', label: '服务中' }, { key: 'review', label: '待审核/验收' }, { key: 'followup', label: '待跟进' }, { key: 'finished', label: '已结束' },
]
export const daytimeSlots = ['08:00', '10:00', '12:00', '14:00', '16:00'].map(value => ({ value, label: `${value}–${String(Number(value.slice(0, 2)) + 2).padStart(2, '0')}:00` }))
export function chinaDate(value = Date.now()) { return new Date(value + 8 * 3600000).toISOString().slice(0, 10) }
export function appointmentDate(value?: string) {
  if (!value) return '待确认日期'
  const time = Date.parse(value)
  if (!Number.isFinite(time)) return value
  const date = new Date(time + 8 * 3600000)
  return `${date.getUTCMonth() + 1}月${date.getUTCDate()}日 周${'日一二三四五六'[date.getUTCDay()]}`
}
export function canEditEvidence(status: string) { return ['PENDING_ARRIVAL', 'ARRIVED', 'IN_SERVICE'].includes(status) }
export function nextSlots(item: WorkOrderItem, stage: 'BEFORE' | 'AFTER', reserved: number[] = []) {
  const taken = new Set(reserved)
  for (const pair of item.evidencePairs || []) if (stage === 'BEFORE' ? pair.before : pair.after) taken.add(pair.unitNo)
  return Array.from({ length: 32 }, (_, i) => i + 1).filter(n => !taken.has(n))
}
export function missingEvidence(order: WorkOrder) {
  return (order.items || []).flatMap(item => {
    const pair = item.evidencePairs?.find(p => p.unitNo === 1)
    return (['BEFORE', 'AFTER'] as const).filter(stage => !(stage === 'BEFORE' ? pair?.before : pair?.after)).map(stage => ({ itemId: item.id, stage, text: `${item.name}缺少服务${stage === 'BEFORE' ? '前' : '后'}凭证` }))
  })
}
function demandReadKey(order: WorkOrder) {
  const profile = wx.getStorageSync<{id?:string|number}>('fixpro.worker.profile')
  return profile?.id ? `fixpro.worker.demand-read.${profile.id}.${order.id}` : ''
}
export function markDemandRead(order: WorkOrder) {
  const key = demandReadKey(order)
  if (key) wx.setStorageSync(key, order.demandVersion || 0)
}
function demandUpdated(order:WorkOrder) {
  if (!order.demandVersion || order.demandVersion <= 0 || ['FINISHED','FINISHED_WITH_REVIEW_EXCEPTION','CANCELLED'].includes(order.status)) return false
  const key = demandReadKey(order)
  return !key || order.demandVersion > (Number(wx.getStorageSync(key)) || 0)
}
export function cardView(order: WorkOrder) {
  const reminder = acceptanceReminder(order.status, order.appointmentAt, order.appointmentSlot)
  const command = order.status === 'PENDING_ACCEPT' && !reminder.expired ? 'ACCEPT' : order.status === 'PENDING_ARRIVAL' ? 'ARRIVE' : order.status === 'ARRIVED' ? 'START' : ''
  const primary = ({ ACCEPT: '接单', ARRIVE: '标记已到达', START: '开始服务' } as Record<string, string>)[command] || (order.status === 'IN_SERVICE' ? '提交完工审核' : '')
  const notice = scheduleNotice(order.status,order.appointmentAt,order.appointmentSlot)
  const nextAction = ['REWORK_REQUIRED','SECOND_VISIT_PENDING'].includes(order.status) ? '等待调度确认本次上门安排' : order.status==='WAITING_CUSTOMER_SERVICE_CONFIRMATION' ? '正在协调处理，待调度确认下一步' : order.status==='WAITING_ACCEPTANCE' ? '等待客户确认服务结果' : order.status==='WAITING_QA_AUDIT' || order.status==='WAITING_DIRECTOR_AUDIT' ? '服务资料已提交，等待审核' : ''
  return { ...order, demandUpdated:demandUpdated(order), scheduleNotice:notice, nextAction, statusText: workOrderStatusLabel(order.status), serviceTitle: order.serviceTitle || (order.items || []).map(i => i.name).join('、') || '上门服务', appointmentDateText: appointmentDate(order.appointmentAt), acceptanceExpired: reminder.expired, acceptanceReminder: reminder.message, command, primary, editableEvidence: canEditEvidence(order.status), evidenceHint: order.status === 'PENDING_ACCEPT' ? '接单后可上传服务前、服务后照片。' : canEditEvidence(order.status) ? '每项服务至少各有一份服务前、服务后凭证，可多选补充。' : order.status === 'CANCELLED' ? '工单已取消，已有凭证仅可查看。' : '凭证已提交，当前仅可查看。', moreActions: ['PENDING_ACCEPT', 'PENDING_ARRIVAL'].includes(order.status) }
}
export type Stage = 'BEFORE' | 'AFTER'
export type GalleryMedia = Evidence & { mediaType: string; localUrl: string; failed: boolean; loading: boolean }

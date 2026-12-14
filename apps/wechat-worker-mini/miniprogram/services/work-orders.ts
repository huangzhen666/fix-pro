import { request, upload } from './request'

export interface WorkOrder {
 demandVersion?:number
 cancellationPending?:boolean
 visitRound?:number
 visits?:{round:number;workerName:string;appointmentAt?:string;appointmentSlot:string;summary:string;reason:string}[]
  id: string
  serviceTitle?: string
  reviewNote?: string
  workOrderNo: string
  orderNo: string
  status: string
  statusText?: string
  appointmentAt?: string
  appointmentSlot?: string
  appointmentSlotLabel?: string
  appointmentDateText?: string
  acceptanceExpired?: boolean
  acceptanceReminder?: string
  customerName?: string
  customerMobile?: string
  serviceAddress?: string
  items?: WorkOrderItem[]
  completionSummary?: string
  version: number
  evidence?: Evidence[]
}

export interface WorkOrderItem {
  serviceDescription:string;serviceNotice:string
  id: string
  name: string
  unit: string
  quantity: number
  customerNote?: string
  customerMedia: WorkOrderMedia[]
	 evidencePairs: EvidencePair[]
}

export interface EvidencePair {
  unitNo: number
  before?: Evidence
  after?: Evidence
}

export interface WorkOrderMedia {
  id: string
  mediaType: 'IMAGE' | 'VIDEO' | string
  url: string
  localUrl?: string
}

export interface Evidence {
 visitRound?:number
  id: string
  mediaId: string
  stage: 'BEFORE' | 'DURING' | 'AFTER'
  url: string
  mediaType?: string
  unitNo?: number
  createdAt?: string
}

export interface WorkOrderPage {
  items: WorkOrder[]
  total: number
}

export function listWorkOrders(status = '', keyword = '', page = 1): Promise<WorkOrderPage> {
  return request<WorkOrderPage>({ url: `/api/v1/worker/work-orders?status=${encodeURIComponent(status)}&q=${encodeURIComponent(keyword)}&page=${page}&pageSize=20` })
}
export interface WorkerCount { key: string; label: string; value: number }
export const getWorkerOverview = () => request<{ summary: WorkerCount[]; todos: WorkOrder[] }>({ url: '/api/v1/worker/work-orders/overview' })
export const replaceEvidence = (id: string, evidenceId: string, mediaId: string, previousMediaId: string, version: number) => request({ url: `/api/v1/worker/work-orders/${id}/evidence/${evidenceId}`, method: 'PUT', data: { mediaId: Number(mediaId), previousMediaId: Number(previousMediaId), version } })


export function getWorkOrder(id: string): Promise<WorkOrder> {
  return request<WorkOrder>({ url: `/api/v1/worker/work-orders/${id}` })
}

export function commandWorkOrder(id: string, command: 'ACCEPT' | 'REJECT' | 'ARRIVE' | 'START', version: number, reason = ''): Promise<{ updated: boolean }> {
  return request({ url: `/api/v1/worker/work-orders/${id}/${command}`, method: 'POST', data: { version, reason }, header: { 'Idempotency-Key': `${id}-${version}-${command}` } })
}

export function uploadEvidence(id: string, filePath: string, onProgress?: (progress: number) => void): Promise<{ id: string; mediaType: string }> {
  return upload(`/api/v1/worker/work-orders/${id}/media/images`, filePath, onProgress)
}

export function bindEvidence(id: string, mediaId: string, stage: Evidence['stage'], workOrderItemId: string, unitNo: number, version: number): Promise<{ updated: boolean }> {
  return request({ url: `/api/v1/worker/work-orders/${id}/evidence`, method: 'POST', data: { mediaId: Number(mediaId), stage, workOrderItemId: Number(workOrderItemId), unitNo, customerVisible: true, version } })
}

export function submitCompletion(id: string, completionSummary: string, version: number): Promise<{ updated: boolean }> {
  return request({ url: `/api/v1/worker/work-orders/${id}/submit-completion`, method: 'POST', data: { completionSummary, version }, header: { 'Idempotency-Key': `${id}-${version}-SUBMIT_COMPLETION` } })
}
export function workerReschedule(id: string, appointmentAt: string, appointmentSlot: string, version: number): Promise<{ updated: boolean }> { return request({ url: `/api/v1/worker/work-orders/${id}/reschedule`, method: 'POST', data: { appointmentAt, appointmentSlot, version, communicationConfirmed: true } }) }
export function workerReturn(id: string, version: number, reason: string): Promise<{ updated: boolean }> { return request({ url: `/api/v1/worker/work-orders/${id}/return`, method: 'POST', data: { version, reason } }) }

export const deleteEvidence = (id: string, evidenceId: string, previousMediaId: string, version: number) => request({ url: `/api/v1/worker/work-orders/${id}/evidence/${evidenceId}`, method: 'DELETE', data: { previousMediaId: Number(previousMediaId), version } })

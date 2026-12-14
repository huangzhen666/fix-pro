import type { CustomerWorkOrder } from './orders'
export function workPresentation(work: CustomerWorkOrder) {
  const needsAcceptance = ['WAITING_ACCEPTANCE','WAITING_QA_AUDIT','WAITING_DIRECTOR_AUDIT'].includes(work.status) && (!work.customerAcceptanceStatus || work.customerAcceptanceStatus === 'PENDING')
  const issue = ['REWORK_REQUIRED','SECOND_VISIT_PENDING','WAITING_CUSTOMER_SERVICE_CONFIRMATION'].includes(work.status)
  const finished = ['FINISHED','FINISHED_WITH_REVIEW_EXCEPTION'].includes(work.status)
  const labels:Record<string,[string,string]> = {
    PENDING_DISPATCH:['正在安排师傅','上门安排确定后，可在这里查看。'],
    PENDING_ACCEPT:['等待师傅接单','已安排服务师傅，请留意上门时间。'],
    PENDING_ARRIVAL:['等待师傅上门','请保持电话畅通，方便师傅联系您。'],
    ARRIVED:['师傅已到达','师傅将与您确认本次服务内容。'],
    IN_SERVICE:['师傅正在服务','服务结果和现场照片将在这里更新。'],
    FINISHED:['服务已完成','感谢您的信任，欢迎评价本次服务。'],
    FINISHED_WITH_REVIEW_EXCEPTION:['处理已结束','本次处理已沟通结束，可查看服务记录。'],
    CANCELLED:['订单已取消','可在订单详情中查看取消原因。'],
  }
  const [title,hint] = issue ? ['问题处理中',work.status==='SECOND_VISIT_PENDING' ? '正在协调再次上门，新的安排会在这里更新。':'已收到服务问题，将协调师傅继续处理。'] : needsAcceptance ? ['请确认服务结果','查看处理结果和现场照片，确认完成或反馈问题。'] : labels[work.status] || ['服务结果确认中','您已确认服务结果，正在完成本次服务记录。']
  return { title,hint,needsAcceptance,issue,finished,priority:issue?0:needsAcceptance?1:finished?3:2 }
}

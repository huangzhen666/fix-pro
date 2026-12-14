import { request } from './request'
export interface OrderResult { id:string;orderNo:string;status:string;totalAmount:number;createdAt:string }
export const createOrder=(data:{contactName:string;contactMobile:string;serviceAddress:string;appointmentDate:string;appointmentSlot:string;cartItemIds?:string[];directItem?:{skuId:string;skuVersion:number;quantity:number;demandDescription?:string;mediaIds?:string[]}},key:string)=>request<OrderResult>({url:'/api/v1/mini/orders',method:'POST',data,header:{'Idempotency-Key':key}})
export const repeatCustomerOrder=(id:string)=>request<{itemsCopied:number}>({url:`/api/v1/mini/orders/${id}/repeat`,method:'POST'})
export interface CustomerOrderSummary { pendingAcceptanceCount?:number;pendingIssueCount?:number;serviceTitle?:string; paymentExpiresAt?:string; canCancel:boolean; paymentRequired:boolean;paidAmount:number;paymentChannel:string; id:string; orderNo:string; status:string; statusText?:string; cancelReason?:string; totalAmount:number; itemCount:number; workOrderTotal:number; workOrderFinished:number; createdAt:string; statusUpdatedAt?:string }
export interface CustomerEvidence { visitRound?:number; mediaType?:string; id:string; mediaId:string; stage:string; workOrderItemId?:string; unitNo?:number; itemName?:string; url:string; createdAt:string }
export interface CustomerTimelineEvent { code:string; operatorType:string; note?:string; createdAt:string }
export interface CustomerWorkOrder { appointmentChangeNote?:string; serviceTitle?:string; acceptanceDueAt?:string; visitRound?:number; visits?:{round:number;workerName:string;appointmentAt?:string;appointmentSlot:string;summary:string;reason:string}[]; rated?:boolean; id:string; workOrderNo:string; status:string; statusText?:string; customerAcceptanceStatus?:string; assigneeName?:string; appointmentAt?:string; appointmentSlot?:string; appointmentSlotLabel?:string; completionSummary?:string; version:number; evidence:CustomerEvidence[] }
export interface SupportRequest { id:string; kind:'CANCEL'|'AFTER_SALE'; status:string; reason:string; response?:string; workOrderId?:string; createdAt:string }
export interface CustomerOrderDetail { supportRequests?:SupportRequest[]; items:{id:string;name:string;unit:string;quantity:number;subtotal:number;serviceDescription:string;serviceNotice:string;demandDescription:string}[]; id:string; orderNo:string; status:string; statusText?:string; cancelReason?:string; contactName:string; contactMobile:string; serviceAddress:string; totalAmount:number; version:number; createdAt:string; appointmentAt?:string; appointmentSlot?:string; appointmentSlotLabel?:string; workOrders:CustomerWorkOrder[] }
export const listCustomerOrders=(status='',page=1,pageSize=50)=>request<{items:CustomerOrderSummary[];total:number;serverNow?:string}>({url:`/api/v1/mini/orders?page=${page}&pageSize=${pageSize}${status ? `&status=${encodeURIComponent(status)}` : ''}`,method:'GET'})
export const getCustomerOrder=(id:string)=>request<CustomerOrderDetail>({url:`/api/v1/mini/orders/${id}`,method:'GET'})
export const getWorkOrderTimeline=(id:string)=>request<{items:CustomerTimelineEvent[]}>({url:`/api/v1/mini/work-orders/${id}/timeline`,method:'GET'})
export const acceptWorkOrder=(id:string,decision:'ACCEPT'|'REJECT',version:number,reason='')=>request<{updated:boolean}>({url:`/api/v1/mini/work-orders/${id}/acceptance`,method:'POST',data:{decision,version,reason},header:{'Idempotency-Key':`${id}-${version}-${decision}`}})
export const rateWorkOrder=(id:string,stars:number,content:string,version:number)=>request<{created:boolean}>({url:`/api/v1/mini/work-orders/${id}/rating`,method:'POST',data:{stars,content,version},header:{'Idempotency-Key':`${id}-${version}-rating`}})

export const customerOrderStage=(item:CustomerOrderSummary):string=>item.status==='PENDING_CONFIRMATION' && item.paymentRequired && item.paidAmount<item.totalAmount ? 'PENDING_PAYMENT' : item.status

export interface CustomerOrderCounts { pendingAcceptance?:number; pendingPayment:number;pendingService:number;inService:number;pendingRating:number;returned:number }
export const getCustomerOrderCounts=()=>request<CustomerOrderCounts>({url:'/api/v1/mini/orders/counts',method:'GET'})
export const cancelCustomerOrder=(id:string)=>request<{cancelled:boolean}>({url:`/api/v1/mini/orders/${id}/cancel`,method:'POST'})

export const requestOrderSupport=(id:string,kind:"CANCEL"|"AFTER_SALE",reason:string,workOrderId?:string)=>request<{updated:boolean}>({url:`/api/v1/mini/orders/${id}/support`,method:"POST",data:{kind,reason,workOrderId}})

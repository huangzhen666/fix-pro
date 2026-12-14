const warningWindowMs = 30 * 60 * 1000

export function appointmentEndAt(appointmentAt?: string, appointmentSlot?: string) {
  if (!appointmentAt || !/^(08|10|12|14|16):00$/.test(appointmentSlot ?? '')) return undefined
  const value=Date.parse(appointmentAt)
  if(!Number.isFinite(value))return undefined
  const day=new Date(value+8*3600000).toISOString().slice(0,10)
  return new Date(Date.parse(`${day}T${appointmentSlot}:00+08:00`)+2*3600000)
}

export function acceptanceReminder(status: string, appointmentAt?: string, appointmentSlot?: string) {
  if (status !== 'PENDING_ACCEPT') return { expired: false, message: '' }
  const deadline = appointmentEndAt(appointmentAt, appointmentSlot)
  if (!deadline) return { expired: false, message: '' }
  const remaining = deadline.getTime() - Date.now()
  if (remaining <= 0) return { expired: true, message: '预约时间段已结束，不能再接单，请联系调度员。' }
  if (remaining <= warningWindowMs) return { expired: false, message: `预约时间段即将结束，请在 ${Math.ceil(remaining / 60000)} 分钟内接单。` }
  return { expired: false, message: '' }
}

export function scheduleNotice(status:string,at?:string,slot?:string){
 if(!['PENDING_ARRIVAL','ARRIVED','IN_SERVICE'].includes(status))return ''
 const end=appointmentEndAt(at,slot);if(!end || end.getTime()>Date.now())return ''
 return status==='IN_SERVICE' ? '预约时段已过，请继续完成服务并及时提交结果。' : '预约时段已过，请联系调度更新安排。'
}

import { useState } from 'react'
import { Alert, Button, Input, Modal, Space, Tag, Typography, message } from 'antd'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { apiRequest } from '../api/http'
import { useAuthStore } from '../stores/authStore'

interface SupportRequest {
  id: string
  kind: 'CANCEL' | 'AFTER_SALE'
  status: 'PENDING' | 'APPROVED' | 'REJECTED' | 'RESOLVED'
  reason: string
  response?: string
  createdAt: string
}

export function OrderSupport({orderId}: {orderId: string}) {
  const client = useQueryClient()
  const auth = useAuthStore()
  const [action, setAction] = useState<{ item: SupportRequest; decision: 'REJECT'|'RESOLVE'|'FOLLOWUP'; label: string }>()
  const [reason, setReason] = useState('')
  const query = useQuery({
    queryKey: ['order-support', orderId],
    queryFn: () => apiRequest<SupportRequest[]>(`/api/v1/admin/orders/${orderId}/support`),
    refetchInterval: 5000,
  })
  const handle = useMutation({
    mutationFn: () => apiRequest(`/api/v1/admin/orders/${orderId}/support`, {
      method: 'POST',
      body: JSON.stringify({requestId: action?.item.id, decision: action?.decision, reason: reason.trim()}),
    }),
    onSuccess: () => {
      message.success(action?.decision === 'FOLLOWUP' ? '已转至待再次安排' : '处理结果已保存')
      setAction(undefined)
      for (const key of ['order-support','work-orders','orders','order-drawer','dashboard']) void client.invalidateQueries({queryKey:[key]})
    },
    onError: (e:Error) => message.error(e.message),
  })
  if (query.isError) return <Alert type="warning" message="处理记录加载失败" action={<Button onClick={() => query.refetch()}>重试</Button>} />
  if (!query.data?.length) return null
  const canHandle = auth.user?.platformSuperAdmin || auth.permissions.includes('fulfillment.customer_service')
  const labels = {PENDING:'待处理', APPROVED:'已通过', REJECTED:'未通过', RESOLVED:'已处理'}
  function open(item:SupportRequest, decision:'REJECT'|'RESOLVE'|'FOLLOWUP', label:string) {
    setReason('')
    setAction({item,decision,label})
  }
  return <Space direction="vertical" style={{width:'100%'}}>
    <Typography.Title level={5}>售后与取消记录</Typography.Title>
    {query.data.map(item => <div key={item.id}>
      <Space wrap>
        <strong>{item.kind === 'CANCEL' ? '申请取消' : '服务问题'}</strong>
        <Tag color={item.status === 'PENDING' ? 'gold' : 'blue'}>{labels[item.status]}</Tag>
        <Typography.Text type="secondary">{new Date(item.createdAt).toLocaleString('zh-CN',{timeZone:'Asia/Shanghai'})}</Typography.Text>
      </Space>
      <div>{item.reason}</div>
      {item.response && <Typography.Text type="secondary">{item.response}</Typography.Text>}
      {item.status === 'PENDING' && (item.kind === 'CANCEL'
        ? <Space wrap>
          <Typography.Text type="secondary">同意取消时，请在上方选择「取消并退款」。</Typography.Text>
          {canHandle && <Button onClick={() => open(item,'REJECT','保留上门安排')}>保留上门安排</Button>}
        </Space>
        : canHandle && <Space wrap>
          <Button onClick={() => open(item,'FOLLOWUP','转为再次上门')}>转为再次上门</Button>
          <Button onClick={() => open(item,'RESOLVE','记录处理结果')}>记录处理结果</Button>
        </Space>)}
    </div>)}
    <Modal open={Boolean(action)} title={action?.label} onCancel={() => setAction(undefined)}
      okButtonProps={{disabled:!reason.trim()}} confirmLoading={handle.isPending} onOk={() => handle.mutate()}>
      <Input.TextArea rows={3} maxLength={512} value={reason} onChange={e => setReason(e.target.value)} placeholder="填写客户可见的处理说明" />
    </Modal>
  </Space>
}

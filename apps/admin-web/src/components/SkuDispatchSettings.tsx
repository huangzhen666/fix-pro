import { useState } from 'react'
import { Alert, Button, InputNumber, Modal, Select, Space, Typography, message } from 'antd'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { apiRequest } from '../api/http'
import { useAuthStore } from '../stores/authStore'

interface Settings {
  slotLimit: number
  options?: {id:string; name:string}[]
  skills: {id:string; mandatory:boolean}[]
}

export function SkuDispatchSettings({id}: {id:string}) {
  const [open,setOpen] = useState(false)
  const [draft,setDraft] = useState<Settings>()
  const auth = useAuthStore()
  const client = useQueryClient()
  const path = `/api/v1/admin/catalog/skus/${id}/dispatch-settings`
  const current = useQuery({queryKey:['sku-dispatch-settings',id],queryFn:()=>apiRequest<Settings>(path),enabled:open})
  const save = useMutation({
    mutationFn: (settings:Settings) => apiRequest<Settings>(path,{method:'PUT',body:JSON.stringify(settings)}),
    onSuccess: value => {
      client.setQueryData<Settings>(['sku-dispatch-settings',id],old=>({...value,options:old?.options}))
      void client.invalidateQueries({queryKey:['worker-candidates']})
      message.success('接单与派单设置已保存')
      setOpen(false)
    },
    onError: (e:Error) => message.error(e.message),
  })
  if (!auth.user?.platformSuperAdmin && !auth.permissions.includes('catalog.sku.update')) return null
  const value = draft || current.data
  const mandatory = value?.skills.filter(skill=>skill.mandatory).map(skill=>skill.id)
  const options = current.data?.options?.map(skill=>({value:skill.id,label:skill.name})) || []
  return <>
    <Button onClick={()=> {setDraft(undefined);setOpen(true)}}>接单与派单设置</Button>
    <Modal title="接单与派单设置" open={open} onCancel={()=>setOpen(false)}
      confirmLoading={save.isPending} okButtonProps={{disabled:!value || current.isError}} onOk={()=>{if(value)save.mutate(value)}}>
      {current.isError && <Alert type="error" message="设置未能加载" action={<Button onClick={()=>{void current.refetch()}}>重试</Button>}/>}
      {value && <Space direction="vertical" style={{width:'100%'}}>
        <Typography.Text strong>每个时段的线上接单上限</Typography.Text>
        <InputNumber min={0} max={999} precision={0} value={value.slotLimit} onChange={limit=>setDraft({...value,slotLimit:limit ?? 0})} />
        <Typography.Text type="secondary">填 0 表示此服务不单独限额。此处只能限制接单数量，实际安排仍由调度确认。</Typography.Text>
        <Typography.Text strong>服务相关技能</Typography.Text>
        <Select mode="multiple" style={{width:'100%'}} options={options} value={value.skills.map(skill=>skill.id)}
          onChange={(ids:string[])=>setDraft({...value,skills:ids.map(skillId=>({id:skillId,mandatory:mandatory?.includes(skillId) || false}))})}/>
        <Typography.Text strong>必须具备的技能</Typography.Text>
        <Select mode="multiple" style={{width:'100%'}} value={mandatory} options={options.filter(option=>value.skills.some(skill=>skill.id===option.value))}
          onChange={(ids:string[])=>setDraft({...value,skills:value.skills.map(skill=>({...skill,mandatory:ids.includes(skill.id)}))})}/>
      </Space>}
    </Modal>
  </>
}

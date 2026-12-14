import { Alert, Button, Card, Col, Empty, Result, Row, Skeleton, Space, Statistic, Table, Typography } from 'antd'
import { useQuery } from '@tanstack/react-query'
import { useNavigate } from 'react-router'
import { getDashboard, type DashboardDay } from '../api/dashboard'
import { useAuthStore } from '../stores/authStore'

const money = (amount: number) => (amount / 100).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
const tasks = [
  { status: 'ORDER_READY', label: '可确认订单', path: '/orders?status=ready', permission: 'order.view' },
  { status: 'ORDER_SUPPORT', label: '待处理申请', path: '/orders?status=support', permission: 'order.view' },
  { status: 'REFUND_ISSUE', label: '退款异常', path: '/orders?status=refund-issue', permission: 'order.view' },
  { status: 'ACCEPT_SOON', label: '临近上门未接单', path: '/work-orders?status=accept-soon', permission: 'fulfillment.view' },
  { status: 'EXPIRED_VISIT', label: '超时待改约', path: '/work-orders?status=expired-visit', permission: 'fulfillment.view' },
  { status: 'PENDING_DISPATCH', label: '待派工单', permission: 'fulfillment.view' },
  { status: 'PENDING_ACCEPT', label: '待师傅接单', permission: 'fulfillment.view' },
  { status: 'IN_SERVICE', label: '服务中', permission: 'fulfillment.view' },
  { status: 'WAITING_QA_AUDIT', label: '待质检初审', permission: 'fulfillment.view' },
  { status: 'WAITING_DIRECTOR_AUDIT', label: '待总监审核', permission: 'fulfillment.view' },
  { status: 'WAITING_ACCEPTANCE', label: '待客户验收', permission: 'fulfillment.view' },
  { status: 'WAITING_CUSTOMER_SERVICE_CONFIRMATION', label: '待客服确认', permission: 'fulfillment.view' },
  { status: 'SECOND_VISIT_PENDING', label: '待二次上门', permission: 'fulfillment.view' },
  { status: 'REWORK_REQUIRED', label: '待返工', permission: 'fulfillment.view' },
  { status: 'WAITING_COMPLETION_REVIEW', label: '待完工审核', permission: 'fulfillment.view' },
]
const shortcuts = [
  { label: '订单中心', path: '/orders', permission: 'order.view' },
  { label: '履约调度', path: '/work-orders', permission: 'fulfillment.view' },
  { label: '师傅管理', path: '/workers', permission: 'worker.view' },
  { label: '用户管理', path: '/customers', permission: 'customer.view' },
  { label: '服务 SKU', path: '/catalog/skus', permission: 'catalog.sku.view' },
]

export function DashboardPage() {
  const navigate = useNavigate()
  const permissions = useAuthStore(state => state.permissions)
  const user = useAuthStore(state => state.user)
  const allowed = permissions.includes('dashboard.view')
  const query = useQuery({
    queryKey: ['dashboard', user?.orgId, user?.adminUserId],
    queryFn: getDashboard,
    enabled: allowed,
    refetchInterval: 60_000,
  })
  if (!allowed) return <Result status="403" title="暂无经营概览权限" subTitle="请从左侧菜单进入已获授权的模块，或联系管理员分配权限。" />

  const data = query.data
  const visibleTasks = tasks.filter(task => !['REWORK_REQUIRED', 'WAITING_COMPLETION_REVIEW'].includes(task.status) || (data?.pending[task.status] ?? 0) > 0)
  const links = shortcuts.filter(link => permissions.includes(link.permission))
  return (
    <Space orientation="vertical" size="large" style={{ width: '100%' }}>
      <Row justify="space-between" align="middle">
        <Col><Typography.Title level={3} style={{ margin: 0 }}>经营概览</Typography.Title><Typography.Text type="secondary">当前组织 · 北京时间 · 每分钟自动更新</Typography.Text></Col>
        <Col><Space><Typography.Text type="secondary">{data ? `更新于 ${new Date(data.asOf).toLocaleString('zh-CN', { timeZone: 'Asia/Shanghai', hour12: false })}` : ''}</Typography.Text><Button loading={query.isFetching} onClick={() => void query.refetch()}>刷新数据</Button></Space></Col>
      </Row>
      {query.isError && <Alert type="error" showIcon title={data ? '更新失败，当前显示上次成功获取的数据' : '经营数据加载失败'} description={query.error.message} action={<Button onClick={() => void query.refetch()}>重试</Button>} />}
      {query.isPending ? <Card><Skeleton active paragraph={{ rows: 6 }} /></Card> : data ? <>
        <Row gutter={[16, 16]}>
          <Col xs={24} sm={12} xl={6}><Card><Statistic title="今日新增订单" value={data.today.orders} suffix="单" /></Card></Col>
          <Col xs={24} sm={12} xl={6}><Card><Statistic title="今日真实收款" value={money(data.today.paidAmount)} prefix="¥" /></Card></Col>
          <Col xs={24} sm={12} xl={6}><Card><Statistic title="今日成功退款" value={money(data.today.refundAmount)} prefix="¥" /></Card></Col>
          <Col xs={24} sm={12} xl={6}><Card><Statistic title="今日新增客户" value={data.today.newCustomers} suffix="人" /></Card></Col>
        </Row>
        <Card title="运营待办" extra={<Typography.Text type="secondary">当前未处理数量</Typography.Text>}>
          <Row gutter={[16, 24]}>{visibleTasks.map(task => <Col key={task.status} xs={12} md={6}>
            <Statistic title={task.label} value={data.pending[task.status] ?? 0} />
            {permissions.includes(task.permission) && <Button type="link" style={{ paddingInline: 0 }} onClick={() => navigate(task.path ?? `/work-orders?status=${task.status}`)}>查看处理</Button>}
          </Col>)}</Row>
          <Typography.Paragraph type="secondary" style={{ marginBottom: 0, marginTop: 16 }}>可确认订单已排除待付款、退款中和待处理的取消申请。</Typography.Paragraph>
        </Card>
        <Card title="近 7 天经营趋势" extra={<Typography.Text type="secondary">包含今日</Typography.Text>}>
          <Table<DashboardDay> rowKey="date" size="small" pagination={false} dataSource={data.trend} scroll={{ x: 760 }} columns={[
            { title: '日期', dataIndex: 'date' },
            { title: '新增订单', dataIndex: 'orders', align: 'right' },
            { title: '下单金额（元）', dataIndex: 'orderAmount', align: 'right', render: money },
            { title: '真实收款（元）', dataIndex: 'paidAmount', align: 'right', render: money },
            { title: '成功退款（元）', dataIndex: 'refundAmount', align: 'right', render: money },
            { title: '净收款（元）', align: 'right', render: (_, day) => money(day.paidAmount - day.refundAmount) },
            { title: '新增客户', dataIndex: 'newCustomers', align: 'right' },
          ]} />
          <Typography.Paragraph type="secondary" style={{ marginBottom: 0, marginTop: 16 }}>下单金额包含取消及未付款订单，不代表收入。收款和退款分别按支付成功、退款成功时间统计，仅计微信真实交易；净收款为当日收款减当日退款，可能为负。新增客户仅计微信小程序注册。</Typography.Paragraph>
        </Card>
      </> : <Empty description="暂无可用的经营数据，请重试" />}
      {links.length > 0 && <Card title="快捷入口"><Space wrap>{links.map(link => <Button key={link.path} onClick={() => navigate(link.path)}>{link.label}</Button>)}</Space></Card>}
    </Space>
  )
}

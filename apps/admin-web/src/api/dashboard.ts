import { apiRequest } from './http'

export interface DashboardDay {
  date: string
  orders: number
  orderAmount: number
  paidAmount: number
  refundAmount: number
  newCustomers: number
}

export interface DashboardOverview {
  asOf: string
  timezone: string
  today: DashboardDay
  pending: Partial<Record<string, number>>
  trend: DashboardDay[]
}

export const getDashboard = () => apiRequest<DashboardOverview>('/api/v1/admin/dashboard')

import { apiClient } from './client'

export interface CheckinCalendarDay {
  date: string
  checked: boolean
}

export interface CheckinStatus {
  enabled: boolean
  checked_in: boolean
  date: string
  reward: number
  next_reward: number
  rewards: number[]
  consecutive_days: number
  streak_day: number
  progress_count: number
  calendar: CheckinCalendarDay[]
  month: string
  balance: number
  currency: string
}

export interface CheckinResult {
  reward: number
  balance: number
  balance_before: number
  consecutive_days: number
  streak_day: number
  date: string
}

export interface CheckinHistoryItem {
  date: string
  streak_day: number
  reward: number
}

export interface CheckinHistoryPage {
  items: CheckinHistoryItem[]
  total: number
}

export interface CheckinConfig {
  enabled: boolean
  rewards: number[]
}

export interface CheckinStats {
  today_users: number
  total_users: number
  total_checkins: number
  total_reward: number
}

export interface CheckinRecord {
  user_id: number
  email: string
  date: string
  streak_day: number
  reward: number
}

export interface CheckinRecordsPage {
  items: CheckinRecord[]
  total: number
}

export async function getCheckinStatus(month?: string): Promise<CheckinStatus> {
  const params = month ? { month } : undefined
  return (await apiClient.get<CheckinStatus>('/checkin', { params })).data
}

export async function postCheckin(): Promise<CheckinResult> {
  return (await apiClient.post<CheckinResult>('/checkin')).data
}

export async function getCheckinHistory(page = 1, pageSize = 20): Promise<CheckinHistoryPage> {
  return (
    await apiClient.get<CheckinHistoryPage>('/checkin/history', {
      params: { page, page_size: pageSize }
    })
  ).data
}

export async function getCheckinConfig(): Promise<CheckinConfig> {
  return (await apiClient.get<CheckinConfig>('/admin/checkins/config')).data
}

export async function saveCheckinConfig(payload: CheckinConfig): Promise<CheckinConfig> {
  return (await apiClient.put<CheckinConfig>('/admin/checkins/config', payload)).data
}

export async function getCheckinStats(): Promise<CheckinStats> {
  return (await apiClient.get<CheckinStats>('/admin/checkins/stats')).data
}

export async function getCheckinRecords(page = 1, pageSize = 20): Promise<CheckinRecordsPage> {
  return (
    await apiClient.get<CheckinRecordsPage>('/admin/checkins/records', {
      params: { page, page_size: pageSize }
    })
  ).data
}

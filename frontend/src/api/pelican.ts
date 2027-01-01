import { apiClient } from './client'

export interface PelicanSettings {
  enabled: boolean
  showcase_enabled: boolean
  max_items: number
  retention_days: number
}

export interface PelicanPlan {
  id: number
  group_id: number
  group_name: string
  model: string
  reasoning_effort: string
  prompt: string
  enabled: boolean
  interval_minutes: number
  samples: number
  next_run_at?: string
  last_run_at?: string
  created_at: string
  updated_at: string
}

export interface PelicanWork {
  id: number
  plan_id?: number
  group_id: number
  group_name: string
  model: string
  reasoning_effort: string
  prompt: string
  content?: string
  format: 'svg' | 'html'
  status: string
  duration_ms: number
  error_message?: string
  created_at: string
}

export interface PelicanShowcaseResponse {
  enabled: boolean
  works: PelicanWork[]
  settings: PelicanSettings
}

export const pelicanAdminAPI = {
  async getSettings(): Promise<PelicanSettings> {
    const { data } = await apiClient.get('/admin/pelican-tests/settings')
    return data
  },
  async updateSettings(payload: PelicanSettings): Promise<PelicanSettings> {
    const { data } = await apiClient.put('/admin/pelican-tests/settings', payload)
    return data
  },
  async listPlans(): Promise<PelicanPlan[]> {
    const { data } = await apiClient.get('/admin/pelican-tests/plans')
    return data
  },
  async createPlan(payload: Partial<PelicanPlan>): Promise<PelicanPlan> {
    const { data } = await apiClient.post('/admin/pelican-tests/plans', payload)
    return data
  },
  async updatePlan(id: number, payload: Partial<PelicanPlan>): Promise<PelicanPlan> {
    const { data } = await apiClient.put(`/admin/pelican-tests/plans/${id}`, payload)
    return data
  },
  async deletePlan(id: number): Promise<void> {
    await apiClient.delete(`/admin/pelican-tests/plans/${id}`)
  },
  async runPlan(id: number): Promise<{ works: PelicanWork[] }> {
    const { data } = await apiClient.post(`/admin/pelican-tests/plans/${id}/run`, null, { timeout: 240000 })
    return data
  },
  async listWorks(limit = 100): Promise<PelicanWork[]> {
    const { data } = await apiClient.get('/admin/pelican-tests/works', { params: { limit } })
    return data
  },
  async deleteWork(id: number): Promise<void> {
    await apiClient.delete(`/admin/pelican-tests/works/${id}`)
  }
}

export const pelicanAPI = {
  async getShowcase(): Promise<PelicanShowcaseResponse> {
    const { data } = await apiClient.get('/pelican/showcase')
    return data
  }
}

import { apiClient } from './client'

export interface PelicanSettings {
  enabled: boolean
  showcase_enabled: boolean
  allow_api_access: boolean
  max_items: number
  retention_days: number
  self_test_price_usd: number
  self_test_fixed_price_enabled: boolean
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
  max_tokens: number
  use_random_question: boolean
  candy_enabled: boolean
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
  source?: string
  account_id?: number
  account_name?: string
  upstream_url?: string
  candy_enabled?: boolean
  candy_question?: string
  candy_verdict?: string
  candy_answer?: string
  candy_error?: string
  candy_checked_at?: string
  score?: number
  candy_score?: number
  created_at: string
}

export interface PelicanQuestion {
  id: number
  prompt: string
  criteria: string
  enabled: boolean
  created_at: string
  updated_at: string
}

export interface PelicanSelfTest {
  id: number
  user_id: number
  group_id: number
  group_name: string
  model: string
  reasoning_effort: string
  prompt: string
  api_key_id?: number
  max_tokens: number
  status: string
  work_id?: number
  cost_usd: number
  error_message: string
  created_at: string
  updated_at: string
}

export interface PelicanCandyConfig {
  id: number
  group_id: number
  group_name: string
  model: string
  reasoning_effort: string
  question: string
  expected_answer: string
  enabled: boolean
  interval_minutes: number
  next_run_at?: string
  last_run_at?: string
  created_at: string
  updated_at: string
}

export interface PelicanCandyResult {
  id: number
  config_id?: number
  group_id: number
  group_name: string
  model: string
  reasoning_effort: string
  question?: string
  answer?: string
  verdict: 'correct' | 'incorrect' | 'error' | string
  error_message?: string
  duration_ms: number
  created_at: string
}

export interface PelicanCandyQuestion {
  id: number
  question: string
  expected_answer: string
  enabled: boolean
  created_at: string
  updated_at: string
}

export interface PelicanShowcaseResponse {
  enabled: boolean
  works: PelicanWork[]
  settings: PelicanSettings
  candy_results?: PelicanCandyResult[]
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
  async runPlan(id: number): Promise<{ started: boolean; already_running?: boolean }> {
    const { data } = await apiClient.post(`/admin/pelican-tests/plans/${id}/run`, null, { timeout: 15000 })
    return data
  },
  async getPlanRunStatus(id: number): Promise<{ running: boolean }> {
    const { data } = await apiClient.get(`/admin/pelican-tests/plans/${id}/run-status`)
    return data
  },
  async listWorks(limit = 100): Promise<PelicanWork[]> {
    const { data } = await apiClient.get('/admin/pelican-tests/works', { params: { limit } })
    return data
  },
  async deleteWork(id: number): Promise<void> {
    await apiClient.delete(`/admin/pelican-tests/works/${id}`)
  },
  async listQuestions(): Promise<PelicanQuestion[]> {
    const { data } = await apiClient.get('/admin/pelican-tests/questions')
    return data
  },
  async createQuestion(prompt: string, criteria: string): Promise<PelicanQuestion> {
    const { data } = await apiClient.post('/admin/pelican-tests/questions', { prompt, criteria })
    return data
  },
  async deleteQuestion(id: number): Promise<void> {
    await apiClient.delete(`/admin/pelican-tests/questions/${id}`)
  },
  async listCandyConfigs(): Promise<PelicanCandyConfig[]> {
    const { data } = await apiClient.get('/admin/pelican-tests/candy/configs')
    return data
  },
  async createCandyConfig(payload: Partial<PelicanCandyConfig>): Promise<PelicanCandyConfig> {
    const { data } = await apiClient.post('/admin/pelican-tests/candy/configs', payload)
    return data
  },
  async updateCandyConfig(id: number, payload: Partial<PelicanCandyConfig>): Promise<PelicanCandyConfig> {
    const { data } = await apiClient.put(`/admin/pelican-tests/candy/configs/${id}`, payload)
    return data
  },
  async deleteCandyConfig(id: number): Promise<void> {
    await apiClient.delete(`/admin/pelican-tests/candy/configs/${id}`)
  },
  async runCandyConfig(id: number): Promise<PelicanCandyResult> {
    const { data } = await apiClient.post(`/admin/pelican-tests/candy/configs/${id}/run`, null, { timeout: 120000 })
    return data
  },
  async listCandyResults(limit = 100): Promise<PelicanCandyResult[]> {
    const { data } = await apiClient.get('/admin/pelican-tests/candy/results', { params: { limit } })
    return data
  },
  async clearSelfTests(): Promise<{ deleted_self_tests: number; deleted_works: number }> {
    const { data } = await apiClient.delete('/admin/pelican-tests/self-tests')
    return data
  },
  async listCandyQuestions(): Promise<PelicanCandyQuestion[]> {
    const { data } = await apiClient.get('/admin/pelican-tests/candy/questions')
    return data
  },
  async createCandyQuestion(question: string, expected_answer: string): Promise<PelicanCandyQuestion> {
    const { data } = await apiClient.post('/admin/pelican-tests/candy/questions', { question, expected_answer })
    return data
  },
  async deleteCandyQuestion(id: number): Promise<void> {
    await apiClient.delete(`/admin/pelican-tests/candy/questions/${id}`)
  }
}

export const pelicanAPI = {
  async getShowcase(): Promise<PelicanShowcaseResponse> {
    const { data } = await apiClient.get('/pelican/showcase')
    return data
  },
  async listSelfTests(): Promise<PelicanSelfTest[]> {
    const { data } = await apiClient.get('/pelican/self-tests')
    return data
  },
  async createSelfTest(payload: { api_key_id: number; group_id?: number; model: string; reasoning_effort: string; max_tokens: number; prompt?: string }): Promise<PelicanSelfTest> {
    const { data } = await apiClient.post('/pelican/self-tests', payload)
    return data
  },
  async deleteSelfTest(id: number): Promise<void> {
    await apiClient.delete(`/pelican/self-tests/${id}`)
  }
}

import apiClient from './client'

export interface Integration {
  id: number
  user_id: number
  name: string
  type: string
  endpoint: string
  api_key?: string
  status: string
  description: string
  created_at: string
  updated_at: string
}

export interface CreateIntegrationRequest {
  name: string
  type: string
  endpoint: string
  api_key?: string
  description?: string
}

export interface UpdateIntegrationRequest {
  name?: string
  type?: string
  endpoint?: string
  api_key?: string
  status?: string
  description?: string
}

export interface Stats {
  total_integrations: number
  active_integrations: number
  error_integrations: number
  total_requests: number
}

export async function getIntegrations(): Promise<Integration[]> {
  const response = await apiClient.get<Integration[]>('/integrations')
  return response.data
}

export async function getIntegration(id: number): Promise<Integration> {
  const response = await apiClient.get<Integration>(`/integrations/${id}`)
  return response.data
}

export async function createIntegration(data: CreateIntegrationRequest): Promise<Integration> {
  const response = await apiClient.post<Integration>('/integrations', data)
  return response.data
}

export async function updateIntegration(id: number, data: UpdateIntegrationRequest): Promise<Integration> {
  const response = await apiClient.put<Integration>(`/integrations/${id}`, data)
  return response.data
}

export async function deleteIntegration(id: number): Promise<void> {
  await apiClient.delete(`/integrations/${id}`)
}

export async function getStats(): Promise<Stats> {
  const response = await apiClient.get<Stats>('/stats')
  return response.data
}

export interface TestResult {
  success: boolean
  status_code?: number
  duration_ms: number
  body?: string
  error?: string
}

export async function testIntegration(id: number): Promise<TestResult> {
  const response = await apiClient.post<TestResult>(`/integrations/${id}/test`)
  return response.data
}

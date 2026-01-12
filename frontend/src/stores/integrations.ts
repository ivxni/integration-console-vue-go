import { defineStore } from 'pinia'
import { ref } from 'vue'
import * as integrationsApi from '@/api/integrations'
import type { Integration, Stats, CreateIntegrationRequest, UpdateIntegrationRequest } from '@/api/integrations'

export const useIntegrationsStore = defineStore('integrations', () => {
  const integrations = ref<Integration[]>([])
  const stats = ref<Stats | null>(null)
  const loading = ref(false)
  const error = ref<string | null>(null)

  async function fetchIntegrations() {
    loading.value = true
    error.value = null
    try {
      integrations.value = await integrationsApi.getIntegrations()
    } catch (e) {
      error.value = 'Failed to load integrations'
      console.error(e)
    } finally {
      loading.value = false
    }
  }

  async function fetchStats() {
    try {
      stats.value = await integrationsApi.getStats()
    } catch (e) {
      console.error('Failed to load stats:', e)
    }
  }

  async function createIntegration(data: CreateIntegrationRequest) {
    const newIntegration = await integrationsApi.createIntegration(data)
    integrations.value.unshift(newIntegration)
    return newIntegration
  }

  async function updateIntegration(id: number, data: UpdateIntegrationRequest) {
    const updated = await integrationsApi.updateIntegration(id, data)
    const index = integrations.value.findIndex(i => i.id === id)
    if (index !== -1) {
      integrations.value[index] = updated
    }
    return updated
  }

  async function deleteIntegration(id: number) {
    await integrationsApi.deleteIntegration(id)
    integrations.value = integrations.value.filter(i => i.id !== id)
  }

  return {
    integrations,
    stats,
    loading,
    error,
    fetchIntegrations,
    fetchStats,
    createIntegration,
    updateIntegration,
    deleteIntegration
  }
})

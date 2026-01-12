<script setup lang="ts">
import { onMounted } from 'vue'
import AppLayout from '@/components/AppLayout.vue'
import { useIntegrationsStore } from '@/stores/integrations'

const store = useIntegrationsStore()

onMounted(() => {
  store.fetchStats()
  store.fetchIntegrations()
})

const statCards = [
  { key: 'total_integrations', label: 'Total Integrations', color: 'bg-blue-500' },
  { key: 'active_integrations', label: 'Active', color: 'bg-green-500' },
  { key: 'error_integrations', label: 'Errors', color: 'bg-red-500' },
  { key: 'total_requests', label: 'Total Requests', color: 'bg-purple-500' }
]

function getStatValue(key: string): number {
  if (!store.stats) return 0
  return (store.stats as any)[key] || 0
}

function formatDate(dateString: string): string {
  return new Date(dateString).toLocaleDateString('en-US', {
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit'
  })
}
</script>

<template>
  <AppLayout>
    <div class="p-8">
      <!-- page header -->
      <div class="mb-8">
        <h1 class="text-2xl font-bold text-white">Dashboard</h1>
        <p class="text-slate-400 mt-1">Overview of your integrations</p>
      </div>

      <!-- stats grid -->
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
        <div
          v-for="stat in statCards"
          :key="stat.key"
          class="bg-slate-800 rounded-xl p-6 border border-slate-700"
        >
          <div class="flex items-center gap-4">
            <div :class="[stat.color, 'w-12 h-12 rounded-lg flex items-center justify-center']">
              <svg class="w-6 h-6 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path v-if="stat.key === 'total_integrations'" stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2H6a2 2 0 01-2-2V6zM14 6a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2h-2a2 2 0 01-2-2V6zM4 16a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2H6a2 2 0 01-2-2v-2zM14 16a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2h-2a2 2 0 01-2-2v-2z" />
                <path v-else-if="stat.key === 'active_integrations'" stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" />
                <path v-else-if="stat.key === 'error_integrations'" stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
                <path v-else stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 10V3L4 14h7v7l9-11h-7z" />
              </svg>
            </div>
            <div>
              <p class="text-slate-400 text-sm">{{ stat.label }}</p>
              <p class="text-2xl font-bold text-white">{{ getStatValue(stat.key) }}</p>
            </div>
          </div>
        </div>
      </div>

      <!-- recent integrations -->
      <div class="bg-slate-800 rounded-xl border border-slate-700">
        <div class="p-6 border-b border-slate-700">
          <h2 class="text-lg font-semibold text-white">Recent Integrations</h2>
        </div>
        
        <div v-if="store.loading" class="p-8 text-center">
          <p class="text-slate-400">Loading...</p>
        </div>

        <div v-else-if="store.integrations.length === 0" class="p-8 text-center">
          <p class="text-slate-400">No integrations yet. Create your first one!</p>
          <router-link
            to="/integrations"
            class="inline-block mt-4 px-4 py-2 bg-primary-600 hover:bg-primary-700 text-white rounded-lg transition"
          >
            Add Integration
          </router-link>
        </div>

        <div v-else class="divide-y divide-slate-700">
          <div
            v-for="integration in store.integrations.slice(0, 5)"
            :key="integration.id"
            class="p-4 flex items-center justify-between hover:bg-slate-700/50 transition"
          >
            <div class="flex items-center gap-4">
              <div class="w-10 h-10 bg-slate-700 rounded-lg flex items-center justify-center">
                <span class="text-primary-400 font-medium">{{ integration.name.charAt(0).toUpperCase() }}</span>
              </div>
              <div>
                <p class="text-white font-medium">{{ integration.name }}</p>
                <p class="text-slate-400 text-sm">{{ integration.type }} - {{ integration.endpoint }}</p>
              </div>
            </div>
            <div class="flex items-center gap-4">
              <span
                :class="[
                  'px-2 py-1 rounded text-xs font-medium',
                  integration.status === 'active' ? 'bg-green-500/20 text-green-400' :
                  integration.status === 'error' ? 'bg-red-500/20 text-red-400' :
                  'bg-slate-500/20 text-slate-400'
                ]"
              >
                {{ integration.status }}
              </span>
              <span class="text-slate-500 text-sm">{{ formatDate(integration.created_at) }}</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  </AppLayout>
</template>

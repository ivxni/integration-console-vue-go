<script setup lang="ts">
import { ref } from 'vue'
import AppLayout from '@/components/AppLayout.vue'
import apiClient from '@/api/client'

const method = ref('GET')
const endpoint = ref('/api/stats')
const requestBody = ref('')
const response = ref<any>(null)
const loading = ref(false)
const responseTime = ref<number | null>(null)
const error = ref('')

const methods = ['GET', 'POST', 'PUT', 'DELETE']

const presetEndpoints = [
  { method: 'GET', endpoint: '/api/stats', body: '' },
  { method: 'GET', endpoint: '/api/integrations', body: '' },
  { method: 'POST', endpoint: '/api/integrations', body: JSON.stringify({ name: 'Test API', type: 'webhook', endpoint: 'https://example.com/hook' }, null, 2) }
]

function loadPreset(preset: typeof presetEndpoints[0]) {
  method.value = preset.method
  endpoint.value = preset.endpoint
  requestBody.value = preset.body
  response.value = null
  error.value = ''
}

async function sendRequest() {
  loading.value = true
  response.value = null
  error.value = ''
  responseTime.value = null

  const startTime = performance.now()

  try {
    // strip /api prefix
    const path = endpoint.value.startsWith('/api') ? endpoint.value.slice(4) : endpoint.value

    let result
    const config = {
      validateStatus: () => true
    }

    switch (method.value) {
      case 'GET':
        result = await apiClient.get(path, config)
        break
      case 'POST':
        result = await apiClient.post(path, requestBody.value ? JSON.parse(requestBody.value) : {}, config)
        break
      case 'PUT':
        result = await apiClient.put(path, requestBody.value ? JSON.parse(requestBody.value) : {}, config)
        break
      case 'DELETE':
        result = await apiClient.delete(path, config)
        break
    }

    responseTime.value = Math.round(performance.now() - startTime)
    response.value = {
      status: result?.status,
      statusText: result?.statusText,
      data: result?.data,
      headers: result?.headers
    }
  } catch (e: any) {
    responseTime.value = Math.round(performance.now() - startTime)
    error.value = e.message || 'Request failed'
  } finally {
    loading.value = false
  }
}

function formatJson(obj: any): string {
  try {
    return JSON.stringify(obj, null, 2)
  } catch {
    return String(obj)
  }
}

function getStatusColor(status: number): string {
  if (status >= 200 && status < 300) return 'text-green-400'
  if (status >= 400 && status < 500) return 'text-yellow-400'
  return 'text-red-400'
}
</script>

<template>
  <AppLayout>
    <div class="p-8">
      <!-- page header -->
      <div class="mb-8">
        <h1 class="text-2xl font-bold text-white">API Console</h1>
        <p class="text-slate-400 mt-1">Test API endpoints directly</p>
      </div>

      <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
        <!-- request panel -->
        <div class="bg-slate-800 rounded-xl border border-slate-700">
          <div class="p-4 border-b border-slate-700">
            <h2 class="font-semibold text-white">Request</h2>
          </div>

          <div class="p-4 space-y-4">
            <!-- quick presets -->
            <div>
              <label class="block text-sm font-medium text-slate-400 mb-2">Quick Presets</label>
              <div class="flex flex-wrap gap-2">
                <button
                  v-for="(preset, i) in presetEndpoints"
                  :key="i"
                  @click="loadPreset(preset)"
                  class="px-3 py-1 bg-slate-700 hover:bg-slate-600 text-slate-300 text-sm rounded transition"
                >
                  {{ preset.method }} {{ preset.endpoint }}
                </button>
              </div>
            </div>

            <!-- method and url -->
            <div class="flex gap-2">
              <select
                v-model="method"
                class="px-3 py-2 bg-slate-700 border border-slate-600 rounded-lg text-white focus:outline-none focus:ring-2 focus:ring-primary-500"
              >
                <option v-for="m in methods" :key="m" :value="m">{{ m }}</option>
              </select>
              <input
                v-model="endpoint"
                type="text"
                placeholder="/api/endpoint"
                class="flex-1 px-4 py-2 bg-slate-700 border border-slate-600 rounded-lg text-white placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-primary-500"
              />
            </div>

            <!-- request body -->
            <div v-if="method === 'POST' || method === 'PUT'">
              <label class="block text-sm font-medium text-slate-400 mb-2">Request Body (JSON)</label>
              <textarea
                v-model="requestBody"
                rows="6"
                placeholder='{ "key": "value" }'
                class="w-full px-4 py-3 bg-slate-700 border border-slate-600 rounded-lg text-white placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-primary-500 font-mono text-sm resize-none"
              ></textarea>
            </div>

            <!-- send button -->
            <button
              @click="sendRequest"
              :disabled="loading"
              class="w-full py-3 bg-primary-600 hover:bg-primary-700 disabled:bg-primary-800 text-white font-medium rounded-lg transition flex items-center justify-center gap-2"
            >
              <svg v-if="loading" class="w-5 h-5 animate-spin" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
              </svg>
              {{ loading ? 'Sending...' : 'Send Request' }}
            </button>
          </div>
        </div>

        <!-- response panel -->
        <div class="bg-slate-800 rounded-xl border border-slate-700">
          <div class="p-4 border-b border-slate-700 flex items-center justify-between">
            <h2 class="font-semibold text-white">Response</h2>
            <span v-if="responseTime !== null" class="text-slate-400 text-sm">
              {{ responseTime }}ms
            </span>
          </div>

          <div class="p-4">
            <!-- empty state -->
            <div v-if="!response && !error" class="text-center py-12">
              <p class="text-slate-500">Send a request to see the response</p>
            </div>

            <!-- error state -->
            <div v-else-if="error" class="bg-red-500/10 border border-red-500/50 rounded-lg p-4">
              <p class="text-red-400">{{ error }}</p>
            </div>

            <!-- response -->
            <div v-else-if="response" class="space-y-4">
              <!-- status -->
              <div class="flex items-center gap-3">
                <span :class="['text-lg font-bold', getStatusColor(response.status)]">
                  {{ response.status }}
                </span>
                <span class="text-slate-400">{{ response.statusText }}</span>
              </div>

              <!-- response body -->
              <div>
                <label class="block text-sm font-medium text-slate-400 mb-2">Body</label>
                <pre class="bg-slate-900 rounded-lg p-4 overflow-auto max-h-96 text-sm text-slate-300 font-mono">{{ formatJson(response.data) }}</pre>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </AppLayout>
</template>

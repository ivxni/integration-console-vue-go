<script setup lang="ts">
import { ref, onMounted } from 'vue'
import AppLayout from '@/components/AppLayout.vue'
import { useIntegrationsStore } from '@/stores/integrations'
import { testIntegration } from '@/api/integrations'
import type { CreateIntegrationRequest, UpdateIntegrationRequest, TestResult } from '@/api/integrations'

const store = useIntegrationsStore()

const showModal = ref(false)
const editingId = ref<number | null>(null)
const formError = ref('')

const form = ref<CreateIntegrationRequest>({
  name: '',
  type: 'webhook',
  endpoint: '',
  api_key: '',
  description: ''
})

const integrationTypes = [
  { value: 'webhook', label: 'Webhook' },
  { value: 'api_key', label: 'API Key' },
  { value: 'oauth', label: 'OAuth' }
]

const testingId = ref<number | null>(null)
const testResult = ref<TestResult | null>(null)
const showTestModal = ref(false)

onMounted(() => {
  store.fetchIntegrations()
})

function openCreateModal() {
  editingId.value = null
  form.value = { name: '', type: 'webhook', endpoint: '', api_key: '', description: '' }
  formError.value = ''
  showModal.value = true
}

function openEditModal(integration: any) {
  editingId.value = integration.id
  form.value = {
    name: integration.name,
    type: integration.type,
    endpoint: integration.endpoint,
    api_key: integration.api_key || '',
    description: integration.description || ''
  }
  formError.value = ''
  showModal.value = true
}

async function handleSubmit() {
  if (!form.value.name || !form.value.endpoint) {
    formError.value = 'Name and endpoint are required'
    return
  }

  try {
    if (editingId.value) {
      await store.updateIntegration(editingId.value, form.value as UpdateIntegrationRequest)
    } else {
      await store.createIntegration(form.value)
    }
    showModal.value = false
    store.fetchStats()
  } catch (e: any) {
    formError.value = e.response?.data?.error || 'Operation failed'
  }
}

async function handleDelete(id: number) {
  if (confirm('Are you sure you want to delete this integration?')) {
    await store.deleteIntegration(id)
    store.fetchStats()
  }
}

async function toggleStatus(integration: any) {
  const newStatus = integration.status === 'active' ? 'inactive' : 'active'
  await store.updateIntegration(integration.id, { status: newStatus })
}

async function handleTest(id: number) {
  testingId.value = id
  testResult.value = null
  showTestModal.value = true
  
  try {
    testResult.value = await testIntegration(id)
  } catch (e: any) {
    testResult.value = {
      success: false,
      duration_ms: 0,
      error: e.response?.data?.error || 'Test failed'
    }
  } finally {
    testingId.value = null
  }
}
</script>

<template>
  <AppLayout>
    <div class="p-8">
      <!-- page header -->
      <div class="flex items-center justify-between mb-8">
        <div>
          <h1 class="text-2xl font-bold text-white">Integrations</h1>
          <p class="text-slate-400 mt-1">Manage your API connections</p>
        </div>
        <button
          @click="openCreateModal"
          class="px-4 py-2 bg-primary-600 hover:bg-primary-700 text-white rounded-lg transition flex items-center gap-2"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
          </svg>
          Add Integration
        </button>
      </div>

      <!-- loading state -->
      <div v-if="store.loading" class="text-center py-12">
        <p class="text-slate-400">Loading integrations...</p>
      </div>

      <!-- empty state -->
      <div v-else-if="store.integrations.length === 0" class="text-center py-12">
        <div class="w-16 h-16 bg-slate-800 rounded-full flex items-center justify-center mx-auto mb-4">
          <svg class="w-8 h-8 text-slate-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6a2 2 0 012-2h2a2 2 0 012 2v2a2 2 0 01-2 2H6a2 2 0 01-2-2V6z" />
          </svg>
        </div>
        <p class="text-slate-400 mb-4">No integrations configured</p>
        <button
          @click="openCreateModal"
          class="px-4 py-2 bg-primary-600 hover:bg-primary-700 text-white rounded-lg transition"
        >
          Create your first integration
        </button>
      </div>

      <!-- integrations list -->
      <div v-else class="grid gap-4">
        <div
          v-for="integration in store.integrations"
          :key="integration.id"
          class="bg-slate-800 rounded-xl border border-slate-700 p-6"
        >
          <div class="flex items-start justify-between">
            <div class="flex items-start gap-4">
              <div class="w-12 h-12 bg-slate-700 rounded-lg flex items-center justify-center">
                <span class="text-primary-400 text-lg font-bold">{{ integration.name.charAt(0).toUpperCase() }}</span>
              </div>
              <div>
                <h3 class="text-lg font-semibold text-white">{{ integration.name }}</h3>
                <p class="text-slate-400 text-sm mt-1">{{ integration.endpoint }}</p>
                <div class="flex items-center gap-3 mt-2">
                  <span class="px-2 py-1 bg-slate-700 text-slate-300 rounded text-xs">{{ integration.type }}</span>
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
                </div>
                <p v-if="integration.description" class="text-slate-500 text-sm mt-3">{{ integration.description }}</p>
              </div>
            </div>

            <!-- actions -->
            <div class="flex items-center gap-2">
              <button
                @click="handleTest(integration.id)"
                class="p-2 text-slate-400 hover:text-green-400 hover:bg-slate-700 rounded-lg transition"
                title="Test Connection"
              >
                <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M14.752 11.168l-3.197-2.132A1 1 0 0010 9.87v4.263a1 1 0 001.555.832l3.197-2.132a1 1 0 000-1.664z" />
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                </svg>
              </button>
              <button
                @click="toggleStatus(integration)"
                class="p-2 text-slate-400 hover:text-white hover:bg-slate-700 rounded-lg transition"
                :title="integration.status === 'active' ? 'Deactivate' : 'Activate'"
              >
                <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5.636 18.364a9 9 0 010-12.728m12.728 0a9 9 0 010 12.728m-9.9-2.829a5 5 0 010-7.07m7.072 0a5 5 0 010 7.07M13 12a1 1 0 11-2 0 1 1 0 012 0z" />
                </svg>
              </button>
              <button
                @click="openEditModal(integration)"
                class="p-2 text-slate-400 hover:text-white hover:bg-slate-700 rounded-lg transition"
                title="Edit"
              >
                <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" />
                </svg>
              </button>
              <button
                @click="handleDelete(integration.id)"
                class="p-2 text-slate-400 hover:text-red-400 hover:bg-slate-700 rounded-lg transition"
                title="Delete"
              >
                <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
                </svg>
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- create/edit modal -->
      <Teleport to="body">
        <div v-if="showModal" class="fixed inset-0 bg-black/50 flex items-center justify-center p-4 z-50">
          <div class="bg-slate-800 rounded-xl border border-slate-700 w-full max-w-lg">
            <div class="p-6 border-b border-slate-700">
              <h2 class="text-xl font-semibold text-white">
                {{ editingId ? 'Edit Integration' : 'New Integration' }}
              </h2>
            </div>

            <form @submit.prevent="handleSubmit" class="p-6 space-y-4">
              <div>
                <label class="block text-sm font-medium text-slate-300 mb-2">Name</label>
                <input
                  v-model="form.name"
                  type="text"
                  placeholder="My API Integration"
                  class="w-full px-4 py-3 bg-slate-700 border border-slate-600 rounded-lg text-white placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-primary-500"
                />
              </div>

              <div>
                <label class="block text-sm font-medium text-slate-300 mb-2">Type</label>
                <select
                  v-model="form.type"
                  class="w-full px-4 py-3 bg-slate-700 border border-slate-600 rounded-lg text-white focus:outline-none focus:ring-2 focus:ring-primary-500"
                >
                  <option v-for="type in integrationTypes" :key="type.value" :value="type.value">
                    {{ type.label }}
                  </option>
                </select>
              </div>

              <div>
                <label class="block text-sm font-medium text-slate-300 mb-2">Endpoint URL</label>
                <input
                  v-model="form.endpoint"
                  type="text"
                  placeholder="https://api.example.com/webhook"
                  class="w-full px-4 py-3 bg-slate-700 border border-slate-600 rounded-lg text-white placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-primary-500"
                />
              </div>

              <div>
                <label class="block text-sm font-medium text-slate-300 mb-2">API Key (optional)</label>
                <input
                  v-model="form.api_key"
                  type="text"
                  placeholder="sk-..."
                  class="w-full px-4 py-3 bg-slate-700 border border-slate-600 rounded-lg text-white placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-primary-500"
                />
              </div>

              <div>
                <label class="block text-sm font-medium text-slate-300 mb-2">Description (optional)</label>
                <textarea
                  v-model="form.description"
                  rows="3"
                  placeholder="What does this integration do?"
                  class="w-full px-4 py-3 bg-slate-700 border border-slate-600 rounded-lg text-white placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-primary-500 resize-none"
                ></textarea>
              </div>

              <div v-if="formError" class="bg-red-500/10 border border-red-500/50 rounded-lg p-3">
                <p class="text-red-400 text-sm">{{ formError }}</p>
              </div>

              <div class="flex gap-3 pt-4">
                <button
                  type="button"
                  @click="showModal = false"
                  class="flex-1 px-4 py-3 bg-slate-700 hover:bg-slate-600 text-white rounded-lg transition"
                >
                  Cancel
                </button>
                <button
                  type="submit"
                  class="flex-1 px-4 py-3 bg-primary-600 hover:bg-primary-700 text-white rounded-lg transition"
                >
                  {{ editingId ? 'Update' : 'Create' }}
                </button>
              </div>
            </form>
          </div>
        </div>
      </Teleport>

      <!-- test result modal -->
      <Teleport to="body">
        <div v-if="showTestModal" class="fixed inset-0 bg-black/50 flex items-center justify-center p-4 z-50">
          <div class="bg-slate-800 rounded-xl border border-slate-700 w-full max-w-2xl max-h-[80vh] flex flex-col">
            <div class="p-6 border-b border-slate-700 flex items-center justify-between">
              <h2 class="text-xl font-semibold text-white">Connection Test</h2>
              <button
                @click="showTestModal = false"
                class="text-slate-400 hover:text-white transition"
              >
                <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
                </svg>
              </button>
            </div>

            <div class="p-6 overflow-auto">
              <!-- loading -->
              <div v-if="testingId !== null" class="text-center py-8">
                <svg class="w-8 h-8 animate-spin text-primary-500 mx-auto mb-4" fill="none" viewBox="0 0 24 24">
                  <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
                  <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                </svg>
                <p class="text-slate-400">Testing connection...</p>
              </div>

              <!-- result -->
              <div v-else-if="testResult" class="space-y-4">
                <!-- status -->
                <div class="flex items-center gap-3">
                  <div
                    :class="[
                      'w-10 h-10 rounded-full flex items-center justify-center',
                      testResult.success ? 'bg-green-500/20' : 'bg-red-500/20'
                    ]"
                  >
                    <svg v-if="testResult.success" class="w-6 h-6 text-green-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" />
                    </svg>
                    <svg v-else class="w-6 h-6 text-red-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
                    </svg>
                  </div>
                  <div>
                    <p :class="testResult.success ? 'text-green-400' : 'text-red-400'" class="font-semibold">
                      {{ testResult.success ? 'Connection Successful' : 'Connection Failed' }}
                    </p>
                    <p class="text-slate-400 text-sm">
                      <span v-if="testResult.status_code">Status: {{ testResult.status_code }} | </span>
                      Duration: {{ testResult.duration_ms }}ms
                    </p>
                  </div>
                </div>

                <!-- error -->
                <div v-if="testResult.error" class="bg-red-500/10 border border-red-500/50 rounded-lg p-4">
                  <p class="text-red-400 text-sm">{{ testResult.error }}</p>
                </div>

                <!-- response body -->
                <div v-if="testResult.body">
                  <label class="block text-sm font-medium text-slate-400 mb-2">Response Body</label>
                  <pre class="bg-slate-900 rounded-lg p-4 overflow-auto max-h-64 text-sm text-slate-300 font-mono whitespace-pre-wrap">{{ testResult.body }}</pre>
                </div>
              </div>
            </div>

            <div class="p-6 border-t border-slate-700">
              <button
                @click="showTestModal = false"
                class="w-full px-4 py-3 bg-slate-700 hover:bg-slate-600 text-white rounded-lg transition"
              >
                Close
              </button>
            </div>
          </div>
        </div>
      </Teleport>
    </div>
  </AppLayout>
</template>

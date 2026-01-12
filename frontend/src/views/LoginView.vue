<script setup lang="ts">
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const authStore = useAuthStore()

const isRegister = ref(false)
const email = ref('')
const password = ref('')
const loading = ref(false)
const error = ref('')

const buttonText = computed(() => {
  if (loading.value) return 'Loading...'
  return isRegister.value ? 'Create Account' : 'Sign In'
})

async function handleSubmit() {
  if (!email.value || !password.value) {
    error.value = 'Please fill in all fields'
    return
  }

  loading.value = true
  error.value = ''

  try {
    if (isRegister.value) {
      await authStore.register(email.value, password.value)
    } else {
      await authStore.login(email.value, password.value)
    }
    router.push('/')
  } catch (e: any) {
    error.value = e.response?.data?.error || 'Authentication failed'
  } finally {
    loading.value = false
  }
}

function toggleMode() {
  isRegister.value = !isRegister.value
  error.value = ''
}
</script>

<template>
  <div class="min-h-screen bg-slate-900 flex items-center justify-center p-4">
    <div class="w-full max-w-md">
      <!-- header -->
      <div class="text-center mb-8">
        <h1 class="text-3xl font-bold text-white mb-2">Integration Console</h1>
        <p class="text-slate-400">Manage your API integrations</p>
      </div>

      <!-- form card -->
      <div class="bg-slate-800 rounded-xl shadow-2xl p-8 border border-slate-700">
        <h2 class="text-xl font-semibold text-white mb-6">
          {{ isRegister ? 'Create Account' : 'Welcome Back' }}
        </h2>

        <form @submit.prevent="handleSubmit" class="space-y-5">
          <div>
            <label for="email" class="block text-sm font-medium text-slate-300 mb-2">
              Email
            </label>
            <input
              id="email"
              v-model="email"
              type="email"
              placeholder="you@example.com"
              class="w-full px-4 py-3 bg-slate-700 border border-slate-600 rounded-lg text-white placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-transparent transition"
            />
          </div>

          <div>
            <label for="password" class="block text-sm font-medium text-slate-300 mb-2">
              Password
            </label>
            <input
              id="password"
              v-model="password"
              type="password"
              placeholder="Enter your password"
              class="w-full px-4 py-3 bg-slate-700 border border-slate-600 rounded-lg text-white placeholder-slate-400 focus:outline-none focus:ring-2 focus:ring-primary-500 focus:border-transparent transition"
            />
          </div>

          <!-- error message -->
          <div v-if="error" class="bg-red-500/10 border border-red-500/50 rounded-lg p-3">
            <p class="text-red-400 text-sm">{{ error }}</p>
          </div>

          <button
            type="submit"
            :disabled="loading"
            class="w-full py-3 px-4 bg-primary-600 hover:bg-primary-700 disabled:bg-primary-800 disabled:cursor-not-allowed text-white font-medium rounded-lg transition duration-200"
          >
            {{ buttonText }}
          </button>
        </form>

        <!-- toggle register/login -->
        <div class="mt-6 text-center">
          <button
            @click="toggleMode"
            class="text-slate-400 hover:text-white text-sm transition"
          >
            {{ isRegister ? 'Already have an account? Sign in' : "Don't have an account? Register" }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

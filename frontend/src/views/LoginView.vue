<script setup>
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../store/authStore'

const auth = useAuthStore()
const router = useRouter()

const username = ref('')
const password = ref('')

const canSubmit = computed(() => username.value.trim() && password.value.trim() && !auth.loading)

async function handleSubmit() {
  if (!canSubmit.value) return
  try {
    await auth.login(username.value, password.value)
    router.push('/todos')
  } catch {
    // error 已经在 store 中处理
  }
}
</script>

<template>
  <section class="card">
    <div class="card-header">
      <h2 class="card-title">登录</h2>
      <span class="pill">已有账号？在此登录</span>
    </div>

    <div style="display: flex; flex-direction: column; gap: 10px">
      <input
        v-model="username"
        class="todo-input"
        type="text"
        autocomplete="username"
        placeholder="用户名"
        @keyup.enter="handleSubmit"
      />
      <input
        v-model="password"
        class="todo-input"
        type="password"
        autocomplete="current-password"
        placeholder="密码"
        @keyup.enter="handleSubmit"
      />
      <button class="btn btn-primary" :disabled="!canSubmit" @click="handleSubmit">
        登录
      </button>
      <div v-if="auth.error" style="font-size: 12px; color: #f97316">
        {{ auth.error }}
      </div>
      <div style="font-size: 12px; color: #9ca3af">
        还没有账号？
        <RouterLink to="/register" style="text-decoration: underline">去注册</RouterLink>
      </div>
    </div>
  </section>
</template>


<script setup>
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../store/authStore'

const auth = useAuthStore()
const router = useRouter()

const username = ref('')
const password = ref('')
const password2 = ref('')

const canSubmit = computed(() => {
  return (
    username.value.trim().length >= 3 &&
    password.value.trim().length >= 6 &&
    password.value === password2.value &&
    !auth.loading
  )
})

async function handleSubmit() {
  if (!canSubmit.value) return
  try {
    await auth.register(username.value, password.value)
    router.push('/todos')
  } catch {
    // error 已经在 store 中处理
  }
}
</script>

<template>
  <section class="card">
    <div class="card-header">
      <h2 class="card-title">注册</h2>
      <span class="pill">新用户注册</span>
    </div>

    <div style="display: flex; flex-direction: column; gap: 10px">
      <input
        v-model="username"
        class="todo-input"
        type="text"
        autocomplete="username"
        placeholder="用户名（至少 3 个字符）"
        @keyup.enter="handleSubmit"
      />
      <input
        v-model="password"
        class="todo-input"
        type="password"
        autocomplete="new-password"
        placeholder="密码（至少 6 位）"
        @keyup.enter="handleSubmit"
      />
      <input
        v-model="password2"
        class="todo-input"
        type="password"
        autocomplete="new-password"
        placeholder="重复密码"
        @keyup.enter="handleSubmit"
      />
      <button class="btn btn-primary" :disabled="!canSubmit" @click="handleSubmit">
        注册并登录
      </button>
      <div v-if="auth.error" style="font-size: 12px; color: #f97316">
        {{ auth.error }}
      </div>
      <div style="font-size: 12px; color: #9ca3af">
        已有账号？
        <RouterLink to="/login" style="text-decoration: underline">去登录</RouterLink>
      </div>
    </div>
  </section>
</template>


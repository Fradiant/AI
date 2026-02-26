<script setup>
import { RouterView, useRoute, RouterLink, useRouter } from 'vue-router'
import { storeToRefs } from 'pinia'
import { useAuthStore } from './store/authStore'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const { isAuthenticated, user } = storeToRefs(auth)

function handleLogout() {
  auth.logout()
  router.push({ name: 'login' })
}
</script>

<template>
  <div class="app-shell">
    <header class="app-header">
      <div class="app-header-title">Vue + Go Todo Demo</div>
      <nav class="app-nav" style="justify-content: space-between; align-items: center">
        <div style="display: flex; gap: 12px">
          <RouterLink
            to="/"
            class="app-nav-link"
            :class="{ 'app-nav-link-active': route.name === 'home' }"
          >
            概览
          </RouterLink>
          <RouterLink
            to="/todos"
            class="app-nav-link"
            :class="{ 'app-nav-link-active': route.name === 'todos' }"
          >
            Todo 列表
          </RouterLink>
        </div>

        <div style="display: flex; gap: 8px; align-items: center; font-size: 13px">
          <template v-if="isAuthenticated">
            <span class="badge">
              已登录：<strong>{{ user?.username }}</strong>
            </span>
            <button class="btn-icon" @click="handleLogout">退出</button>
          </template>
          <template v-else>
            <RouterLink
              to="/login"
              class="app-nav-link"
              :class="{ 'app-nav-link-active': route.name === 'login' }"
            >
              登录
            </RouterLink>
            <RouterLink
              to="/register"
              class="app-nav-link"
              :class="{ 'app-nav-link-active': route.name === 'register' }"
            >
              注册
            </RouterLink>
          </template>
        </div>
      </nav>
    </header>

    <main class="app-main">
      <RouterView />
    </main>
  </div>
</template>


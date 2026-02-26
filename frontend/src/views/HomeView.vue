<script setup>
import { onMounted, ref } from 'vue'

const backendStatus = ref('checking...')
const backendError = ref(null)

onMounted(async () => {
  try {
    const res = await fetch('/api/health')
    const data = await res.json()
    if (!res.ok || data.code !== 0) {
      throw new Error(data.message || 'Health check failed')
    }
    backendStatus.value = data.data?.status || 'unknown'
  } catch (e) {
    backendStatus.value = 'error'
    backendError.value = e.message || String(e)
  }
})
</script>

<template>
  <section class="card">
    <div class="card-header">
      <h2 class="card-title">项目概览</h2>
      <span class="pill">Vue3 + Vite + Go (Gin)</span>
    </div>

    <p style="font-size: 14px; color: #9ca3af; margin-bottom: 16px">
      这是一个从零搭建的前后端分离示例：前端使用 Vue3 + Vite，后端使用 Go + Gin，演示 Todo
      列表的完整 CRUD。
    </p>

    <div class="status-row">
      <div>
        <span class="status-dot" />
        后端健康状态：
        <strong>{{ backendStatus }}</strong>
        <span v-if="backendError" style="color: #f97316; margin-left: 8px">
          {{ backendError }}
        </span>
      </div>
      <div>前端端口：<code>5173</code>，后端端口：<code>8080</code></div>
    </div>
  </section>
</template>


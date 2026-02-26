<script setup>
import { onMounted, ref, computed } from 'vue'
import { useTodoStore } from '../store/todoStore'

const store = useTodoStore()
const newTitle = ref('')
const newPlannedEnd = ref(null)

onMounted(() => {
  store.fetchTodos()
})

const canSubmit = computed(() => newTitle.value.trim().length > 0 && !store.loading)

function toISO(input) {
  if (!input) return null
  const d = input instanceof Date ? input : new Date(input)
  if (Number.isNaN(d.getTime())) return null
  return d.toISOString()
}

function formatDisplayDate(isoStr) {
  if (!isoStr) return ''
  const d = new Date(isoStr)
  if (Number.isNaN(d.getTime())) return isoStr
  return d.toLocaleString()
}

const handleSubmit = async () => {
  if (!canSubmit.value) return
  const title = newTitle.value.trim()
  const plannedISO = toISO(newPlannedEnd.value)
  newTitle.value = ''
  newPlannedEnd.value = null
  await store.addTodo(title, plannedISO)
}
</script>

<template>
  <section class="card">
    <div class="card-header">
      <h2 class="card-title">Todo 列表</h2>
      <span class="pill">
        {{ store.completedCount }} 已完成 · {{ store.pendingCount }} 未完成
      </span>
    </div>

    <div class="todo-input-row" style="flex-wrap: wrap; row-gap: 8px">
      <input
        v-model="newTitle"
        class="todo-input"
        type="text"
        placeholder="输入要添加的任务，例如：实现用户登录接口"
        @keyup.enter="handleSubmit"
      />
      <el-date-picker
        v-model="newPlannedEnd"
        type="datetime"
        placeholder="选择计划结束时间"
        format="YYYY-MM-DD HH:mm"
        style="max-width: 230px"
      />
      <button class="btn btn-primary" :disabled="!canSubmit" @click="handleSubmit">
        + 添加
      </button>
    </div>

    <ul class="todo-list">
      <li v-if="store.loading" class="empty-state">加载中...</li>
      <li v-else-if="store.items.length === 0" class="empty-state">
        还没有任何 Todo，先添加一条吧。
      </li>
      <li v-else v-for="todo in store.items" :key="todo.id" class="todo-item">
        <div class="todo-left">
          <input
            type="checkbox"
            :checked="todo.completed"
            @change="store.toggleCompleted(todo)"
          />
          <div>
            <div class="todo-title" :class="{ completed: todo.completed }">
              {{ todo.title }}
            </div>
            <div class="todo-meta">
              <span class="badge" :class="todo.completed ? 'badge-green' : 'badge-amber'">
                {{ todo.completed ? '已完成' : '未完成' }}
              </span>
              <span v-if="todo.planned_end_at" style="margin-left: 8px">
                计划结束：{{ formatDisplayDate(todo.planned_end_at) }}
              </span>
              <span style="margin-left: 8px; opacity: 0.7">ID: {{ todo.id }}</span>
            </div>
          </div>
        </div>

        <button class="btn-icon" @click="store.removeTodo(todo.id)" aria-label="删除">
          ✕
        </button>
      </li>
    </ul>

    <div v-if="store.error" style="margin-top: 10px; font-size: 12px; color: #f97316">
      {{ store.error }}
    </div>
  </section>
</template>


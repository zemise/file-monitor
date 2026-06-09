<template>
  <div class="app">
    <header class="app-header">
      <h1>文件监控工具</h1>
    </header>
    <main class="app-main">
      <PathConfig
        :source-paths="config.sourcePaths"
        :dest-dir="config.destDir"
        @update:source-paths="config.sourcePaths = $event"
        @update:dest-dir="config.destDir = $event"
        @save="saveConfig"
      />
      <MonitorControl
        :running="status.running"
        :file-count="status.fileCount"
        :last-check-time="status.lastCheckTime"
        :last-copy-time="status.lastCopyTime"
        @start="startMonitor"
        @stop="stopMonitor"
      />
      <ActivityLog :logs="logs" />
    </main>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'
import PathConfig from './components/PathConfig.vue'
import MonitorControl from './components/MonitorControl.vue'
import ActivityLog from './components/ActivityLog.vue'

const API = '/api'

const config = ref({ sourcePaths: [], destDir: '' })
const status = ref({ running: false, fileCount: 0, lastCheckTime: null, lastCopyTime: null })
const logs = ref([])
let pollTimer = null

async function api(method, path, body) {
  const opts = { method, headers: { 'Content-Type': 'application/json' } }
  if (body) opts.body = JSON.stringify(body)
  const res = await fetch(API + path, opts)
  return res.json()
}

async function saveConfig() {
  await api('POST', '/config', {
    sourcePaths: config.value.sourcePaths,
    destDir: config.value.destDir,
  })
}

async function startMonitor() {
  const res = await api('POST', '/monitor/start')
  if (res.error) {
    addLocalLog(res.error, 'error')
    return
  }
  status.value.running = true
  addLocalLog('监控已启动', 'success')
}

async function stopMonitor() {
  await api('POST', '/monitor/stop')
  status.value.running = false
  addLocalLog('监控已停止', 'info')
}

function addLocalLog(message, type) {
  const time = new Date().toLocaleTimeString('zh-CN', { hour12: false })
  logs.value.push({ time, message, type })
  if (logs.value.length > 200) logs.value.shift()
}

async function pollStatus() {
  try {
    const [s, l] = await Promise.all([
      api('GET', '/status'),
      api('GET', '/logs'),
    ])
    status.value = s
    logs.value = l
  } catch {
    // server not ready yet
  }
}

onMounted(async () => {
  const cfg = await api('GET', '/config')
  config.value.sourcePaths = cfg.sourcePaths || []
  config.value.destDir = cfg.destDir || ''
  pollTimer = setInterval(pollStatus, 1500)
})

onUnmounted(() => {
  clearInterval(pollTimer)
})
</script>

<style>
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

body {
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
  background: #f0f2f5;
  color: #333;
}

.app {
  max-width: 800px;
  margin: 0 auto;
  padding: 24px 16px;
}

.app-header {
  text-align: center;
  margin-bottom: 24px;
}

.app-header h1 {
  font-size: 22px;
  font-weight: 600;
  color: #1a1a2e;
}

.app-main {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.card {
  background: #fff;
  border-radius: 10px;
  padding: 20px;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.08);
}
</style>

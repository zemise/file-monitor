<template>
  <div class="card">
    <h2 class="section-title">监控控制</h2>
    <div class="control-bar">
      <div class="status-row">
        <span class="status-dot" :class="{ active: running }"></span>
        <span class="status-text">{{ running ? '监控中' : '已停止' }}</span>
      </div>
      <button
        v-if="!running"
        class="btn btn-primary"
        @click="$emit('start')"
      >
        开始监控
      </button>
      <button
        v-else
        class="btn btn-danger"
        @click="$emit('stop')"
      >
        停止监控
      </button>
    </div>
    <div class="info-row">
      <div class="info-item">
        <span class="info-label">监控文件数</span>
	        <span class="info-value">{{ fileCount ?? '-' }}</span>
	      </div>
	      <div class="info-item">
	        <span class="info-label">上次检查</span>
        <span class="info-value">{{ lastCheckTime || '-' }}</span>
      </div>
      <div class="info-item">
        <span class="info-label">上次复制</span>
        <span class="info-value">{{ lastCopyTime || '-' }}</span>
      </div>
    </div>
  </div>
</template>

<script setup>
defineProps({
  running: Boolean,
  fileCount: Number,
  lastCheckTime: String,
  lastCopyTime: String,
})

defineEmits(['start', 'stop'])
</script>

<style scoped>
.section-title {
  font-size: 15px;
  font-weight: 600;
  margin-bottom: 14px;
  color: #444;
}

.control-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.status-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.status-dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  background: #ccc;
}

.status-dot.active {
  background: #52c41a;
  box-shadow: 0 0 6px rgba(82, 196, 26, 0.5);
}

.status-text {
  font-size: 14px;
  color: #555;
}

.btn {
  padding: 8px 24px;
  border-radius: 6px;
  font-size: 14px;
  cursor: pointer;
  border: none;
  transition: all 0.2s;
}

.btn-primary {
  background: #4a90d9;
  color: #fff;
}

.btn-primary:hover {
  background: #3a7bc8;
}

.btn-danger {
  background: #e74c3c;
  color: #fff;
}

.btn-danger:hover {
  background: #d63031;
}

.info-row {
  display: flex;
  gap: 32px;
}

.info-item {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.info-label {
  font-size: 12px;
  color: #999;
}

.info-value {
  font-size: 14px;
  color: #333;
  font-variant-numeric: tabular-nums;
}
</style>

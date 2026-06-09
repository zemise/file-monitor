<template>
  <div class="card">
    <h2 class="section-title">路径配置</h2>

    <!-- 目标文件夹 -->
    <div class="form-row">
      <label>目标文件夹 (B)</label>
      <div class="input-group">
        <input
          v-model="localDest"
          type="text"
          placeholder="选择或输入目标文件夹路径..."
          @input="$emit('update:destDir', $event.target.value)"
        />
        <button class="btn btn-outline" @click="selectFolder">浏览</button>
      </div>
    </div>

    <!-- 源文件列表 -->
    <div class="form-row">
      <label>源文件 (A) — {{ localSources.length }} 个文件</label>
      <ul class="file-list" v-if="localSources.length > 0">
        <li v-for="(path, i) in localSources" :key="i" class="file-item">
          <span class="file-index">{{ i + 1 }}</span>
          <span class="file-path">{{ path }}</span>
          <button class="btn-remove" @click="removeFile(i)" title="移除">×</button>
        </li>
      </ul>
      <div class="file-empty" v-else>尚未添加源文件</div>
      <div class="file-actions">
        <button class="btn btn-outline" @click="selectFile">添加文件</button>
        <button class="btn btn-outline" @click="selectFiles">批量添加</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, watch } from 'vue'

const props = defineProps({
  sourcePaths: { type: Array, default: () => [] },
  destDir: String,
})

const emit = defineEmits(['update:sourcePaths', 'update:destDir', 'save'])

const localSources = ref([...props.sourcePaths])
const localDest = ref(props.destDir || '')

watch(() => props.sourcePaths, (v) => {
  localSources.value = [...(v || [])]
})
watch(() => props.destDir, (v) => {
  localDest.value = v || ''
})

function emitPaths() {
  emit('update:sourcePaths', [...localSources.value])
}

function removeFile(i) {
  localSources.value.splice(i, 1)
  emitPaths()
  emit('save')
}

async function selectFile() {
  const res = await (await fetch('/api/select-file', { method: 'POST' })).json()
  if (res.path && !localSources.value.includes(res.path)) {
    localSources.value.push(res.path)
    emitPaths()
    emit('save')
  }
}

async function selectFiles() {
  const res = await (await fetch('/api/select-files', { method: 'POST' })).json()
  if (res.paths && res.paths.length > 0) {
    for (const p of res.paths) {
      if (!localSources.value.includes(p)) {
        localSources.value.push(p)
      }
    }
    emitPaths()
    emit('save')
  }
}

async function selectFolder() {
  const res = await (await fetch('/api/select-folder', { method: 'POST' })).json()
  if (res.path) {
    localDest.value = res.path
    emit('update:destDir', res.path)
    emit('save')
  }
}
</script>

<style scoped>
.section-title {
  font-size: 15px;
  font-weight: 600;
  margin-bottom: 14px;
  color: #444;
}

.form-row {
  margin-bottom: 12px;
}

.form-row:last-child {
  margin-bottom: 0;
}

label {
  display: block;
  font-size: 13px;
  color: #666;
  margin-bottom: 4px;
}

.input-group {
  display: flex;
  gap: 8px;
}

.input-group input {
  flex: 1;
  padding: 8px 12px;
  border: 1px solid #d9d9d9;
  border-radius: 6px;
  font-size: 13px;
  outline: none;
  transition: border-color 0.2s;
}

.input-group input:focus {
  border-color: #4a90d9;
}

/* File list */
.file-list {
  list-style: none;
  max-height: 180px;
  overflow-y: auto;
  margin-bottom: 8px;
  border: 1px solid #f0f0f0;
  border-radius: 6px;
}

.file-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 10px;
  border-bottom: 1px solid #f5f5f5;
  font-size: 13px;
}

.file-item:last-child {
  border-bottom: none;
}

.file-index {
  color: #999;
  font-size: 12px;
  min-width: 18px;
}

.file-path {
  flex: 1;
  color: #333;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.btn-remove {
  background: none;
  border: none;
  color: #ccc;
  font-size: 16px;
  cursor: pointer;
  padding: 0 4px;
  line-height: 1;
  transition: color 0.2s;
}

.btn-remove:hover {
  color: #e74c3c;
}

.file-empty {
  color: #aaa;
  font-size: 13px;
  padding: 12px 0;
  text-align: center;
  border: 1px dashed #e0e0e0;
  border-radius: 6px;
  margin-bottom: 8px;
}

.file-actions {
  display: flex;
  gap: 8px;
}

.btn {
  padding: 8px 16px;
  border-radius: 6px;
  font-size: 13px;
  cursor: pointer;
  border: none;
  white-space: nowrap;
  transition: all 0.2s;
}

.btn-outline {
  background: #fff;
  border: 1px solid #d9d9d9;
  color: #555;
}

.btn-outline:hover {
  border-color: #4a90d9;
  color: #4a90d9;
}
</style>

<script setup>
import { computed, ref, watch } from 'vue'
import { Close, Check, ArrowRight, Document } from '@element-plus/icons-vue'
import { CATEGORY_MAP } from "@/constants/CategoryMap.js";

const props = defineProps({
  visible: Boolean,
  task: Object,
  mode: { type: String, default: 'read' },
  loading: Boolean,
  showActions: { type: Boolean, default: false }
})

const emit = defineEmits(['update:visible', 'approve', 'reject'])

const TaskType = { NEW_BOOK: 1, NEW_VOLUME: 11, NEW_CHAPTER: 21, UPDATE_BOOK: 4, UPDATE_VOLUME: 14, UPDATE_CHAPTER: 24 }

const isBookTask = (type) => type === TaskType.NEW_BOOK || type === TaskType.UPDATE_BOOK
const isVolumeTask = (type) => type === TaskType.NEW_VOLUME || type === TaskType.UPDATE_VOLUME
const isChapterTask = (type) => type === TaskType.NEW_CHAPTER || type === TaskType.UPDATE_CHAPTER

const getTitleText = (type) => {
  const map = {
    [TaskType.NEW_BOOK]: '新书审核详情',
    [TaskType.NEW_VOLUME]: '新卷审核详情',
    [TaskType.NEW_CHAPTER]: '章节审核详情',
    [TaskType.UPDATE_BOOK]: '书籍修改审核详情',
    [TaskType.UPDATE_VOLUME]: '卷修改审核详情',
    [TaskType.UPDATE_CHAPTER]: '章节修改审核详情'
  }
  return map[type] || '审核详情'
}

const preData = ref(null)
const newData = ref(null)
const prepared = ref(false)
const fieldDiffs = ref({
  bookName: { left: [], right: [], changed: false },
  intro: { left: [], right: [], changed: false },
  volumeName: { left: [], right: [], changed: false },
  chapterName: { left: [], right: [], changed: false },
  chapterContent: []
})

const safeParse = (value) => {
  if (!value) return null
  if (typeof value === 'object') return value
  try {
    return JSON.parse(value)
  } catch (e) {
    return null
  }
}

const normalizedText = (value) => {
  if (value === null || value === undefined) return ''
  return String(value)
}

const textOrDash = (value) => {
  if (value === null || value === undefined || value === '') return '暂无'
  return String(value)
}

const categoryText = (value) => {
  if (value === null || value === undefined || value === '') return '暂无'
  return CATEGORY_MAP[value] || String(value)
}

const chapterTitle = (data) => textOrDash(data?.chapter_name || data?.chapter_title)
const chapterContent = (data) => textOrDash(data?.chapter_content || data?.content)
const volumeTitle = (data) => textOrDash(data?.volume_name || data?.title)
const bookTitle = (data) => textOrDash(data?.book_name)
const bookIntro = (data) => textOrDash(data?.intro || data?.description)

const splitParagraphs = (value) => {
  const text = normalizedText(value)
  if (!text) return []
  return text.split(/\r?\n/).filter((item, index, arr) => item.trim() !== '' || arr.length === 1)
}

const buildInlineDiff = (oldValue, newValue) => {
  const oldText = normalizedText(oldValue)
  const newText = normalizedText(newValue)

  if (!oldText && !newText) {
    return {
      left: [{ text: '暂无', type: 'same' }],
      right: [{ text: '暂无', type: 'same' }],
      changed: false
    }
  }

  if (oldText === newText) {
    const text = oldText || '暂无'
    return {
      left: [{ text, type: 'same' }],
      right: [{ text, type: 'same' }],
      changed: false
    }
  }

  let start = 0
  let oldEnd = oldText.length - 1
  let newEnd = newText.length - 1

  while (start <= oldEnd && start <= newEnd && oldText[start] === newText[start]) {
    start += 1
  }

  while (oldEnd >= start && newEnd >= start && oldText[oldEnd] === newText[newEnd]) {
    oldEnd -= 1
    newEnd -= 1
  }

  const prefix = oldText.slice(0, start)
  const oldMiddle = oldText.slice(start, oldEnd + 1)
  const newMiddle = newText.slice(start, newEnd + 1)
  const suffix = oldText.slice(oldEnd + 1)

  const left = []
  const right = []

  if (prefix) {
    left.push({ text: prefix, type: 'same' })
    right.push({ text: prefix, type: 'same' })
  }
  if (oldMiddle) left.push({ text: oldMiddle, type: 'removed' })
  if (newMiddle) right.push({ text: newMiddle, type: 'added' })
  if (suffix) {
    left.push({ text: suffix, type: 'same' })
    right.push({ text: suffix, type: 'same' })
  }

  if (left.length === 0) left.push({ text: '暂无', type: 'same' })
  if (right.length === 0) right.push({ text: '暂无', type: 'same' })

  return { left, right, changed: true }
}

const buildParagraphDiff = (oldValue, newValue) => {
  const oldParagraphs = splitParagraphs(oldValue)
  const newParagraphs = splitParagraphs(newValue)
  const rows = []

  let i = 0
  let j = 0

  while (i < oldParagraphs.length || j < newParagraphs.length) {
    const oldParagraph = oldParagraphs[i]
    const newParagraph = newParagraphs[j]

    if (oldParagraph === newParagraph && oldParagraph !== undefined) {
      rows.push({ type: 'same', left: oldParagraph, right: newParagraph })
      i += 1
      j += 1
      continue
    }

    if (i + 1 < oldParagraphs.length && oldParagraphs[i + 1] === newParagraph) {
      rows.push({ type: 'removed', left: oldParagraph, right: '' })
      i += 1
      continue
    }

    if (j + 1 < newParagraphs.length && oldParagraph === newParagraphs[j + 1]) {
      rows.push({ type: 'added', left: '', right: newParagraph })
      j += 1
      continue
    }

    if (oldParagraph !== undefined || newParagraph !== undefined) {
      rows.push({ type: 'changed', left: oldParagraph || '', right: newParagraph || '' })
    }
    i += 1
    j += 1
  }

  if (rows.length === 0) {
    rows.push({ type: 'same', left: '暂无', right: '暂无' })
  }

  return rows
}

const prepareData = () => {
  if (!props.visible || !props.task) {
    prepared.value = false
    preData.value = null
    newData.value = null
    fieldDiffs.value = {
      bookName: { left: [], right: [], changed: false },
      intro: { left: [], right: [], changed: false },
      volumeName: { left: [], right: [], changed: false },
      chapterName: { left: [], right: [], changed: false },
      chapterContent: []
    }
    return
  }

  preData.value = safeParse(props.task.pre_content)
  newData.value = safeParse(props.task.new_content)
  fieldDiffs.value = {
    bookName: buildInlineDiff(preData.value?.book_name, newData.value?.book_name),
    intro: buildInlineDiff(preData.value?.intro || preData.value?.description, newData.value?.intro || newData.value?.description),
    volumeName: buildInlineDiff(preData.value?.volume_name || preData.value?.title, newData.value?.volume_name || newData.value?.title),
    chapterName: buildInlineDiff(preData.value?.chapter_name || preData.value?.chapter_title, newData.value?.chapter_name || newData.value?.chapter_title),
    chapterContent: buildParagraphDiff(preData.value?.chapter_content || preData.value?.content, newData.value?.chapter_content || newData.value?.content)
  }
  prepared.value = true
}

watch(() => props.visible, prepareData, { immediate: true })
watch(() => props.task, prepareData)

const showDecisionActions = computed(() => props.showActions && !!props.task)
const isReadMode = computed(() => props.mode === 'read')
const isCurrentPass = computed(() => Number(props.task?.status) === 1)
const isCurrentReject = computed(() => Number(props.task?.status) === 2)
const readAlertType = computed(() => isCurrentReject.value ? 'error' : 'success')
const readAlertTitle = computed(() => {
  if (isCurrentReject.value) {
    return `审核未通过原因：${props.task?.reject_reason || '无详细原因'}`
  }
  if (isCurrentPass.value) {
    return '当前审核结果：已通过'
  }
  return '当前任务仍在待审核'
})
const approveButtonText = computed(() => isReadMode.value ? '改为通过' : '通过审核')
const rejectButtonText = computed(() => isReadMode.value ? '改为驳回' : '驳回')

const handleClose = () => emit('update:visible', false)
const onApprove = () => emit('approve')
const onReject = () => emit('reject')
</script>

<template>
  <el-drawer
      :model-value="visible"
      :title="getTitleText(task?.task_type)"
      size="72%"
      append-to-body
      :destroy-on-close="true"
      @close="handleClose"
  >
    <div v-if="task && prepared" class="audit-diff-container">
      <div class="diff-header">
        <el-alert
            v-if="mode === 'read' && task.status !== 0"
            :title="readAlertTitle"
            :type="readAlertType"
            show-icon
            :closable="false"
        />
        <el-alert
            v-else-if="mode === 'audit'"
            :title="preData ? '请对比变更前后的内容。' : '这是新增内容，请重点检查右侧信息。'"
            type="info"
            show-icon
            :closable="false"
        />
      </div>

      <div class="diff-body">
        <section class="diff-card old">
          <div class="card-header">
            <span class="badge old">变更前</span>
          </div>
          <div class="card-content">
            <div v-if="preData" class="info-view">
              <template v-if="isBookTask(task.task_type)">
                <div v-if="preData.cover_uri" class="cover-wrapper">
                  <el-image :src="preData.cover_uri" class="book-cover" fit="cover" />
                </div>
                <div class="info-item"><label>书名</label><span class="diff-inline-wrap"><span v-for="(part, index) in fieldDiffs.bookName.left" :key="`book-left-${index}`" :class="['diff-inline-part', part.type]">{{ part.text }}</span></span></div>
                <div class="info-item"><label>分类</label><span :class="['field-badge', { changed: preData.category !== newData?.category }]">{{ categoryText(preData.category) }}</span></div>
                <div class="info-item block"><label>简介</label><div class="text-block"><span v-for="(part, index) in fieldDiffs.intro.left" :key="`intro-left-${index}`" :class="['diff-inline-part', part.type]">{{ part.text }}</span></div></div>
              </template>

              <template v-else-if="isVolumeTask(task.task_type)">
                <div class="volume-card">
                  <el-icon :size="40" color="#909399"><Document /></el-icon>
                  <div class="info-item big-text"><label>卷名</label><span class="diff-inline-wrap"><span v-for="(part, index) in fieldDiffs.volumeName.left" :key="`volume-left-${index}`" :class="['diff-inline-part', part.type]">{{ part.text }}</span></span></div>
                </div>
              </template>

              <template v-else-if="isChapterTask(task.task_type)">
                <div class="info-item"><label>章节名</label><span class="diff-inline-wrap"><span v-for="(part, index) in fieldDiffs.chapterName.left" :key="`chapter-left-${index}`" :class="['diff-inline-part', part.type]">{{ part.text }}</span></span></div>
                <div class="info-item block">
                  <label>正文</label>
                  <div class="chapter-diff-list">
                    <div v-for="(row, index) in fieldDiffs.chapterContent" :key="`chapter-row-left-${index}`" :class="['chapter-row', `chapter-row-${row.type}`]">
                      <span class="chapter-row-tag">{{ row.type === 'same' ? '未改动' : row.type === 'changed' ? '已修改' : row.type === 'removed' ? '已删除' : '新增' }}</span>
                      <pre class="text-block chapter-block">{{ row.left || ' ' }}</pre>
                    </div>
                  </div>
                </div>
              </template>
            </div>

            <div v-else class="empty-state-small">
              <el-empty description="无旧数据" :image-size="60" />
            </div>
          </div>
        </section>

        <div class="diff-arrow">
          <el-icon><ArrowRight /></el-icon>
        </div>

        <section class="diff-card new">
          <div class="card-header">
            <span class="badge new">变更后</span>
          </div>
          <div class="card-content">
            <div v-if="newData" class="info-view">
              <template v-if="isBookTask(task.task_type)">
                <div v-if="newData.cover_uri" class="cover-wrapper">
                  <el-image :src="newData.cover_uri" class="book-cover" fit="cover" :preview-src-list="[newData.cover_uri]" />
                </div>
                <div class="info-item"><label>书名</label><span class="diff-inline-wrap"><span v-for="(part, index) in fieldDiffs.bookName.right" :key="`book-right-${index}`" :class="['diff-inline-part', part.type]">{{ part.text }}</span></span></div>
                <div class="info-item"><label>分类</label><span :class="['field-badge', { changed: preData?.category !== newData.category }]">{{ categoryText(newData.category) }}</span></div>
                <div class="info-item block"><label>简介</label><div class="text-block"><span v-for="(part, index) in fieldDiffs.intro.right" :key="`intro-right-${index}`" :class="['diff-inline-part', part.type]">{{ part.text }}</span></div></div>
              </template>

              <template v-else-if="isVolumeTask(task.task_type)">
                <div class="volume-card new-volume">
                  <el-icon :size="40" color="#67C23A"><Document /></el-icon>
                  <div class="info-item big-text"><label>卷名</label><span class="diff-inline-wrap"><span v-for="(part, index) in fieldDiffs.volumeName.right" :key="`volume-right-${index}`" :class="['diff-inline-part', part.type]">{{ part.text }}</span></span></div>
                </div>
              </template>

              <template v-else-if="isChapterTask(task.task_type)">
                <div class="info-item"><label>章节名</label><span class="diff-inline-wrap"><span v-for="(part, index) in fieldDiffs.chapterName.right" :key="`chapter-right-${index}`" :class="['diff-inline-part', part.type]">{{ part.text }}</span></span></div>
                <div class="info-item block">
                  <label>正文</label>
                  <div class="chapter-diff-list">
                    <div v-for="(row, index) in fieldDiffs.chapterContent" :key="`chapter-row-right-${index}`" :class="['chapter-row', `chapter-row-${row.type}`]">
                      <span class="chapter-row-tag">{{ row.type === 'same' ? '未改动' : row.type === 'changed' ? '已修改' : row.type === 'added' ? '新增' : '已删除' }}</span>
                      <pre class="text-block chapter-block">{{ row.right || ' ' }}</pre>
                    </div>
                  </div>
                </div>
              </template>
            </div>

            <div v-else class="empty-state-small">
              <el-empty description="无新数据" :image-size="60" />
            </div>
          </div>
        </section>
      </div>

      <div v-if="showDecisionActions" class="audit-footer">
        <div class="meta-info">提交时间：{{ task.created_at }}</div>
        <div class="buttons">
          <el-button type="danger" :icon="Close" :loading="loading" :disabled="mode === 'read' && isCurrentReject" @click="onReject">{{ rejectButtonText }}</el-button>
          <el-button type="success" :icon="Check" :loading="loading" :disabled="mode === 'read' && isCurrentPass" @click="onApprove">{{ approveButtonText }}</el-button>
        </div>
      </div>
    </div>

    <div v-else class="drawer-loading-state">
      正在加载内容...
    </div>
  </el-drawer>
</template>

<style scoped>
.audit-diff-container {
  display: flex;
  flex-direction: column;
  height: 100%;
  gap: 16px;
}

.diff-body {
  flex: 1;
  display: flex;
  gap: 12px;
  min-height: 0;
}

.diff-card {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  border-radius: 14px;
  border: 1px solid #e4e7ed;
  overflow: hidden;
  background: #fff;
}

.diff-card.old {
  background: #fafafa;
}

.diff-card.new {
  border-color: #b7e1b0;
}

.card-header {
  padding: 10px 16px;
  border-bottom: 1px solid #ebeef5;
  background: #fff;
}

.card-content {
  flex: 1;
  overflow: auto;
  padding: 18px;
}

.badge {
  display: inline-flex;
  align-items: center;
  min-height: 28px;
  padding: 0 10px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 700;
}

.badge.old {
  background: #f4f4f5;
  color: #909399;
}

.badge.new {
  background: #f0f9eb;
  color: #67c23a;
}

.diff-arrow {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 28px;
  color: #909399;
  flex-shrink: 0;
}

.info-view {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.info-item {
  display: flex;
  align-items: flex-start;
  gap: 12px;
  font-size: 14px;
  line-height: 1.6;
}

.info-item label {
  width: 60px;
  flex-shrink: 0;
  color: #909399;
  font-weight: 600;
}

.info-item span {
  color: #303133;
  word-break: break-word;
}

.diff-inline-wrap {
  display: inline;
  word-break: break-word;
}

.diff-inline-part.same {
  color: #303133;
}

.diff-inline-part.added {
  background: #dff5e1;
  color: #1f6b2b;
  border-radius: 4px;
  padding: 1px 2px;
}

.diff-inline-part.removed {
  background: #fde3e3;
  color: #a33a3a;
  border-radius: 4px;
  padding: 1px 2px;
}

.field-badge {
  display: inline-flex;
  align-items: center;
  min-height: 28px;
  padding: 0 10px;
  border-radius: 999px;
  background: #f5f7fa;
  color: #606266;
}

.field-badge.changed {
  background: #fff0db;
  color: #b26a12;
}

.info-item.block {
  flex-direction: column;
  gap: 6px;
}

.text-block {
  width: 100%;
  margin: 0;
  padding: 12px;
  border-radius: 8px;
  background: #f8f9fb;
  color: #606266;
  white-space: pre-wrap;
  word-break: break-word;
  font-family: inherit;
  line-height: 1.8;
  box-sizing: border-box;
}

.diff-card.new .text-block {
  background: #f0f9eb;
  color: #303133;
}

.chapter-block {
  max-height: 420px;
  overflow: auto;
  font-family: "Songti SC", serif;
}

.chapter-diff-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
  width: 100%;
}

.chapter-row {
  border-radius: 10px;
}

.chapter-row-tag {
  display: inline-flex;
  align-items: center;
  min-height: 24px;
  padding: 0 8px;
  margin-bottom: 6px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 700;
}

.chapter-row-same .chapter-row-tag {
  background: #f4f4f5;
  color: #909399;
}

.chapter-row-changed .chapter-row-tag {
  background: #fff0db;
  color: #b26a12;
}

.chapter-row-added .chapter-row-tag {
  background: #dff5e1;
  color: #1f6b2b;
}

.chapter-row-removed .chapter-row-tag {
  background: #fde3e3;
  color: #a33a3a;
}

.cover-wrapper {
  display: flex;
  justify-content: center;
}

.book-cover {
  width: 120px;
  height: 160px;
  border-radius: 8px;
  border: 1px solid #eee;
}

.volume-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 14px;
  min-height: 220px;
  border-radius: 12px;
  border: 1px dashed #dcdfe6;
}

.new-volume {
  background: #f0f9eb;
  border-color: #b7e1b0;
}

.big-text {
  font-size: 18px;
  font-weight: 700;
}

.empty-state-small,
.drawer-loading-state {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 240px;
  color: #909399;
}

.audit-footer {
  margin-top: auto;
  padding-top: 16px;
  border-top: 1px solid #ebeef5;
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 16px;
}

.meta-info {
  font-size: 12px;
  color: #909399;
}

@media (max-width: 900px) {
  .diff-body {
    flex-direction: column;
  }

  .diff-arrow {
    width: 100%;
    height: 28px;
    transform: rotate(90deg);
  }

  .audit-footer {
    flex-direction: column;
    align-items: flex-start;
  }
}
</style>

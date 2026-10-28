<script setup>
import { ref, watch, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import axios from 'axios'
import { ElMessage } from 'element-plus'
import { useUserStore } from "@/stores/user.js";

const route = useRoute()
const router = useRouter()

axios.interceptors.request.use(config => {
  const userStore = useUserStore()
  if (userStore.token) {
    config.headers['Authorization'] = userStore.token
  }
  return config
}, error => {
  return Promise.reject(error)
})

// === 原有阅读器响应式数据 ===
const chapter = ref({
  title: '加载中...',
  content: '',
  pre_chapter_id: '',
  next_chapter_id: ''
})

// === 新增：AI划词生图状态 ===
const selectionTimeout = ref(null) // 定时器
const showAiModal = ref(false)     // 控制浮窗显示
const selectedText = ref('')       // 用户选中的文字
const aiStyle = ref('')            // 选中的风格: 1 赛博朋克, 2 呐喊
const isGenerating = ref(false)    // 是否正在生图
const genProgress = ref(0)         // 进度条 (0-100)
const genImageUrl = ref('')        // 生成后的图片URL
let progressInterval = null        // 进度条模拟定时器

// 记录阅读历史
const updateHistory = (bookId, volumeId, chapterId) => {
  const token = localStorage.getItem('token')
  if (!token) return

  axios.post('/api/bff_user/user/update_history_progress', {
    book_id: bookId,
    volume_id: volumeId,
    chapter_id: chapterId
  }).catch(err => {
    console.warn("自动保存阅读进度失败", err)
  })
}

// 获取章节内容
const fetchContent = async (chapterId) => {
  if (!chapterId) return

  try {
    const res = await axios.get(`/api/bff_user/user/chapter_content`, {
      params: { chapter_id: chapterId }
    })

    if (res.data.code === 0) {
      const data = res.data.data
      chapter.value = {
        title: data.title,
        content: data.content,
        bookId: data.book_id,
        volumeId: data.volume_id,
        pre_chapter_id: data.pre_chapter_id,
        next_chapter_id: data.next_chapter_id
      }
      window.scrollTo(0, 0)
      updateHistory(data.book_id, data.volume_id, chapterId)
    } else {
      ElMessage.error(res.data.message)
    }
  } catch (err) {
    console.error(err)
    ElMessage.error("章节内容加载失败")
  }
}

// 翻页逻辑
const goChapter = (id) => {
  if (!id || id === "0" || id === "") {
    ElMessage.warning("没有了")
    return
  }
  router.push(`/reader/${id}`)
}

// === 新增：划词监听逻辑 ===
const handleMouseUp = () => {
  // 清除之前的定时器，防止多次触发
  clearTimeout(selectionTimeout.value)

  // 获取当前选中的文本
  const text = window.getSelection().toString().trim()

  if (text && text.length > 0) {
    // 延迟 1 秒后展示浮窗
    selectionTimeout.value = setTimeout(() => {
      selectedText.value = text
      showAiModal.value = true

      // 重置生图状态
      aiStyle.value = ''
      isGenerating.value = false
      genProgress.value = 0
      genImageUrl.value = ''
    }, 1000)
  }
}

// 鼠标按下时清除定时器，防止误触
const handleMouseDown = () => {
  clearTimeout(selectionTimeout.value)
}

// === 新增：轮询进度的专属方法 ===
const pollRealProgress = () => {
  // 每隔 1 秒请求一次进度
  progressInterval = setInterval(async () => {
    try {
      // 假设你的 Go 后端提供了一个查询进度的接口
      const res = await axios.get('/api/bff_user/pic/get_progress')

      if (res.data.code === 0) {
        // SD WebUI 默认返回的 progress 是 0.0 ~ 1.0 之间的小数
        // 我们把它转换成 0 ~ 100 的百分比整数
        const realProgress = res.data.data.progress || 0
        genProgress.value = Math.floor(realProgress * 100)
      }
    } catch (err) {
      console.warn("获取生图进度失败，但不中断生图:", err)
    }
  }, 500)
}
const generatePic = async () => {
  if (!aiStyle.value) return

  isGenerating.value = true
  genProgress.value = 0
  genImageUrl.value = ''

  // 1. 开启真实进度轮询
  pollRealProgress()

  try {
    // 2. 发起生图主请求 (这个请求会阻塞几十秒，直到图生完并上传到七牛云)
    const res = await axios.post('/api/bff_user/pic/generate_pic', {
      prompt: selectedText.value,
      lora_type: Number(aiStyle.value)
    })

    // 3. 生图请求返回了，说明图画完了！清除轮询定时器
    clearInterval(progressInterval)
    genProgress.value = 100 // 瞬间拉满进度条

    if (res.data.code === 0) {
      genImageUrl.value = res.data.data.pic_url || res.data.data
      ElMessage.success("生图完成！")
    } else {
      isGenerating.value = false
      ElMessage.error(res.data.message || "生图失败，请稍后重试")
    }
  } catch (err) {
    console.error("生图请求报错:", err)
    // 报错也要记得清除定时器，不然会一直查
    clearInterval(progressInterval)
    isGenerating.value = false
    ElMessage.error("生图网络请求失败")
  }
}

// === 修改：在关闭浮窗和组件卸载时，确保定时器被销毁 ===
const closeAiModal = () => {
  showAiModal.value = false
  window.getSelection().removeAllRanges()
  if (progressInterval) clearInterval(progressInterval) // 加上这句
}

onUnmounted(() => {
  clearTimeout(selectionTimeout.value)
  if (progressInterval) clearInterval(progressInterval) // 加上这句
})

watch(
    () => route.params.chapterId,
    (newId) => {
      if (newId) fetchContent(newId)
    },
    { immediate: true }
)
</script>

<template>
  <div class="reader-page">
    <div class="reader-container">
      <div class="reader-topbar">
        <button class="topbar-btn" @click="router.push(`/book_detail/${chapter.bookId}`)">返回目录</button>
        <span class="reader-hint">选中文字后可生成插画</span>
      </div>

      <h1 class="chapter-title">{{ chapter.title }}</h1>

      <div
          class="chapter-content"
          v-if="chapter.content"
          @mouseup="handleMouseUp"
          @mousedown="handleMouseDown"
      >
        <p v-for="(para, index) in chapter.content.split('\n')" :key="index">
          {{ para }}
        </p>
      </div>
      <div v-else class="loading">正在加载正文...</div>

      <div class="pagination">
        <button
            @click="goChapter(chapter.pre_chapter_id)"
            :disabled="!chapter.pre_chapter_id"
        >上一章</button>
        <button @click="router.push(`/book_detail/${chapter.bookId}`)">回目录</button>
        <button
            @click="goChapter(chapter.next_chapter_id)"
            :disabled="!chapter.next_chapter_id"
        >下一章</button>
      </div>
    </div>

    <div class="ai-modal-overlay" v-if="showAiModal" @click.self="closeAiModal">
      <div class="ai-modal-card">
        <h3>✨ 提取灵感，生成画面</h3>

        <div class="selected-text-box">
          "{{ selectedText.length > 50 ? selectedText.slice(0, 50) + '...' : selectedText }}"
        </div>

        <div v-if="!genImageUrl">
          <div class="style-selector" :class="{ 'disabled-section': isGenerating }">
            <p>请选择插画风格：</p>
            <label class="radio-label">
              <input type="radio" value="0" v-model="aiStyle" :disabled="isGenerating">
              默认风格
            </label>
            <label class="radio-label">
              <input type="radio" value="1" v-model="aiStyle" :disabled="isGenerating">
              呐喊表情包风格
            </label>
            <label class="radio-label">
              <input type="radio" value="2" v-model="aiStyle" :disabled="isGenerating">
              赛博朋克风格
            </label>
          </div>

          <div class="progress-container" v-if="isGenerating">
            <div class="progress-bar">
              <div class="progress-fill" :style="{ width: genProgress + '%' }"></div>
            </div>
            <span class="progress-text">正在描绘你的想象... {{ Math.round(genProgress) }}%</span>
          </div>

          <div class="modal-actions">
            <button class="btn-cancel" @click="closeAiModal">取消</button>
            <button
                class="btn-confirm"
                :disabled="!aiStyle || isGenerating"
                @click="generatePic"
            >
              {{ isGenerating ? '生成中...' : '确认生图' }}
            </button>
          </div>
        </div>

        <div class="result-area" v-else>
          <img :src="genImageUrl" alt="AI生成的插画" class="generated-img" />
          <div class="modal-actions result-actions">
            <button class="btn-cancel" @click="closeAiModal">关闭</button>
          </div>
        </div>

      </div>
    </div>
  </div>
</template>

<style scoped>
.reader-page {
  min-height: 100vh;
  padding: 32px 16px 48px;
  position: relative;
  background:
    radial-gradient(circle at top left, rgba(201, 107, 44, 0.12), transparent 24%),
    radial-gradient(circle at top right, rgba(41, 95, 78, 0.12), transparent 28%),
    linear-gradient(180deg, #f5f0e7 0%, #f3f5ef 100%);
}

.reader-container {
  max-width: 920px;
  margin: 0 auto;
  padding: 28px 64px 56px;
  border-radius: 32px;
  background:
    linear-gradient(180deg, rgba(255,255,255,0.94), rgba(255,255,255,0.9)),
    linear-gradient(90deg, rgba(0,0,0,0.01), transparent);
  box-shadow: 0 28px 70px rgba(74, 55, 28, 0.1);
  border: 1px solid rgba(120, 102, 77, 0.12);
}

.reader-topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 22px;
}

.topbar-btn {
  min-height: 40px;
  padding: 0 16px;
  border-radius: 999px;
  border: 1px solid rgba(120, 102, 77, 0.16);
  background: rgba(255,255,255,0.78);
  color: #5d4b34;
  cursor: pointer;
  transition: all 0.24s ease;
}

.topbar-btn:hover {
  transform: translateY(-1px);
  box-shadow: 0 12px 20px rgba(120, 102, 77, 0.08);
}

.reader-hint {
  color: #8b775c;
  font-size: 0.9rem;
}

.chapter-title {
  font-family: "Source Han Serif SC", "STSong", serif;
  font-size: clamp(2rem, 4vw, 2.8rem);
  font-weight: 700;
  text-align: center;
  margin-bottom: 42px;
  border-bottom: 1px solid rgba(120, 102, 77, 0.12);
  padding-bottom: 22px;
  color: #382c1e;
  letter-spacing: 0.06em;
}

.chapter-content { cursor: text; }
.chapter-content p {
  font-size: 1.14rem;
  line-height: 2.15;
  text-indent: 2em;
  margin-bottom: 22px;
  color: #44362a;
  font-family: "Source Han Serif SC", "STSong", serif;
}

.pagination {
  display: flex;
  justify-content: space-between;
  gap: 14px;
  margin-top: 60px;
  border-top: 1px solid rgba(120, 102, 77, 0.12);
  padding-top: 30px;
}

.pagination button {
  min-height: 44px;
  padding: 0 24px;
  background: rgba(255,255,255,0.84);
  border: 1px solid rgba(120, 102, 77, 0.18);
  cursor: pointer;
  border-radius: 999px;
  transition: all 0.3s;
  color: #5d4b34;
}

.pagination button:hover:not(:disabled) {
  background: #5b4933;
  color: #fff;
  border-color: #5b4933;
}

.pagination button:disabled { opacity: 0.5; cursor: not-allowed; }
.loading { text-align: center; color: #8b775c; padding: 50px; }

.ai-modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  width: 100vw;
  height: 100vh;
  background: rgba(0, 0, 0, 0.4);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
  backdrop-filter: blur(2px);
}

.ai-modal-card {
  background: linear-gradient(180deg, rgba(255,255,255,0.96), rgba(249,246,240,0.94));
  width: min(460px, calc(100vw - 24px));
  padding: 30px;
  border-radius: 28px;
  border: 1px solid rgba(120, 102, 77, 0.12);
  box-shadow: 0 24px 60px rgba(0, 0, 0, 0.16);
  animation: modalFadeIn 0.3s ease-out;
}

@keyframes modalFadeIn {
  from { opacity: 0; transform: translateY(20px); }
  to { opacity: 1; transform: translateY(0); }
}

.ai-modal-card h3 {
  margin: 0 0 15px 0;
  color: #382c1e;
  font-size: 20px;
  text-align: center;
}

.selected-text-box {
  background: rgba(255,255,255,0.7);
  padding: 15px;
  border-radius: 16px;
  color: #5f5345;
  font-style: italic;
  font-size: 14px;
  margin-bottom: 20px;
  border: 1px solid rgba(120, 102, 77, 0.12);
}

.style-selector {
  margin-bottom: 25px;
}

.style-selector p {
  margin: 0 0 10px 0;
  color: #4d4134;
  font-weight: bold;
}

.radio-label {
  display: block;
  margin-bottom: 10px;
  cursor: pointer;
  color: #555;
  font-size: 15px;
}

.radio-label input[type="radio"] {
  margin-right: 8px;
  accent-color: #3498db;
}

.disabled-section {
  opacity: 0.6;
  pointer-events: none;
}

/* 纯 CSS 进度条 */
.progress-container {
  margin-bottom: 25px;
}

.progress-bar {
  width: 100%;
  height: 8px;
  background: rgba(120, 102, 77, 0.14);
  border-radius: 4px;
  overflow: hidden;
  margin-bottom: 8px;
}

.progress-fill {
  height: 100%;
  background: linear-gradient(90deg, var(--highlight), var(--accent));
  transition: width 0.4s ease;
}

.progress-text {
  font-size: 12px;
  color: #8b775c;
  display: block;
  text-align: right;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 15px;
}

.result-actions {
  margin-top: 20px;
  justify-content: center;
}

.btn-cancel, .btn-confirm {
  min-height: 42px;
  padding: 0 20px;
  border-radius: 999px;
  font-size: 14px;
  cursor: pointer;
  border: none;
  transition: all 0.2s;
}

.btn-cancel {
  background: rgba(120, 102, 77, 0.1);
  color: #5f5345;
}

.btn-cancel:hover {
  background: rgba(120, 102, 77, 0.16);
}

.btn-confirm {
  background: linear-gradient(135deg, var(--accent), var(--accent-strong));
  color: #fff;
}

.btn-confirm:hover:not(:disabled) {
  transform: translateY(-1px);
}

.btn-confirm:disabled {
  background: rgba(41,95,78,0.32);
  cursor: not-allowed;
}

.result-area {
  text-align: center;
}

.generated-img {
  max-width: 100%;
  max-height: 400px;
  border-radius: 8px;
  box-shadow: 0 4px 12px rgba(0,0,0,0.1);
  display: block;
  margin: 0 auto;
}

@media (max-width: 760px) {
  .reader-container {
    padding: 22px 20px 40px;
    border-radius: 24px;
  }

  .reader-topbar,
  .pagination {
    flex-direction: column;
  }

  .pagination button {
    width: 100%;
  }
}
</style>

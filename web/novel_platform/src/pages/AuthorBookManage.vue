<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { DocumentAdd, FolderAdd, Back, Edit, Check, Close } from '@element-plus/icons-vue'
import Header from '../components/Header.vue'
import axios from 'axios'
import authRequest from "../utils/auth_request.js";
const statusMap = {
  0:{ text: '待审核', type: 'warning' },
  1: { text: '已发布', type: 'success' },
  2: { text: '审核未通过', type: 'danger' },
}
const route = useRoute()
const router = useRouter()
const bookId = route.params.id

// 书籍信息 & 目录数据
const book = ref({})
const volumes = ref([])
const loading = ref(false)

// ===========================
// 1. 获取书籍详情
// ===========================
const fetchBookDetail = async () => {
  loading.value = true
  try {
    const res = await axios.get(`/api/bff_user/book_info?book_id=${bookId}&showAll=1`)
    if (res.data.code === 0) {
      const data = res.data.data
      book.value = {
        title: data.book_name,
        author: data.author_name,
        coverUri: data.cover_uri,
        desc: data.description || "暂无简介...",
        heat: data.heat,
        category: data.category
      }
      volumes.value = (data.volumes || []).map(v => ({ ...v, isOpen: true }))
    }
  } catch (err) {
    console.error(err)
    ElMessage.error("加载书籍信息失败")
  } finally {
    loading.value = false
  }
}

// ===========================
// 2. 简介编辑逻辑
// ===========================
const isEditingDesc = ref(false)
const tempDesc = ref('')

const isEditingTitle = ref(false)
const tempTitle = ref('')

const startEditTitle = () => {
  tempTitle.value = book.value.title
  isEditingTitle.value = true
}

const cancelEditTitle = () => {
  isEditingTitle.value = false
  tempTitle.value = ''
}

const startEditDesc = () => {
  tempDesc.value = book.value.desc
  isEditingDesc.value = true
}

const cancelEditDesc = () => {
  isEditingDesc.value = false
  tempDesc.value = ''
}

const submitDesc = async () => {
  if (!tempDesc.value.trim()) return ElMessage.warning('简介不能为空')
  try {
    // 这里的接口路径请根据你的后端实际情况调整
    const res = await authRequest.post('/api/bff_user/author/update_book_desc', {
      book_id: bookId,
      description: tempDesc.value
    })
    if (res.data.code === 0) {
      ElMessage.success('已提交审核，通过后对外生效')
      book.value.desc = tempDesc.value
      isEditingDesc.value = false
    } else {
      ElMessage.error(res.data.message)
    }
  } catch (err) {
    ElMessage.error('更新失败')
  }
}

const submitTitle = async () => {
  if (!tempTitle.value.trim()) return ElMessage.warning('书名不能为空')
  try {
    const res = await authRequest.post('/api/bff_user/author/update_book_meta', {
      book_id: bookId,
      book_name: tempTitle.value
    })
    if (res.data.code === 0) {
      ElMessage.success('已提交审核，通过后对外生效')
      book.value.title = tempTitle.value
      isEditingTitle.value = false
    } else {
      ElMessage.error(res.data.message)
    }
  } catch (err) {
    ElMessage.error('提交失败')
  }
}

// ===========================
// 3. 卷管理逻辑
// ===========================
const showVolumeDialog = ref(false)
const volumeForm = reactive({ title: '' })
const isSubmittingVolume = ref(false)

const showEditVolumeDialog = ref(false)
const isSubmittingEditVolume = ref(false)
const editVolumeForm = reactive({ id: '', title: '' })

const openVolumeDialog = () => {
  volumeForm.title = ''
  showVolumeDialog.value = true
}

const submitVolume = async () => {
  if (!volumeForm.title.trim()) return ElMessage.warning('请输入卷名')

  isSubmittingVolume.value = true
  try {
    const res = await authRequest.post('/api/bff_user/author/create_volume', {
      book_id: bookId,
      title: volumeForm.title
    })

    if (res.data.code === 0) {
      ElMessage.success('创建卷成功')
      showVolumeDialog.value = false
      await fetchBookDetail()
    } else {
      ElMessage.error(res.data.message)
    }
  } catch (err) {
    ElMessage.error('网络请求失败')
  } finally {
    isSubmittingVolume.value = false
  }
}

const openEditVolumeDialog = (vol) => {
  editVolumeForm.id = vol.id
  editVolumeForm.title = vol.title
  showEditVolumeDialog.value = true
}

const submitEditVolume = async () => {
  if (!editVolumeForm.title.trim()) return ElMessage.warning('请输入卷名')
  isSubmittingEditVolume.value = true
  try {
    const res = await authRequest.post('/api/bff_user/author/update_volume', {
      volume_id: String(editVolumeForm.id),
      title: editVolumeForm.title
    })
    if (res.data.code === 0) {
      ElMessage.success('已提交审核，通过后对外生效')
      const target = volumes.value.find(v => String(v.id) === String(editVolumeForm.id))
      if (target) target.title = editVolumeForm.title
      showEditVolumeDialog.value = false
    } else {
      ElMessage.error(res.data.message)
    }
  } catch (err) {
    ElMessage.error('提交失败')
  } finally {
    isSubmittingEditVolume.value = false
  }
}
// ===========================
// 4. 章节管理逻辑 (复用：新建 & 编辑)
// ===========================
const showChapterDialog = ref(false)
const isSubmittingChapter = ref(false)
const isEditMode = ref(false) // 新增：区分当前是“新建”还是“编辑”模式
const currentVolumeId = ref(null)

// 给表单新增一个 id 字段，用来在编辑时保存章节 ID
const chapterForm = reactive({
  id: '',
  title: '',
  content: ''
})

const wordCount = computed(() => {
  return chapterForm.content.replace(/\s+/g, '').length
})

// 处理 Tab 键缩进 (保持不变)
const handleTabInsert = (e) => {
  const textarea = e.target
  const start = textarea.selectionStart
  const end = textarea.selectionEnd
  const spaces = "　　" // 全角空格

  chapterForm.content = chapterForm.content.substring(0, start) + spaces + chapterForm.content.substring(end)

  setTimeout(() => {
    textarea.selectionStart = textarea.selectionEnd = start + spaces.length
    textarea.focus()
  }, 0)
}

// 打开【新建】章节弹窗
const openChapterDialog = (volId) => {
  isEditMode.value = false // 设为新建模式
  currentVolumeId.value = volId
  chapterForm.id = ''
  chapterForm.title = ''
  chapterForm.content = ''
  showChapterDialog.value = true
}

// 打开【编辑】章节弹窗
const openEditChapterDialog = async (chap) => {
  isEditMode.value = true // 设为编辑模式
  chapterForm.id = chap.id
  chapterForm.title = chap.title
  chapterForm.content = '正在加载正文...'
  showChapterDialog.value = true

  try {
    const res = await authRequest.get(`/api/bff_user/user/chapter_content?chapter_id=${chap.id}`)
    if (res.data.code === 0) {
      chapterForm.content = res.data.data.content
    } else {
      ElMessage.error(res.data.message || '正文加载失败')
      chapterForm.content = ''
    }
  } catch (err) {
    console.error(err)
    ElMessage.error('网络请求失败，无法拉取正文')
    chapterForm.content = ''
  }
}

// 统一的提交方法
const submitChapter = async () => {
  if (!chapterForm.title.trim()) return ElMessage.warning('请输入章节标题')
  if (wordCount.value < 10) return ElMessage.warning('正文内容太少啦')

  isSubmittingChapter.value = true
  try {
    let res;
    // 根据模式判断调哪个接口
    if (isEditMode.value) {
      res = await authRequest.post('/api/bff_user/author/update_chapter', {
        chapter_id: chapterForm.id,
        title: chapterForm.title,
        content: chapterForm.content,
        word_count: wordCount.value
      })
    } else {
      res = await axios.post('/api/bff_user/author/create_chapter', {
        book_id: bookId,
        volume_id: currentVolumeId.value,
        title: chapterForm.title,
        content: chapterForm.content,
        word_count: wordCount.value
      })
    }

    if (res.data.code === 0) {
      ElMessage.success('已提交审核，通过后对外生效')
      showChapterDialog.value = false
      if (isEditMode.value) {
        for (const v of volumes.value) {
          const ch = (v.chapters || []).find(c => String(c.id) === String(chapterForm.id))
          if (ch) {
            ch.title = chapterForm.title
            break
          }
        }
      } else {
        fetchBookDetail()
      }
    } else {
      ElMessage.error(res.data.message)
    }
  } catch (err) {
    ElMessage.error('提交失败')
  } finally {
    isSubmittingChapter.value = false
  }
}

onMounted(() => {
  if(route.query.new_book==='true'){
    ElMessage.success('🎉 新书创建成功！快去书写该书的第一卷吧💪')
    //把 URL 里的参数洗掉，防止用户刷新页面又弹一次
    // 使用 replaceState 修改浏览器地址栏，不触发刷新
    const newUrl = window.location.href.split('?')[0]
    window.history.replaceState(null, '', newUrl)
  }
  fetchBookDetail()

})
</script>

<template>
  <div class="workspace-layout workspace-shell">
    <Header mode="workspace" />

    <div class="workspace-container workspace-main">
      <div class="manage-page">

        <div class="book-header card">

          <div class="back-nav-inside">
            <button class="back-btn-styled" @click="router.push('/author')">
              <el-icon><Back /></el-icon> 返回工作台
            </button>
          </div>

          <div class="book-main-content">
            <div class="cover-wrapper">
              <img :src="book.coverUri" class="book-cover" alt="封面" />
            </div>

            <div class="book-info">
              <div class="info-top">
                <span class="section-kicker">Book Studio</span>
                <div class="title-row">
                  <h1 v-if="!isEditingTitle" class="title">{{ book.title }}</h1>
                  <div v-else class="title-edit">
                    <el-input v-model="tempTitle" maxlength="50" show-word-limit />
                    <div class="edit-btns">
                      <el-button circle size="small" type="danger" @click="cancelEditTitle">
                        <el-icon><Close /></el-icon>
                      </el-button>
                      <el-button circle size="small" type="success" @click="submitTitle">
                        <el-icon><Check /></el-icon>
                      </el-button>
                    </div>
                  </div>
                  <el-button v-if="!isEditingTitle" link type="primary" size="small" @click="startEditTitle">
                    <el-icon style="margin-right: 4px"><Edit /></el-icon> 修改书名
                  </el-button>
                </div>
                <div class="author-row">
                  <span class="author">👤 {{ book.author }}</span>
                  <span class="tag-badge">分类: {{ book.category }}</span>
                  <span class="heat-badge">🔥 {{ book.heat }}</span>
                  <el-tag type="warning" effect="dark" size="small" style="margin-left: 10px;">作者管理模式</el-tag>
                </div>
              </div>

              <div class="desc-box" :class="{ 'is-editing': isEditingDesc }">
                <div class="desc-header">
                  <h3 class="desc-title">简介</h3>
                  <div class="desc-actions">
                    <el-button v-if="!isEditingDesc" link type="primary" size="small" @click="startEditDesc">
                      <el-icon style="margin-right: 4px"><Edit /></el-icon> 修改
                    </el-button>
                    <div v-else class="edit-btns">
                      <el-button circle size="small" type="danger" @click="cancelEditDesc">
                        <el-icon><Close /></el-icon>
                      </el-button>
                      <el-button circle size="small" type="success" @click="submitDesc">
                        <el-icon><Check /></el-icon>
                      </el-button>
                    </div>
                  </div>
                </div>
                <p v-if="!isEditingDesc" class="desc-content">{{ book.desc }}</p>
                <el-input
                    v-else
                    v-model="tempDesc"
                    type="textarea"
                    :rows="4"
                    maxlength="500"
                    show-word-limit
                    class="desc-editor"
                />
              </div>
            </div>
          </div>
        </div>

        <div class="catalog card">
          <div class="catalog-header">
            <h2 class="catalog-title">📚 章节管理</h2>
            <div class="header-actions">
              <span class="tip">提示：点击右侧按钮进行操作</span>
              <el-button type="primary" :icon="FolderAdd" @click="openVolumeDialog">
                新建分卷
              </el-button>
            </div>
          </div>

          <div v-if="volumes.length === 0" class="empty-tip">
            还没有分卷，请先点击右上角“新建分卷”
          </div>

          <div v-for="vol in volumes" :key="vol.id" class="volume-group">
            <div class="volume-bar">
              <div class="volume-info-left">
              <span class="volume-name">第{{ vol.orderNum }}卷：{{ vol.title }}</span>
              <el-tag :type="statusMap[vol.status]?.type ||'info'" size="small"  effect="plain">{{ statusMap[vol.status]?.text|| '未知状态' }}</el-tag>
              <el-icon class="edit-icon" @click="openEditVolumeDialog(vol)"><Edit/></el-icon>
              </div>
              <el-button type="primary" link :icon="DocumentAdd" @click="openChapterDialog(vol.id)">
                写新章
              </el-button>
            </div>

            <div class="chapter-list">
              <div v-for="chap in vol.chapters" :key="chap.id" class="chapter-item">
                <div class="chap-left">
                  <span class="chap-title">第{{ chap.order_num }}章：{{ chap.title }}</span>
                  <el-tag :type="statusMap[chap.status]?.type ||'info'" size="small"  effect="plain">{{ statusMap[chap.status]?.text|| '未知状态' }}</el-tag>
                </div>
                <el-icon class="edit-icon" @click="openEditChapterDialog(chap)"><Edit/></el-icon>
              </div>
              <div v-if="!vol.chapters || vol.chapters.length === 0" class="no-chap">
                本卷暂无章节，快去码字吧！
              </div>
            </div>
          </div>
        </div>

      </div>
    </div>

    <el-dialog v-model="showVolumeDialog" title="新建分卷" width="400px" align-center>
      <el-form :model="volumeForm">
        <el-form-item label="卷名称">
          <el-input v-model="volumeForm.title" placeholder="例如：初出茅庐" maxlength="30" show-word-limit />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showVolumeDialog = false">取消</el-button>
        <el-button type="primary" :loading="isSubmittingVolume" @click="submitVolume">提交</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="showEditVolumeDialog" title="修改分卷" width="400px" align-center>
      <el-form :model="editVolumeForm">
        <el-form-item label="卷名称">
          <el-input v-model="editVolumeForm.title" placeholder="例如：初出茅庐" maxlength="30" show-word-limit />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showEditVolumeDialog = false">取消</el-button>
        <el-button type="primary" :loading="isSubmittingEditVolume" @click="submitEditVolume">提交</el-button>
      </template>
    </el-dialog>

    <el-dialog
        v-model="showChapterDialog"
        :title="isEditMode ? '✏️ 修改章节' : '✍️ 编写新章节'"
        width="900px"
        top="4vh"
        :close-on-click-modal="false"
    >
      <div class="writer-box">
        <div class="writer-header">
          <label>章节标题：</label>
          <el-input
              v-model="chapterForm.title"
              :placeholder="isEditMode ? '请输入章节名' : '请输入章节名（例如:重生  章节序号会自动递增）'"
              size="large"
              style="font-weight: bold;"
          />
        </div>

        <div class="writer-content">
          <el-input
              v-model="chapterForm.content"
              type="textarea"
              :rows="18"
              :placeholder="isEditMode ? '开始你的修改...' : '开始你的创作...'"
              class="content-textarea"
              resize="none"
              @keydown.tab.prevent="handleTabInsert"
          />
          <div class="word-counter">
            当前字数：<span>{{ wordCount }}</span>
          </div>
        </div>
      </div>

      <template #footer>
        <div class="writer-footer">
          <span class="tip">💡 按 Tab 键可快速缩进</span>
          <div>
            <el-button @click="showChapterDialog = false">取消</el-button>
            <el-button type="primary" :loading="isSubmittingChapter" @click="submitChapter">
              {{ isEditMode ? '💾 保存修改' : '🚀 发布章节' }}
            </el-button>
          </div>
        </div>
      </template>
    </el-dialog>

  </div>
</template>

<style scoped>
.workspace-layout { display: flex; flex-direction: column; min-height: 100vh; }
.workspace-container { flex: 1; width: 100%; overflow-y: auto; display: flex; justify-content: center; }
.manage-page { max-width: 980px; width: 100%; }

.back-nav-inside { display: flex; padding-bottom: 5px; }
.back-btn-styled {
  display: inline-flex; align-items: center; gap: 6px; padding: 10px 18px;
  background-color: rgba(255,255,255,0.82); border: 1px solid var(--line-soft); border-radius: 999px;
  color: var(--accent); font-size: 14px; font-weight: 700; cursor: pointer;
  transition: all 0.24s ease; box-shadow: var(--shadow-sm);
}
.back-btn-styled:hover {
  color: var(--accent-strong); border-color: rgba(41,95,78,0.18); background-color: #fff;
  transform: translateX(-3px);
}

.book-header { display: flex; flex-direction: column; gap: 15px; }
.book-main-content { display: flex; gap: 40px; }
.card { background: linear-gradient(180deg, rgba(255,255,255,0.92), rgba(248,250,247,0.86)); border-radius: 28px; box-shadow: var(--shadow-md); padding: 30px; margin-bottom: 24px; border: 1px solid var(--line-soft); backdrop-filter: blur(18px); }
.book-cover { width: 180px; height: 244px; object-fit: cover; border-radius: 20px; box-shadow: 0 20px 32px rgba(23,49,39,0.18); }
.book-info { flex: 1; display: flex; flex-direction: column; }
.title { margin: 12px 0 15px 0; font-size: clamp(2rem, 4vw, 2.8rem); color: var(--text-primary); line-height: 1.12; letter-spacing: -0.04em; }
.author-row { display: flex; align-items: center; flex-wrap: wrap; gap: 12px; margin-bottom: 25px; color: var(--text-secondary); }
.author { font-size: 16px; font-weight: 600; }
.tag-badge, .heat-badge { font-size: 12px; padding: 8px 14px; border-radius: 999px; background: rgba(255,255,255,0.84); color: var(--text-secondary); border: 1px solid var(--line-soft); }
.heat-badge { background: rgba(201, 107, 44, 0.1); color: var(--highlight); }

.desc-box { background: rgba(255,255,255,0.74); padding: 18px 20px; border-radius: 22px; border: 1px solid var(--line-soft); flex: 1; transition: all 0.3s; position: relative; }
.desc-box.is-editing { background: #fff; border-color: rgba(41,95,78,0.22); box-shadow: 0 0 0 4px rgba(41,95,78,0.08); }
.desc-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 10px; }
.desc-title { margin: 0; font-size: 16px; color: var(--accent); }
.desc-content { line-height: 1.8; color: var(--text-secondary); margin: 0; font-size: 14px; text-align: justify; white-space: pre-wrap; }
.edit-btns { display: flex; gap: 8px; }
:deep(.desc-editor ) { padding: 0; border: none; background: transparent; box-shadow: none; font-size: 14px; line-height: 1.8; color: #333; }

.catalog-header { display: flex; justify-content: space-between; align-items: center; border-bottom: 1px solid var(--line-soft); padding-bottom: 16px; margin-bottom: 20px; }
.catalog-title { margin: 0; font-size: 22px; color: var(--text-primary); }
.header-actions { display: flex; align-items: center; gap: 15px; }
.tip { font-size: 12px; color: var(--text-tertiary); }

.volume-group { margin-bottom: 25px; border: 1px solid var(--line-soft); border-radius: 22px; overflow: hidden; background: rgba(255,255,255,0.76); }
.volume-bar { background: rgba(41,95,78,0.08); padding: 14px 20px; display: flex; justify-content: space-between; align-items: center; border-bottom: 1px solid rgba(41,95,78,0.08); }
.volume-info-left{
  display: flex;
  align-items: center;
  gap: 12px;
}
.volume-name { font-weight: 700; color: var(--text-primary); font-size: 15px; }
.chapter-list { background: #fff; }
.chapter-item { padding: 14px 20px; display: flex; justify-content: space-between; align-items: center; color: var(--text-secondary); font-size: 14px; border-bottom: 1px solid rgba(23,49,39,0.05); cursor: default; }
.chapter-item:last-child { border-bottom: none; }
.chapter-item:hover { background-color: rgba(248,250,247,0.8); }
.chap-left { display: flex; align-items: center; gap: 10px; }
.vol-left {display: flex; align-items: center; gap: 10px; }
.edit-icon { cursor: pointer; color: var(--text-tertiary); transition: color 0.2s; }
.edit-icon:hover { color: var(--accent); }
.no-chap { padding: 20px; text-align: center; color: var(--text-tertiary); font-size: 13px; font-style: italic; }

.writer-header { margin-bottom: 15px; display: flex; align-items: center; gap: 10px; }
.writer-header label { font-weight: bold; width: 80px; }
.writer-content { position: relative; }
:deep(.el-textarea__inner) { font-size: 17px; line-height: 1.9; padding: 20px; font-family: "Source Han Serif SC", "STSong", serif; background-color: #fcfcfc; border-color: var(--line-soft); border-radius: 18px; }
:deep(.el-textarea__inner:focus) { border-color: rgba(41,95,78,0.22); background-color: #fff; box-shadow: 0 0 0 4px rgba(41,95,78,0.08); }
.word-counter { position: absolute; bottom: 10px; right: 20px; color: var(--text-tertiary); font-size: 12px; background: rgba(255,255,255,0.9); padding: 4px 8px; border-radius: 999px; box-shadow: 0 2px 8px rgba(0,0,0,0.05); }
.writer-footer { display: flex; justify-content: space-between; align-items: center; width: 100%; }

@media (max-width: 820px) {
  .book-main-content {
    flex-direction: column;
  }

  .catalog-header,
  .writer-footer {
    flex-direction: column;
    align-items: flex-start;
    gap: 12px;
  }
}
</style>

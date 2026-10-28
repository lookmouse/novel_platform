<script setup>
import { ref, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Plus, Edit, Management, Reading, Bell, Document, View, Message, Timer } from '@element-plus/icons-vue'
import Header from '../components/Header.vue'
import UserProfile from '../components/UserProfile.vue'
import CreateBookModal from '../components/CreateBookModal.vue'
import AuditDiffDrawer from '../components/AuditDiffDrawer.vue' // ✅ 引入公共组件
import axios from "axios";
import { useUserStore } from "@/stores/user.js";

// --- 基础配置 ---
const router = useRouter()
const activeTab = ref('works') // 默认显示作品 Tab

// --- 站内信相关 ---
const showNotiDrawer = ref(false)
const notifications = ref([])
const unreadCount = ref(0) // 未读消息数

// --- 审核列表相关 ---
const auditList = ref([])
const auditPage = ref(1)
const auditPageSize = ref(10)
const auditTotal = ref(0)
const showDiffModal = ref(false)
const currentAuditTask = ref(null)

// --- 我的作品相关 ---
const myBooks = ref([])
const worksPage = ref(1)
const worksPageSize = ref(8)
const worksTotal = ref(0)
const showCreateModal = ref(false)

// Token 拦截
axios.interceptors.request.use(config => {
  const userStore = useUserStore()
  if (userStore.token) config.headers['Authorization'] = userStore.token
  return config
}, error => Promise.reject(error))

// =======================
// 1. 辅助函数与常量
// =======================
const TaskType = { NEW_BOOK: 1, NEW_VOLUME: 11, NEW_CHAPTER: 21, UPDATE_BOOK: 4, UPDATE_VOLUME: 14, UPDATE_CHAPTER: 24 }
// 状态映射：0-待审核(橙), 1-通过(绿), 2-驳回(红)
const AuditStatus = { PENDING: 0, PASS: 1, REJECT: 2 }

const getTypeTag = (type) => type%10 === 1 ? 'primary' : 'success'
const getTypeText = (type) => {
  const map = {
    [TaskType.NEW_BOOK]: '新书入库',
    [TaskType.NEW_VOLUME]: '新卷创建',
    [TaskType.NEW_CHAPTER]: '新章创建',
    [TaskType.UPDATE_BOOK]: '书籍修改',
    [TaskType.UPDATE_VOLUME]: '卷修改',
    [TaskType.UPDATE_CHAPTER]: '章节修改'
  }
  return map[type] || '未知类型'
}
const getStatusTag = (status) => {
  const map = {
    [AuditStatus.PENDING]: { type: 'warning', text: '待审核' },
    [AuditStatus.PASS]:    { type: 'success', text: '已通过' },
    [AuditStatus.REJECT]:  { type: 'danger',  text: '未通过' }
  }
  return map[status] || { type: 'info', text: '未知' }
}

const safeParse = (jsonStr) => {
  try { return JSON.parse(jsonStr) } catch (e) { return {} }
}

// =======================
// 2. API 请求逻辑
// =======================

// 获取我的作品
const fetchMyBooks = async () => {
  try {
    const res = await axios.get('/api/bff_user/author/get_author_books', {
      params: { page_index: worksPage.value, page_size: worksPageSize.value,showAll: 1 }
    })
    if (res.data.code === 0) {
      myBooks.value = res.data.data.books || []
      worksTotal.value = Number(res.data.data.total) || 0
    }
  } catch (e) {}
}

// 获取我的审核任务 (最近50条)
const fetchAuditTasks = async () => {
  try {
    const res = await axios.get('/api/bff_user/admin/get_audit_tasks', {
      params: { page_index: auditPage.value, page_size: auditPageSize.value }
    })
    if (res.data.code === 0) {
      auditList.value = res.data.data.tasks || []
      auditTotal.value = Number(res.data.data.total) || 0
    }
  } catch (e) { ElMessage.error('加载审核记录失败') }
}

// 获取站内信
const fetchNotifications = async () => {
  try {
    const res = await axios.get('/api/bff_user/author/get_notifications')
    if (res.data.code === 0) {
      notifications.value = res.data.data.notifications || []
      unreadCount.value = res.data.data.unread_num
    }
  } catch (e) {}
}

// 标记已读
const handleReadMsg = async (msg) => {
  if (msg.is_read === 1) return
  try {
    await axios.post('/api/bff_user/author/read_notification', { notification_id: msg.id })
    msg.is_read = 1
    unreadCount.value = Math.max(0, unreadCount.value - 1)
  } catch (e) {}
}

// =======================
// 3. 交互逻辑
// =======================
const handlePublish = () => showCreateModal.value = true
const onBookCreated = () => { worksPage.value = 1; fetchMyBooks(); activeTab.value = 'audit'; fetchAuditTasks() } // 创建完跳转到审核列表
const goToManage = (id) => router.push(`/author/book/${id}`)

// 打开 Diff 弹窗
const handleViewDiff = (row) => {
  currentAuditTask.value = row
  showDiffModal.value = true
}

const openNotiCenter = () => {
  showNotiDrawer.value = true
  fetchNotifications()
}

onMounted(() => {
  fetchMyBooks()
  fetchAuditTasks()
  fetchNotifications()
})
</script>

<template>
  <div class="workspace-layout workspace-shell">
    <Header mode="workspace" />

    <div class="workspace-container workspace-main">
      <div class="author-layout-wrapper">
        <aside class="sidebar">
          <UserProfile />
        </aside>

        <div class="main-panel">
          <section class="overview-banner">
            <div>
              <h1 class="panel-hero-title">作者工作台</h1>
              <p class="panel-hero-subtitle">管理作品、查看审核进度、处理站内通知。</p>
            </div>
            <div class="overview-stats">
              <div class="overview-stat">
                <span>作品数</span>
                <strong>{{ worksTotal }}</strong>
              </div>
              <div class="overview-stat">
                <span>审核记录</span>
                <strong>{{ auditTotal }}</strong>
              </div>
              <div class="overview-stat">
                <span>未读通知</span>
                <strong>{{ unreadCount }}</strong>
              </div>
            </div>
          </section>

          <div class="panel-header">
            <div class="header-left">
              <el-icon class="header-icon" :size="24" color="#409EFF"><Management /></el-icon>
              <span class="header-title">作者工作台</span>
            </div>

            <div class="header-right">
              <div class="noti-bell-wrapper" @click="openNotiCenter">
                <el-badge :value="unreadCount" :max="99" :hidden="unreadCount === 0" class="custom-badge">
                  <el-icon :size="22" color="#606266"><Bell /></el-icon>
                </el-badge>
              </div>

              <el-button type="primary" size="large" :icon="Plus" round class="create-btn" @click="handlePublish">
                发布新书
              </el-button>
            </div>
          </div>

          <el-tabs v-model="activeTab" class="workspace-tabs">

            <el-tab-pane label="我的作品" name="works">
              <div class="books-grid">
                <div v-for="book in myBooks" :key="book.book_id" class="book-card" @click="goToManage(book.book_id)">
                  <div class="cover-wrapper">
                    <img :src="book.cover_uri" class="book-cover" alt="封面" />
                    <div class="cover-overlay"><el-icon><Edit /></el-icon></div>
                  </div>
                  <div class="book-info">
                    <div class="info-top">
                      <h3 class="book-title">{{ book.book_name }}</h3>
                      <div class="status-row">
                        <el-tag :type="book.status === 1 ? 'success' : (book.status === 2 ? 'danger' : 'warning')" size="small" effect="plain">
                          {{ book.status === 1? '已发布' : (book.status === 2 ? '驳回' : '待审核') }}
                        </el-tag>
                      </div>
                      <div class="category-row">分类：{{ book.category|| '无' }}</div>
                    </div>
                    <div class="info-bottom">
                      <div class="heat-row"><el-icon color="#F56C6C"><Reading /></el-icon> {{ book.heat }}</div>
                      <div class="time-row">{{ book.updated_at ? book.updated_at.substring(0, 10) : '刚刚' }}</div>
                    </div>
                  </div>
                </div>
                <div v-if="myBooks.length === 0" class="empty-state">
                  <el-empty description="暂无作品"><el-button type="primary" @click="handlePublish">创建第一本</el-button></el-empty>
                </div>
              </div>
              <div class="pagination-wrapper" v-if="worksTotal > 0">
                <el-pagination background layout="prev, pager, next" :total="worksTotal" :page-size="worksPageSize" v-model:current-page="worksPage" @current-change="fetchMyBooks" />
              </div>
            </el-tab-pane>

            <el-tab-pane label="提交的审核任务" name="audit">
              <el-table :data="auditList" style="width: 100%" size="large" :header-cell-style="{background:'#f9fafc'}">

                <el-table-column label="类型" min-width="180" align="center">
                  <template #default="{ row }">
                    <el-tag :type="getTypeTag(row.task_type)" effect="plain">
                      {{ getTypeText(row.task_type) }}
                    </el-tag>
                  </template>
                </el-table-column>

                <el-table-column label="任务ID" min-width="200" align="left">
                  <template #default="{ row }">
                    <div class="content-title-cell">
                      <span class="task-id">TaskID: {{ row.task_id }}</span>
                    </div>
                  </template>
                </el-table-column>

                <el-table-column prop="created_at" label="提交时间" min-width="180" align="center">
                  <template #default="{ row }">
                    <div class="time-cell">
                      <el-icon style="margin-right: 4px"><Timer /></el-icon>
                      <span>{{ row.created_at }}</span>
                    </div>
                  </template>
                </el-table-column>

                <el-table-column label="状态" min-width="180" align="center">
                  <template #default="{ row }">
                    <el-tag :type="getStatusTag(row.status).type" effect="dark" size="small">
                      {{ getStatusTag(row.status).text }}
                    </el-tag>
                  </template>
                </el-table-column>

                <el-table-column label="操作" min-width="180" align="center">
                  <template #default="{ row }">
                    <el-button type="primary" link :icon="View" @click="handleViewDiff(row)">
                      查看Diff
                    </el-button>
                  </template>
                </el-table-column>

                <template #empty>
                  <el-empty description="暂无提交记录" :image-size="80" />
                </template>
              </el-table>

              <div class="pagination-wrapper">
                <el-pagination
                    background
                    layout="prev, pager, next"
                    :total="auditTotal"
                    :page-size="auditPageSize"
                    v-model:current-page="auditPage"
                    @current-change="fetchAuditTasks"
                />
              </div>
            </el-tab-pane>

          </el-tabs>
        </div>
      </div>
    </div>

    <CreateBookModal v-model:visible="showCreateModal" @success="onBookCreated" />

    <AuditDiffDrawer
        v-model:visible="showDiffModal"
        :task="currentAuditTask"
        mode="read"
    />

    <el-drawer v-model="showNotiDrawer" title="消息通知" size="400px" append-to-body>
      <div class="noti-list">
        <div
            v-for="msg in notifications"
            :key="msg.id"
            class="noti-item"
            :class="{ 'is-read': msg.is_read === 1 }"
            @click="handleReadMsg(msg)"
        >
          <div class="noti-icon">
            <div class="dot" v-if="msg.is_read === 0"></div>
            <el-icon v-else color="#ccc"><Message /></el-icon>
          </div>
          <div class="noti-content">
            <div class="noti-top">
              <span class="noti-title">{{ msg.title || '系统通知' }}</span>
              <span class="noti-time">{{ msg.created_at ? msg.created_at.substring(5, 16) : '' }}</span>
            </div>
            <div class="noti-body">{{ msg.content }}</div>
          </div>
        </div>
        <el-empty v-if="notifications.length === 0" description="暂无消息" />
      </div>
    </el-drawer>

  </div>
</template>

<style scoped>
.workspace-layout { display: flex; flex-direction: column; min-height: 100vh; width: 100%; }
.workspace-container { flex: 1; width: 100%; overflow-y: auto; }
.author-layout-wrapper { display: flex; gap: 24px; width: 100%; min-width: 0; align-items: flex-start; }
.sidebar { width: 280px; flex-shrink: 0; }
.main-panel {
  flex: 1;
  min-width: 0;
  background: linear-gradient(180deg, rgba(255, 255, 255, 0.92), rgba(248, 250, 247, 0.86));
  border: 1px solid var(--line-soft);
  border-radius: 28px;
  box-shadow: var(--shadow-md);
  padding: 30px 34px;
  min-height: 600px;
  display: flex;
  flex-direction: column;
  backdrop-filter: blur(18px);
}

.overview-banner {
  display: flex;
  justify-content: space-between;
  gap: 20px;
  padding: 24px;
  margin-bottom: 20px;
  border-radius: 24px;
  background:
    linear-gradient(135deg, rgba(246, 236, 223, 0.92), rgba(255, 255, 255, 0.78)),
    linear-gradient(180deg, rgba(255,255,255,0.2), transparent);
  border: 1px solid rgba(201, 107, 44, 0.12);
}

.panel-hero-title {
  margin: 12px 0 0;
  font-size: clamp(2rem, 3vw, 2.6rem);
  line-height: 1.1;
  color: var(--text-primary);
}

.panel-hero-subtitle {
  margin: 12px 0 0;
  max-width: 560px;
  color: var(--text-secondary);
  line-height: 1.75;
}

.overview-stats {
  display: grid;
  grid-template-columns: repeat(3, minmax(120px, 1fr));
  gap: 12px;
  min-width: 380px;
}

.overview-stat {
  padding: 16px 18px;
  border-radius: 18px;
  background: rgba(255, 255, 255, 0.72);
  border: 1px solid var(--line-soft);
}

.overview-stat span {
  display: block;
  font-size: 0.9rem;
  color: var(--text-tertiary);
}

.overview-stat strong {
  display: block;
  margin-top: 10px;
  font-size: 1.8rem;
  color: var(--text-primary);
}

.panel-header { display: flex; justify-content: space-between; align-items: center; gap: 16px; margin-bottom: 10px; }
.header-left { display: flex; align-items: center; gap: 12px; }
.header-title { font-size: 22px; font-weight: 700; color: var(--text-primary); }
.header-right { display: flex; align-items: center; gap: 14px; flex-shrink: 0; }

.noti-bell-wrapper { cursor: pointer; padding: 10px; border-radius: 50%; transition: background 0.3s, transform 0.2s; display: flex; align-items: center; background: rgba(255,255,255,0.78); border: 1px solid var(--line-soft); }
.noti-bell-wrapper:hover { background: #fff; transform: translateY(-1px); }
.custom-badge :deep(.el-badge__content) { border: none; }

.workspace-tabs { flex: 1; display: flex; flex-direction: column; }
.workspace-tabs :deep(.el-tabs__header) { margin-bottom: 18px; }
.workspace-tabs :deep(.el-tabs__nav-wrap) { padding: 8px; border-radius: 18px; background: rgba(255,255,255,0.72); border: 1px solid var(--line-soft); }
.workspace-tabs :deep(.el-tabs__nav-wrap::after) { display: none; }
.workspace-tabs :deep(.el-tabs__active-bar) { display: none; }
.workspace-tabs :deep(.el-tabs__item) { height: 46px; border-radius: 14px; font-size: 15px; font-weight: 700; color: var(--text-tertiary); }
.workspace-tabs :deep(.el-tabs__item.is-active) { background: #fff; color: var(--text-primary); box-shadow: var(--shadow-sm); }

.content-title-cell { display: flex; flex-direction: column; }
.task-id { font-size: 13px; color: var(--text-primary); font-family: monospace; margin-bottom: 2px; }
.main-title { font-weight: 500; color: #303133; }
.time-cell { display: flex; align-items: center; justify-content: center; gap: 4px; color: var(--text-secondary); white-space: nowrap; }
.pagination-wrapper { margin-top: 20px; display: flex; justify-content: flex-end; padding-top: 20px; border-top: 1px solid var(--line-soft); }

.noti-item { display: flex; gap: 12px; padding: 15px; border-bottom: 1px solid var(--line-soft); cursor: pointer; transition: background 0.2s; border-radius: 16px; }
.noti-item:hover { background: rgba(248,250,247,0.8); }
.noti-item.is-read { opacity: 0.6; }
.noti-icon { padding-top: 5px; width: 20px; display: flex; justify-content: center; }
.dot { width: 8px; height: 8px; background: #f56c6c; border-radius: 50%; }
.noti-content { flex: 1; display: flex; flex-direction: column; gap: 6px; }
.noti-top { display: flex; justify-content: space-between; }
.noti-title { font-weight: 600; font-size: 14px; color: var(--text-primary); }
.noti-time { font-size: 12px; color: var(--text-tertiary); }
.noti-body { background: rgba(248,250,247,0.92); padding: 10px; border-radius: 12px; font-size: 13px; color: var(--text-secondary); line-height: 1.6; white-space: pre-wrap; }

.books-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(320px, 1fr)); gap: 30px; margin-top: 20px; }
.book-card { background: rgba(255,255,255,0.84); border: 1px solid var(--line-soft); border-radius: 22px; padding: 16px; display: flex; gap: 16px; cursor: pointer; transition: all 0.3s ease; position: relative; overflow: hidden; box-shadow: var(--shadow-sm); }
.book-card:hover { transform: translateY(-4px); box-shadow: var(--shadow-md); border-color: rgba(41,95,78,0.18); }
.cover-wrapper { position: relative; width: 96px; height: 132px; border-radius: 14px; overflow: hidden; box-shadow: 0 12px 20px rgba(23,49,39,0.14); flex-shrink: 0; }
.book-cover { width: 100%; height: 100%; object-fit: cover; transition: transform 0.3s; }
.cover-overlay { position: absolute; top: 0; left: 0; width: 100%; height: 100%; background: rgba(0, 0, 0, 0.4); display: flex; justify-content: center; align-items: center; opacity: 0; transition: opacity 0.3s; color: white; font-size: 24px; }
.book-card:hover .cover-overlay { opacity: 1; }
.book-card:hover .book-cover { transform: scale(1.1); }
.book-info { flex: 1; display: flex; flex-direction: column; justify-content: space-between; padding: 2px 0; }
.info-top { display: flex; flex-direction: column; gap: 6px; }
.book-title { margin: 0; font-size: 18px; font-weight: 700; color: var(--text-primary); line-height: 1.4; overflow: hidden; text-overflow: ellipsis; display: -webkit-box; -webkit-line-clamp: 1; -webkit-box-orient: vertical; margin-bottom: 2px; }
.status-row { display: flex; align-items: center; }
.category-row { font-size: 14px; color: var(--text-secondary); }
.info-bottom { display: flex; justify-content: space-between; align-items: flex-end; padding-top: 6px; }
.heat-row { display: flex; align-items: center; gap: 6px; color: var(--text-secondary); font-size: 14px; font-weight: 500; line-height: 1; }
.time-row { font-size: 12px; color: var(--text-tertiary); }

@media (max-width: 1120px) {
  .author-layout-wrapper {
    flex-direction: column;
  }

  .sidebar {
    width: 100%;
  }

  .overview-banner {
    flex-direction: column;
  }

  .overview-stats {
    min-width: 0;
  }

  .panel-header {
    flex-wrap: wrap;
  }

  .header-right {
    width: 100%;
    justify-content: flex-end;
  }
}

@media (max-width: 760px) {
  .main-panel {
    padding: 20px;
  }

  .overview-stats {
    grid-template-columns: 1fr;
  }

  .header-right {
    justify-content: stretch;
  }

  .header-right :deep(.el-button) {
    width: 100%;
  }
}
</style>

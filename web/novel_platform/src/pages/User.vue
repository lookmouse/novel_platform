<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import axios from 'axios'
import { ElMessage } from 'element-plus'
import UserProfile from '../components/UserProfile.vue'
import Header from '../components/Header.vue'
import { useUserStore } from "@/stores/user.js";
import authRequest from '../utils/auth_request.js' // 注意修正拼写 authRequet -> authRequest

const router = useRouter()

// 当前激活的 Tab
const activeTab = ref('history')

// 数据列表
const historyList = ref([])
const favoriteList = ref([])
const loading = ref(false)

// 分页相关
const currentPage = ref(1)
const pageSize = ref(10)
const totalHistory = ref(0)
const favoritePageSize = ref(20)
const favTotal = ref(0) // ✅ 新增：收藏总数

// 请求拦截器
axios.interceptors.request.use(config => {
  const userStore = useUserStore()
  if (userStore.token) {
    config.headers['Authorization'] = userStore.token
  }
  return config
}, error => Promise.reject(error))

// 1. 获取历史记录
const fetchHistory = async () => {
  loading.value = true
  try {
    const res = await axios.get('/api/bff_user/user/get_history_list', {
      params: { page_index: currentPage.value, page_size: pageSize.value }
    })
    if (res.data.code === 0) {
      historyList.value = res.data.data.list || []
      totalHistory.value = res.data.data.total
    } else {
      ElMessage.error(res.data.message)
    }
  } catch (err) {
    ElMessage.error('历史记录加载失败')
  } finally {
    loading.value = false
  }
}

// 2. ✅ 修改：获取收藏列表 (改为分页查询)
const fetchFavorites = async () => {
  loading.value = true
  try {
    // 假设后端接口支持 page_index 和 page_size，且返回结构包含 list 和 total
    const res = await authRequest.get("/api/bff_user/user/get_favorite_list", {
      params: {
        page_index: currentPage.value,
        page_size: favoritePageSize.value
      }
    })
    if (res.data.code === 0) {
      const data = res.data.data
      favoriteList.value = data.favorite_list || []
      //如果有 total 字段则使用，否则用列表长度兜底
      favTotal.value = data.total || favoriteList.value.length
    } else {
      ElMessage.error(res.data.message)
    }
  } catch (err) {
    console.error(err)
    ElMessage.error("收藏列表加载失败")
  } finally {
    loading.value = false
  }
}

// 统一数据入口
const fetchUserData = () => {
  if (activeTab.value === 'history') {
    fetchHistory()
  } else {
    fetchFavorites()
  }
}

// 切换 Tab
const switchTab = (tab) => {
  activeTab.value = tab
  currentPage.value = 1 // 切换 tab 重置页码
  fetchUserData()
}

// ✅ 修改：分页改变时，根据当前 Tab 决定调哪个接口
const handlePageChange = (page) => {
  currentPage.value = page
  if (activeTab.value === 'history') {
    fetchHistory()
  } else {
    fetchFavorites()
  }
}

const goToBook = (id) => router.push(`/book_detail/${id}`)
const continueRead = (bookId, chapterId) => {
  chapterId > 0 ? router.push(`/reader/${chapterId}`) : router.push(`/book_detail/${bookId}`)
}

onMounted(() => {
  fetchUserData()
})
</script>

<template>
  <div class="workspace-layout workspace-shell">
    <Header mode="workspace" />

    <div class="workspace-container workspace-main">
      <div class="user-dashboard-content">
        <aside class="sidebar">
          <UserProfile />
        </aside>

        <main class="main-content">
          <section class="dashboard-hero">
            <div>
              <h1 class="dashboard-title">个人阅读空间</h1>
              <p class="dashboard-subtitle">查看最近阅读、管理收藏书籍、延续你的阅读进度。</p>
            </div>
            <div class="hero-stats">
              <div class="hero-stat-card">
                <span>阅读记录</span>
                <strong>{{ totalHistory }}</strong>
              </div>
              <div class="hero-stat-card">
                <span>收藏书籍</span>
                <strong>{{ favTotal }}</strong>
              </div>
            </div>
          </section>

          <div class="tabs-header">
            <div class="tab-item" :class="{ active: activeTab === 'history' }" @click="switchTab('history')">🕒 最近阅读</div>
            <div class="tab-item" :class="{ active: activeTab === 'favorite' }" @click="switchTab('favorite')">⭐ 我的收藏</div>
          </div>

          <div class="tab-body" v-loading="loading">

            <div v-if="activeTab === 'history'" class="book-grid-container">
              <div v-if="historyList.length === 0" class="empty-state">暂无阅读记录</div>
              <div v-for="item in historyList" :key="item.id" class="history-card">
                <img :src="item.cover_uri" class="book-cover" @click="goToBook(item.book_id)" >
                <div class="book-info">
                  <div class="info-top-section">
                    <h4 class="book-title" @click="goToBook(item.book_id)" :title="item.book_title">
                      {{ item.book_title }}
                    </h4>
                    <div class="read-info-block">
                      <span class="info-label">读至</span>
                      <div class="info-content-timeline">
                        <div class="timeline-item volume-text" :title="item.volume_title">
                          <span class="tag">卷</span> <span class="text-truncate">第{{ item.volume_order_num }}卷 {{item.volume_title}}</span>
                        </div>
                        <div class="timeline-item chapter-text" :title="item.chapter_title">
                          <span class="tag">章</span> <span class="text-truncate">第{{item.chapter_order_num}}章 {{item.chapter_title}}</span>
                        </div>
                      </div>
                    </div>
                    <p class="read-time">上次阅读: {{ item.update_at }}</p>
                  </div>
                  <div class="info-bottom-section">
                    <div class="progress-wrapper">
                      <span class="progress-label">卷进度</span>
                      <div class="progress-bar-track"><div class="progress-fill" :style="{ width: item.progress + '%' }"></div></div>
                      <span class="progress-value">{{ item.progress }}%</span>
                    </div>
                    <button class="continue-btn" @click="continueRead(item.book_id, item.chapter_id)">继续阅读</button>
                  </div>
                </div>
              </div>
            </div>

            <div v-if="activeTab === 'favorite'" class="book-grid">
              <div v-if="favoriteList.length === 0" class="empty-state">暂无收藏书籍</div>

              <div v-for="book in favoriteList" :key="book.book_id" class="fav-card" @click="goToBook(book.book_id)">
                <div class="fav-cover-box">
                  <img :src="book.cover_uri" class="fav-cover">
                  <span class="category-badge" v-if="book.category">{{ book.category }}</span>
                </div>

                <div class="fav-info">
                  <h4 class="fav-title" :title="book.book_name">{{ book.book_name }}</h4>
                  <p class="fav-author">{{ book.author_name }}</p>
                  <p class="fav-update">上次更新时间:<br>
                    {{ book.updated_at }}</p>
                </div>
              </div>
            </div>

            <div class="pagination-container"
                 v-if="(activeTab === 'history' && historyList.length > 0) || (activeTab === 'favorite' && favoriteList.length > 0)">
              <el-pagination
                  background
                  layout="prev, pager, next"
                  :total="activeTab === 'history' ? totalHistory : favTotal"
                  :page-size="activeTab === 'history' ? pageSize : favoritePageSize"
                  :current-page="currentPage"
                  @current-change="handlePageChange"
              />
            </div>

          </div>
        </main>
      </div>
    </div>
  </div>
</template>

<style scoped>
.workspace-layout { display: flex; flex-direction: column; min-height: 100vh; width: 100%; }
.workspace-container { flex: 1; width: 100%; overflow-y: auto; }
.user-dashboard-content { display: flex; gap: 24px; min-width: 0; align-items: flex-start; }
.sidebar { width: 280px; flex-shrink: 0; }
.main-content {
  flex: 1;
  min-width: 0;
  padding: 30px;
  min-height: 500px;
  border-radius: 28px;
  background: linear-gradient(180deg, rgba(255, 255, 255, 0.9), rgba(248, 250, 247, 0.86));
  border: 1px solid var(--line-soft);
  box-shadow: var(--shadow-md);
  backdrop-filter: blur(18px);
}

.dashboard-hero {
  display: flex;
  justify-content: space-between;
  gap: 20px;
  padding: 24px;
  margin-bottom: 22px;
  border-radius: 24px;
  background:
    linear-gradient(135deg, rgba(23, 63, 52, 0.92), rgba(44, 106, 83, 0.82)),
    linear-gradient(180deg, rgba(255, 255, 255, 0.08), transparent);
  color: #fff;
}

.dashboard-title {
  margin: 12px 0 0;
  font-size: clamp(1.9rem, 3vw, 2.6rem);
  line-height: 1.1;
}

.dashboard-subtitle {
  margin: 12px 0 0;
  max-width: 560px;
  color: rgba(255, 255, 255, 0.78);
  line-height: 1.75;
}

.hero-stats {
  display: grid;
  grid-template-columns: repeat(2, minmax(140px, 1fr));
  gap: 12px;
  min-width: 320px;
}

.hero-stat-card {
  padding: 18px;
  border-radius: 20px;
  background: rgba(255, 255, 255, 0.12);
  border: 1px solid rgba(255, 255, 255, 0.12);
}

.hero-stat-card span {
  display: block;
  font-size: 0.9rem;
  color: rgba(255, 255, 255, 0.74);
}

.hero-stat-card strong {
  display: block;
  margin-top: 10px;
  font-size: 2rem;
}

.tabs-header {
  display: flex;
  gap: 12px;
  padding: 8px;
  border-radius: 18px;
  background: rgba(255, 255, 255, 0.7);
  border: 1px solid var(--line-soft);
  margin-bottom: 24px;
}

.tab-item {
  flex: 1;
  min-height: 48px;
  display: grid;
  place-items: center;
  border-radius: 14px;
  font-size: 15px;
  font-weight: 700;
  color: var(--text-tertiary);
  cursor: pointer;
  transition: all 0.24s ease;
}

.tab-item:hover,
.tab-item.active {
  color: var(--text-primary);
  background: #fff;
  box-shadow: var(--shadow-sm);
}

.book-grid-container { display: flex; flex-wrap: wrap; gap: 20px; }
.empty-state { width: 100%; text-align: center; color: var(--text-tertiary); padding: 56px 0; }
.history-card {
  width: calc(50% - 10px);
  display: flex;
  gap: 18px;
  padding: 18px;
  border-radius: 22px;
  background: rgba(255, 255, 255, 0.88);
  border: 1px solid var(--line-soft);
  box-sizing: border-box;
  box-shadow: var(--shadow-sm);
  transition: all 0.28s ease;
  align-items: flex-start;
  height: 208px;
}
.history-card:hover { transform: translateY(-3px); box-shadow: var(--shadow-md); }
.book-cover { width: 102px; height: 100%; object-fit: cover; border-radius: 14px; cursor: pointer; box-shadow: 0 12px 20px rgba(23,49,39,0.14); flex-shrink: 0; }
.book-info { flex: 1; display: flex; flex-direction: column; gap: 8px; height: 100%; justify-content: space-between; overflow: hidden; min-width: 0; }
.info-top-section { display: flex; flex-direction: column; gap: 5px; width: 100%; }
.book-title { margin: 0; font-size: 17px; font-weight: 700; color: var(--text-primary); cursor: pointer; line-height: 1.3; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.book-title:hover { color: var(--accent); }
.read-info-block { display: flex; align-items: flex-start; width: 100%; }
.info-label { font-size: 13px; color: var(--text-tertiary); margin-right: 10px; margin-top: 4px; flex-shrink: 0; }
.info-content-timeline { display: flex; flex-direction: column; gap: 4px; flex: 1; overflow: hidden; min-width: 0; }
.timeline-item { font-size: 13px; color: var(--text-secondary); display: flex; align-items: center; line-height: 1.5; width: 100%; }
.tag { display: inline-flex; align-items: center; justify-content: center; font-size: 11px; height: 20px; padding: 0 7px; border-radius: 999px; margin-right: 6px; font-weight: 700; flex-shrink: 0; }
.text-truncate { white-space: nowrap; overflow: hidden; text-overflow: ellipsis; flex: 1; }
.volume-text .tag { background-color: rgba(41, 95, 78, 0.12); color: var(--accent); }
.chapter-text .tag { background-color: rgba(201, 107, 44, 0.1); color: var(--highlight); }
.read-time { font-size: 12px; color: var(--text-tertiary); margin: 0; padding-left: 36px; white-space: nowrap; }
.info-bottom-section { display: flex; flex-direction: column; gap: 8px; margin-top: auto; }
.progress-wrapper { display: flex; align-items: center; }
.progress-label { font-size: 12px; color: var(--text-tertiary); margin-right: 8px; flex-shrink: 0; }
.progress-bar-track { flex: 1; height: 8px; background: rgba(23, 49, 39, 0.08); border-radius: 999px; overflow: hidden; }
.progress-fill { height: 100%; background: linear-gradient(90deg, var(--highlight), var(--accent)); border-radius: 999px; }
.progress-value { font-size: 12px; color: var(--accent); font-weight: 700; margin-left: 8px; width: 35px; text-align: right; flex-shrink: 0; }
.continue-btn { align-self: flex-start; min-height: 36px; padding: 0 16px; background: linear-gradient(135deg, var(--accent), var(--accent-strong)); border: none; color: #fff; border-radius: 999px; font-size: 12px; font-weight: 700; cursor: pointer; box-shadow: 0 10px 18px rgba(23, 63, 52, 0.18); transition: all 0.2s; white-space: nowrap; }
.continue-btn:hover { transform: translateY(-1px); box-shadow: 0 14px 20px rgba(23, 63, 52, 0.24); }

.pagination-container { width: 100%; display: flex; justify-content: center; margin-top: 24px; padding-top: 24px; border-top: 1px solid var(--line-soft); }

.book-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(180px, 1fr)); gap: 22px; }

.fav-card {
  width: 100%;
  padding: 14px;
  border-radius: 22px;
  background: rgba(255, 255, 255, 0.84);
  border: 1px solid var(--line-soft);
  box-shadow: var(--shadow-sm);
  cursor: pointer;
  transition: transform 0.28s ease, box-shadow 0.28s ease;
  display: flex;
  flex-direction: column;
}
.fav-card:hover { transform: translateY(-4px); box-shadow: var(--shadow-md); }

.fav-cover-box {
  position: relative;
  width: 100%;
  height: 240px;
  border-radius: 18px;
  overflow: hidden;
  box-shadow: 0 14px 24px rgba(23,49,39,0.14);
}

.fav-cover {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.category-badge {
  position: absolute;
  top: 12px;
  right: 12px;
  background: rgba(255, 255, 255, 0.9);
  color: white;
  color: var(--accent);
  font-size: 11px;
  padding: 5px 10px;
  border-radius: 999px;
  font-weight: 700;
  box-shadow: 0 8px 16px rgba(23,49,39,0.12);
}

.fav-info {
  margin-top: 14px;
  text-align: center;
}

.fav-title {
  margin: 0 0 5px;
  font-size: 15px;
  color: var(--text-primary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.fav-author {
  font-size: 12px;
  color: var(--text-secondary);
  margin: 0 0 4px;
}

.fav-update {
  font-size: 11px;
  color: var(--text-tertiary);
  margin: 0;
}

@media (max-width: 1080px) {
  .user-dashboard-content {
    flex-direction: column;
  }

  .sidebar {
    width: 100%;
  }

  .dashboard-hero {
    flex-direction: column;
  }

  .hero-stats {
    min-width: 0;
  }
}

@media (max-width: 760px) {
  .main-content {
    padding: 20px;
  }

  .history-card {
    width: 100%;
    height: auto;
  }
}
</style>

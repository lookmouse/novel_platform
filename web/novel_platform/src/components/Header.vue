<script setup>
import { ref, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useUserStore } from '../stores/user'
import { Search, Loading } from '@element-plus/icons-vue'
import axios from "axios"; // 引入图标
import Modal from './Modal.vue'
import LogoutConfirmCard from './LogoutConfirmCard.vue'

const router = useRouter()
const route = useRoute()
const userStore = useUserStore()

// 接收 props
const props = defineProps({
  mode: {
    type: String,
    default: 'home',
    validator: (value) => ['home', 'workspace'].includes(value)
  }
})

// ==========================================
// 🔍 核心逻辑：搜索框显示控制
// ==========================================
const shouldShowSearch = computed(() => {
  // 1. 获取当前路径
  const currentPath = route.path

  // 2. 核心判断：是否为主页
  const isHomePage = currentPath === '/' || currentPath === '/main'

  // 3. 核心判断：是否为书籍详情页
  // 注意：只要路径包含 '/book_detail' 即可，不要写死 '/book_detail/'
  // 这样能兼容 /book_detail/123 这种情况
  const isBookDetail = currentPath.includes('/book_detail')

  // 4. 最终决定：只要是 主页 或 详情页，就显示！
  // 即使 mode 是 workspace，只要是详情页，我们也让它显示。
  return isHomePage || isBookDetail
})

// ==========================================
// 🔎 核心逻辑：搜索功能实现
// ==========================================
const searchKeyword = ref('')
const searchResults = ref([])
const showPopover = ref(false)
const loading = ref(false)
const showLogoutModal = ref(false)
let debounceTimer = null

const handleInput = () => {
  if (!searchKeyword.value.trim()) {
    searchResults.value = []
    showPopover.value = false
    return
  }
  if (debounceTimer) clearTimeout(debounceTimer)

  // 防抖 300ms
  debounceTimer = setTimeout(async () => {
    loading.value = true
    showPopover.value = true
    try {
       const res = await axios.get('/api/bff_user/search_books', { params: { keyword: searchKeyword.value } })
       if (res.data.code === 0) {
          searchResults.value = res.data.data.list|| []
      }
    } catch (e) {
      console.error(e)
    } finally {
      loading.value = false
    }
  }, 300)
}

const goToBook = (bookId) => {
  showPopover.value = false
  router.push(`/book_detail/${bookId}`)
}

// ==========================================
// 原有导航逻辑
// ==========================================
const goHome = () => router.push('/')

const handleLogout = () => {
  showLogoutModal.value = true
}

const closeLogoutModal = () => {
  showLogoutModal.value = false
}

const confirmLogout = () => {
  userStore.logout()
  showLogoutModal.value = false
  router.push('/')
}

const handleDashboardClick = () => {
  const type = userStore.userInfo?.type || 'user'
  if (type === 'author') router.push('/author')
  else if (type === 'admin') router.push('/admin')
  else router.push('/user')
}
</script>

<template>
  <header class="main-header">
    <div class="logo">
      <a href="#" @click.prevent="goHome">漫插书城</a>
      <span v-if="mode === 'workspace'" class="sub-logo-text">创作与管理空间</span>
    </div>

    <div class="search-section" v-if="shouldShowSearch">
      <el-popover
          v-model:visible="showPopover"
          placement="bottom-start"
          :width="420"
          trigger="manual"
          popper-class="search-popover-custom"
          :offset="10"
      >
        <template #reference>
          <el-input
              v-model="searchKeyword"
              placeholder="搜书名 / 作者..."
              class="header-search-input"
              :prefix-icon="Search"
              clearable
              @input="handleInput"
              @focus="handleInput"
              @blur="setTimeout(() => showPopover = false, 200)"
          />
        </template>

        <div class="search-dropdown">
          <div v-if="loading" class="status-tip"><el-icon class="is-loading"><Loading /></el-icon> 搜索中...</div>
          <ul v-else-if="searchResults.length > 0" class="result-list">
            <li v-for="book in searchResults" :key="book.book_id" class="result-item" @click="goToBook(book.book_id)">
              <img :src="book.cover_uri" class="item-cover" alt="cover">
              <div class="item-info">
                <div class="item-title" v-html="book.book_name"></div>
                <div class="item-meta">
                  <span class="item-author">@{{ book.author_name }}</span>
                  <span class="item-tag">{{ book.category }}</span>
                </div>
              </div>
            </li>
          </ul>
          <div v-else class="status-tip empty">未找到相关书籍</div>
        </div>
      </el-popover>
    </div>

    <nav class="user-nav">
      <template v-if="!userStore.isLoggedIn && mode === 'home'">
        <a href="#" @click.prevent="userStore.openLoginModal('login')" class="nav-link">登录</a>
        <a href="#" @click.prevent="userStore.openLoginModal('register')" class="nav-link">注册</a>
      </template>

      <template v-else>
        <span class="welcome-msg">欢迎，{{ userStore.userInfo?.name || '书友' }}</span>

        <template v-if="mode === 'home'">
          <button class="dashboard-btn" @click="handleDashboardClick">
            {{ userStore.userInfo?.type === 'author' ? '作者专区' : (userStore.userInfo?.type === 'admin' ? '审核后台' : '个人中心') }}
          </button>
          <a href="#" @click.prevent="handleLogout" class="nav-link logout-btn">退出登录</a>
        </template>

        <template v-else-if="mode === 'workspace'">
          <button class="dashboard-btn" @click="goHome">
            返回首页
          </button>
        </template>
      </template>
    </nav>
  </header>

  <Modal v-if="showLogoutModal" variant="bare" @close="closeLogoutModal">
    <LogoutConfirmCard
      :user-name="userStore.userInfo?.name || '书友'"
      @cancel="closeLogoutModal"
      @confirm="confirmLogout"
    />
  </Modal>
</template>

<style scoped>
.main-header {
  display: flex;
  align-items: center;
  gap: 24px;
  width: min(calc(100% - 32px), var(--content-width));
  margin: 16px auto 0;
  padding: 0 24px;
  min-height: 78px;
  position: sticky;
  top: 12px;
  z-index: 1000;
  background:
    linear-gradient(135deg, rgba(255, 255, 255, 0.92), rgba(246, 249, 244, 0.84));
  border: 1px solid rgba(23, 49, 39, 0.08);
  border-radius: 24px;
  backdrop-filter: blur(24px);
  box-shadow: 0 20px 45px rgba(23, 49, 39, 0.1);
}

.logo a {
  font-family: "Source Han Serif SC", "STSong", serif;
  font-size: 1.9rem;
  font-weight: 700;
  letter-spacing: 0.08em;
  text-decoration: none;
  color: var(--text-primary);
}

.logo {
  display: flex;
  align-items: baseline;
  gap: 14px;
  flex-shrink: 0;
}

.sub-logo-text {
  color: var(--text-tertiary);
  font-size: 0.9rem;
  letter-spacing: 0.08em;
}

.search-section {
  flex: 1;
  display: flex;
  justify-content: center;
  min-width: 0;
}

.header-search-input {
  width: min(420px, 100%);
  transition: transform 0.3s ease, width 0.3s ease;
}

.header-search-input:focus-within {
  transform: translateY(-1px);
}

:deep(.el-input__wrapper) {
  min-height: 48px;
  border-radius: 999px;
  background: rgba(244, 247, 242, 0.9);
  border: 1px solid transparent;
  font-size: 15px;
  box-shadow: inset 0 0 0 1px transparent !important;
  transition: background 0.2s ease, border-color 0.2s ease, box-shadow 0.2s ease !important;
}

:deep(.el-input__wrapper:hover) {
  background: rgba(255, 255, 255, 0.96);
}

:deep(.el-input__wrapper.is-focus) {
  background: #fff;
  border-color: rgba(41, 95, 78, 0.28);
  box-shadow: 0 0 0 4px rgba(41, 95, 78, 0.1) !important;
}

:deep(.el-input__inner) {
  color: var(--text-primary);
}

:deep(.el-input__prefix-inner) {
  font-size: 18px;
  color: var(--text-tertiary);
}

.user-nav {
  display: flex;
  align-items: center;
  gap: 14px;
  flex-shrink: 0;
  margin-left: auto;
}

.welcome-msg {
  padding: 0 6px;
  font-size: 1rem;
  font-weight: 600;
  color: var(--text-secondary);
  white-space: nowrap;
}

.nav-link {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 42px;
  padding: 0 16px;
  border-radius: 999px;
  font-size: 0.96rem;
  font-weight: 600;
  color: var(--text-secondary);
  text-decoration: none;
  transition: background 0.24s ease, color 0.24s ease, transform 0.24s ease;
}

.nav-link:hover {
  background: rgba(255, 255, 255, 0.78);
  color: var(--text-primary);
  transform: translateY(-1px);
}

.logout-btn {
  color: #9a5a50 !important;
}

.logout-btn:hover {
  color: #8d392d !important;
  background: rgba(239, 68, 68, 0.08);
}

.dashboard-btn {
  min-height: 44px;
  padding: 0 18px;
  border: none;
  border-radius: 999px;
  background: linear-gradient(135deg, var(--accent), var(--accent-strong));
  color: #fff;
  font-size: 0.95rem;
  font-weight: 700;
  cursor: pointer;
  box-shadow: 0 12px 24px rgba(23, 63, 52, 0.24);
  transition: transform 0.24s ease, box-shadow 0.24s ease, filter 0.24s ease;
  white-space: nowrap;
}

.dashboard-btn:hover {
  transform: translateY(-2px);
  box-shadow: 0 16px 28px rgba(23, 63, 52, 0.3);
  filter: saturate(1.04);
}

@media (max-width: 980px) {
  .main-header {
    width: calc(100% - 20px);
    margin-top: 10px;
    padding: 14px 18px;
    min-height: 0;
    flex-wrap: wrap;
  }

  .search-section {
    order: 3;
    width: 100%;
    justify-content: stretch;
  }

  .header-search-input {
    width: 100%;
  }

  .user-nav {
    margin-left: 0;
  }
}

@media (max-width: 640px) {
  .logo {
    width: 100%;
    justify-content: space-between;
  }

  .logo a {
    font-size: 1.55rem;
  }

  .sub-logo-text {
    display: none;
  }

  .user-nav {
    width: 100%;
    justify-content: flex-end;
    flex-wrap: wrap;
  }

  .welcome-msg {
    width: 100%;
    padding: 0;
    text-align: right;
  }
}
</style>

<style>
.search-popover-custom {
  padding: 0 !important;
  border-radius: 20px !important;
  overflow: hidden;
  box-shadow: 0 22px 48px rgba(23, 49, 39, 0.16) !important;
  border: 1px solid rgba(23, 49, 39, 0.08) !important;
  background: rgba(255, 255, 255, 0.95) !important;
  backdrop-filter: blur(18px);
}

.search-dropdown {
  max-height: 400px;
  overflow-y: auto;
}

.search-dropdown::-webkit-scrollbar {
  width: 6px;
}

.search-dropdown::-webkit-scrollbar-thumb {
  background: rgba(23, 49, 39, 0.16);
  border-radius: 999px;
}

.result-list {
  list-style: none;
  padding: 6px;
  margin: 0;
}

.result-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px;
  margin: 4px 0;
  border-radius: 16px;
  cursor: pointer;
  transition: background 0.2s, transform 0.2s;
}

.result-item:hover {
  background: rgba(232, 240, 235, 0.84);
  transform: translateY(-1px);
}

.item-cover {
  width: 46px;
  height: 64px;
  object-fit: cover;
  border-radius: 8px;
  box-shadow: 0 10px 16px rgba(23, 49, 39, 0.14);
}

.item-info {
  flex: 1;
  display: flex;
  flex-direction: column;
}

.item-title {
  margin-bottom: 4px;
  color: var(--text-primary);
  font-size: 15px;
  font-weight: 700;
}

.item-meta {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  color: var(--text-tertiary);
  font-size: 12px;
}

.item-tag {
  padding: 3px 8px;
  border-radius: 999px;
  background: rgba(41, 95, 78, 0.1);
  color: var(--accent);
}

.status-tip {
  padding: 24px;
  text-align: center;
  color: var(--text-tertiary);
  font-size: 13px;
}
</style>

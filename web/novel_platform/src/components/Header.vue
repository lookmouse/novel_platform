<script setup>
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { RouterLink, useRouter, useRoute } from 'vue-router'
import { useUserStore } from '../stores/user'
import { Search, Loading } from '@element-plus/icons-vue'
import axios from 'axios'
import BookCover from './BookCover.vue'
import Modal from './Modal.vue'
import LogoutConfirmCard from './LogoutConfirmCard.vue'

const router = useRouter()
const route = useRoute()
const userStore = useUserStore()

defineProps({
  mode: {
    type: String,
    default: 'home',
    validator: (value) => ['home', 'workspace'].includes(value)
  }
})

const shouldShowSearch = computed(() => route.name === 'main' || route.name === 'book-detail')
const searchInput = ref(null)
const searchKeyword = ref('')
const searchResults = ref([])
const showPopover = ref(false)
const searchState = ref('idle')
const showLogoutModal = ref(false)
let debounceTimer
let searchRequest

function cancelSearch() {
  clearTimeout(debounceTimer)
  searchRequest?.abort()
}

function closeSearch() {
  cancelSearch()
  showPopover.value = false
}

function handleInput() {
  const keyword = searchKeyword.value.trim()
  if (!keyword) {
    closeSearch()
    return
  }

  cancelSearch()
  const controller = new AbortController()
  searchRequest = controller
  showPopover.value = true
  searchResults.value = []
  searchState.value = 'loading'
  debounceTimer = setTimeout(async () => {
    try {
      const { data } = await axios.get('/api/bff_user/search_books', {
        params: { keyword },
        signal: controller.signal,
      })
      if (controller.signal.aborted) return
      if (data.code !== 0) throw new Error(data.message)
      searchResults.value = data.data?.list || []
      searchState.value = 'ready'
    } catch {
      if (!controller.signal.aborted) searchState.value = 'error'
    }
  }, 300)
}

function handleSearchFocusOut(event) {
  if (!event.currentTarget.contains(event.relatedTarget)) closeSearch()
}

function dismissSearch() {
  searchInput.value?.focus()
  closeSearch()
}

watch(() => route.fullPath, closeSearch)
onBeforeUnmount(cancelSearch)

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
  <header class="main-header" :class="{ 'main-header--library': mode === 'home' }">
    <div class="logo">
      <RouterLink :to="{ name: 'main' }">漫插书城</RouterLink>
      <span v-if="mode === 'workspace'" class="sub-logo-text">创作与管理空间</span>
    </div>

    <div v-if="shouldShowSearch" class="search-section" role="search" aria-label="书籍搜索">
      <div class="search-field" @focusout="handleSearchFocusOut" @keydown.esc.prevent="dismissSearch">
        <el-input
          ref="searchInput"
          v-model="searchKeyword"
          aria-label="搜索书名或作者"
          placeholder="搜索书名或作者"
          class="header-search-input"
          :prefix-icon="Search"
          clearable
          @input="handleInput"
          @focus="handleInput"
        />

        <div v-if="showPopover" class="search-dropdown">
          <p v-if="searchState === 'loading'" class="status-tip" role="status">
            <el-icon class="is-loading" aria-hidden="true"><Loading /></el-icon> 正在搜索
          </p>
          <div v-else-if="searchState === 'error'" class="status-tip" role="status">
            搜索暂时不可用 <button type="button" class="search-retry" @click="searchInput?.focus()">重试</button>
          </div>
          <ul v-else-if="searchResults.length" class="result-list" aria-label="搜索结果">
            <li v-for="book in searchResults" :key="book.book_id">
              <RouterLink
                :to="{ name: 'book-detail', params: { id: book.book_id } }"
                class="result-item"
                @click="closeSearch"
              >
                <BookCover :src="book.cover_uri" class="item-cover" />
                <span class="item-info">
                  <strong class="item-title">{{ book.book_name }}</strong>
                  <span class="item-meta">
                    <span>{{ book.author_name }}</span>
                    <span v-if="book.category">{{ book.category }}</span>
                  </span>
                </span>
              </RouterLink>
            </li>
          </ul>
          <p v-else class="status-tip" role="status">未找到相关书籍</p>
        </div>
      </div>
    </div>

    <nav class="user-nav" aria-label="账号">
      <template v-if="!userStore.isLoggedIn && mode === 'home'">
        <button type="button" @click="userStore.openLoginModal('login')" class="nav-link login-link">登录</button>
        <button type="button" @click="userStore.openLoginModal('register')" class="nav-link">注册</button>
      </template>

      <template v-else>
        <span class="welcome-msg">欢迎，{{ userStore.userInfo?.name || '书友' }}</span>

        <template v-if="mode === 'home'">
          <button class="dashboard-btn" @click="handleDashboardClick">
            {{ userStore.userInfo?.type === 'author' ? '作者专区' : (userStore.userInfo?.type === 'admin' ? '审核后台' : '个人中心') }}
          </button>
          <button type="button" @click="handleLogout" class="nav-link logout-btn">退出登录</button>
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

.search-field {
  position: relative;
  width: min(420px, 100%);
}

.header-search-input {
  width: 100%;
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
  border: 0;
  border-radius: 999px;
  background: transparent;
  cursor: pointer;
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

  .search-field {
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
.search-dropdown {
  position: absolute;
  z-index: 2;
  inset: calc(100% + 0.5rem) 0 auto;
  max-height: min(21rem, 56dvh);
  overflow-y: auto;
  overscroll-behavior: contain;
  border: 1px solid var(--line-strong);
  border-radius: 12px;
  background: var(--surface-strong);
  box-shadow: var(--shadow-md);
  scrollbar-color: var(--accent-soft) transparent;
}

.result-list {
  list-style: none;
  padding: 6px;
  margin: 0;
}

.result-item {
  display: grid;
  grid-template-columns: 38px minmax(0, 1fr);
  align-items: center;
  gap: 0.75rem;
  padding: 0.625rem;
  border-radius: 8px;
  text-decoration: none;
}

.result-item:hover,
.result-item:focus-visible {
  background: var(--accent-soft);
}

.result-item:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: -2px;
}

.item-cover {
  aspect-ratio: 2 / 3;
  border-radius: 4px;
}

.item-info {
  min-width: 0;
  overflow-wrap: anywhere;
}

.item-title {
  margin-bottom: 4px;
  color: var(--text-primary);
  font-size: 15px;
  font-weight: 700;
}

.item-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 0.125rem 0.75rem;
  margin-top: 0.25rem;
  color: var(--text-secondary);
  font-size: 12px;
}

.status-tip {
  margin: 0;
  padding: 1rem;
  text-align: center;
  color: var(--text-secondary);
  font-size: 13px;
}

.search-retry {
  background: transparent;
  border: 0;
  color: var(--accent);
  min-height: 44px;
  padding-inline: 0.75rem;
  text-decoration: underline;
  cursor: pointer;
}

.main-header--library {
  display: grid;
  grid-template-columns: minmax(max-content, 1fr) minmax(12rem, 380px) minmax(max-content, 1fr);
  width: min(calc(100% - 2 * var(--home-gutter)), var(--home-width));
  min-height: 70px;
  margin: 0 auto;
  padding: 0;
  position: relative;
  top: auto;
  gap: 1rem;
  background: transparent;
  border: none;
  box-shadow: none;
  backdrop-filter: none;
}

.main-header--library .logo a {
  font: 800 1.65rem / 1.2 var(--home-serif);
  letter-spacing: 0.035em;
  white-space: nowrap;
}

.main-header--library .user-nav {
  gap: 0.375rem;
  justify-content: flex-end;
  min-width: 0;
}

.main-header--library .welcome-msg {
  max-width: 8rem;
  overflow: hidden;
  text-overflow: ellipsis;
  font-size: 0.875rem;
}

.main-header--library .nav-link,
.main-header--library .dashboard-btn {
  border-radius: 8px;
  box-shadow: none;
  min-height: 44px;
  padding-inline: 0.875rem;
  font-size: 0.875rem;
  white-space: nowrap;
}

.main-header--library .login-link,
.main-header--library .dashboard-btn {
  background: var(--accent-strong);
  color: #fff;
}

.main-header--library .login-link:hover,
.main-header--library .dashboard-btn:hover {
  background: var(--accent);
}

.main-header--library :is(a, button):focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 2px;
}

.main-header--library .result-item:focus-visible {
  outline-offset: -2px;
}

.main-header--library :deep(.el-input__wrapper) {
  min-height: 44px;
  border-radius: 8px;
  border-color: var(--line-strong);
  background: #f7f6f0;
}

.main-header--library :deep(.el-input__wrapper.is-focus) {
  border-color: var(--accent);
  background: var(--surface-strong);
}

.main-header--library :deep(.el-input__inner::placeholder) {
  color: var(--text-secondary);
}

@media (max-width: 760px) {
  .main-header--library {
    grid-template-columns: minmax(0, 1fr) auto;
    padding-block: 0.5rem 0.75rem;
    gap: 0.375rem 0.75rem;
  }

  .main-header--library .search-section { grid-column: 1 / -1; }
  .main-header--library .user-nav { width: auto; }
  .main-header--library .welcome-msg { display: none; }
  .main-header--library .logo a { font-size: 1.375rem; }
}

@media (max-width: 380px) {
  .main-header--library .nav-link,
  .main-header--library .dashboard-btn { padding-inline: 0.625rem; }
}
</style>

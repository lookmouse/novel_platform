<script setup>
import {onMounted, ref} from 'vue'
import Header from '../components/Header.vue'
import { useUserStore } from '../stores/user'
import Modal from '../components/Modal.vue'
import LoginForm from '../components/LoginForm.vue'
import axios from "axios";
import {ElMessage} from "element-plus";
import { useRouter, useRoute } from 'vue-router'
const router = useRouter()
const route = useRoute()

const goToDetail = (bookId) => {
  router.push(`/book_detail/${bookId}`)
}

const userStore = useUserStore()
const popularBooks = ref([])
const newArrivals = ref([])

const fetchBooks = async () => {
  try {
    const response=await axios.get('/api/bff_user/get_main_page_books?showAll=0')
    if (response.data.code!==0) {
      ElMessage.error(response.data.message)
      return
    }
    const book_infos=response.data.data.book_infos ||[]
    popularBooks.value = book_infos.slice(0, 5)
    newArrivals.value = book_infos.slice(5, 10)
  } catch (err) {
    console.error("获取书籍列表失败:", err)
    ElMessage.error("获取书籍数据失败，请检查网络设置")
  }
}

onMounted(() => {
  fetchBooks()
  if (route.query?.relogin === '1') {
    userStore.openLoginModal('login')
    router.replace('/main')
  }
})
</script>

<template>
  <div class="home-page workspace-shell">
    <div class="page-top">
      <Header mode="home" />
    </div>

    <main class="content-area workspace-main">
      <section class="hero-panel glass-panel">
        <div class="hero-copy">
          <h1 class="page-heading">AI插画，让文字走进眼睛~</h1>
          <p class="page-subtitle">
            发现热门作品，追踪最近更新，快速进入你关心的内容。
          </p>

          <div class="hero-metrics">
            <div class="metric-card">
              <span class="metric-label">本页书目</span>
              <strong class="metric-value">{{ popularBooks.length + newArrivals.length }}</strong>
            </div>
            <div class="metric-card">
              <span class="metric-label">热门推荐</span>
              <strong class="metric-value">{{ popularBooks.length }}</strong>
            </div>
            <div class="metric-card">
              <span class="metric-label">最近更新</span>
              <strong class="metric-value">{{ newArrivals.length }}</strong>
            </div>
          </div>
        </div>

        <div class="hero-feature">
          <div v-if="popularBooks.length > 0" class="feature-card" @click="goToDetail(popularBooks[0].book_id)">
            <div class="feature-cover-wrap">
              <img :src="popularBooks[0].cover_uri" :alt="popularBooks[0].book_name" class="feature-cover">
            </div>
            <div class="feature-content">
              <span class="feature-label">编辑主推</span>
              <h2 class="feature-title">{{ popularBooks[0].book_name }}</h2>
              <p class="feature-author">{{ popularBooks[0].author_name }}</p>
              <div class="feature-meta">
                <span class="pill-meta">热度 {{ popularBooks[0].heat }}</span>
                <span class="feature-link">查看详情</span>
              </div>
            </div>
          </div>

          <div v-else class="feature-empty">
            <span class="feature-empty-title">内容加载中</span>
            <p>稍后这里会展示首页主推书籍。</p>
          </div>
        </div>
      </section>

      <section class="book-section">
        <div class="section-head">
          <div>
            <h2 class="section-title">热门推荐</h2>
          </div>
          <p class="section-description">当前热度较高的作品，适合优先浏览。</p>
        </div>

        <div class="book-list">
          <div v-for="book in popularBooks" :key="book.book_id" class="book-card glass-panel" @click="goToDetail(book.book_id)">
            <div class="cover-panel">
              <img :src="book.cover_uri" :alt="book.book_name" class="book-cover">
              <span class="book-badge">热度 {{ book.heat }}</span>
            </div>
            <div class="book-copy">
              <h3 class="book-title">{{ book.book_name }}</h3>
              <p class="book-author">{{ book.author_name }}</p>
            </div>
          </div>
        </div>
      </section>

      <section class="book-section">
        <div class="section-head">
          <div>
            <h2 class="section-title">最近更新</h2>
          </div>
          <p class="section-description">最近有更新的作品~</p>
        </div>

        <div class="update-grid">
          <article v-for="book in newArrivals" :key="book.book_id" class="update-card glass-panel" @click="goToDetail(book.book_id)">
            <img :src="book.cover_uri" :alt="book.book_name" class="update-cover">
            <div class="update-body">
              <div class="update-top">
                <h3 class="update-title">{{ book.book_name }}</h3>
                <span class="update-time">{{ book.updated_time }}</span>
              </div>
              <p class="update-author">{{ book.author_name }}</p>
              <div class="update-footer">
                <span class="pill-meta">近期更新</span>
                <span class="update-link">点击浏览</span>
              </div>
            </div>
          </article>
        </div>
      </section>
    </main>

    <Modal v-if="userStore.showLoginModal" @close="userStore.closeLoginModal">
      <LoginForm
          :initial-state="userStore.loginModalInitialTab"
          @success="userStore.closeLoginModal"
      />
    </Modal>

    <footer class="main-footer">
      <div class="footer-inner">
        <span>漫插书城</span>
        <span>阅读 · 创作 · 审核 · 管理</span>
      </div>
    </footer>
  </div>
</template>

<style scoped>
.home-page {
  min-height: 100vh;
  color: var(--text-primary);
}

.content-area {
  display: flex;
  flex-direction: column;
  gap: 28px;
}

.hero-panel {
  display: grid;
  grid-template-columns: minmax(0, 1.1fr) minmax(340px, 0.9fr);
  gap: 28px;
  padding: 34px;
  overflow: hidden;
}

.hero-copy {
  display: flex;
  flex-direction: column;
  justify-content: center;
}

.hero-metrics {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
  margin-top: 28px;
}

.metric-card {
  padding: 18px;
  border-radius: 20px;
  background: rgba(255, 255, 255, 0.7);
  border: 1px solid var(--line-soft);
}

.metric-label {
  display: block;
  color: var(--text-tertiary);
  font-size: 0.88rem;
}

.metric-value {
  display: block;
  margin-top: 10px;
  font-size: 2rem;
  line-height: 1;
}

.hero-feature {
  display: flex;
  align-items: stretch;
}

.feature-card,
.feature-empty {
  width: 100%;
  min-height: 100%;
  border-radius: 28px;
}

.feature-card {
  display: grid;
  grid-template-columns: 180px minmax(0, 1fr);
  gap: 22px;
  padding: 22px;
  background:
    linear-gradient(145deg, rgba(23, 63, 52, 0.92), rgba(30, 84, 67, 0.88)),
    linear-gradient(180deg, rgba(255, 255, 255, 0.08), transparent);
  color: #fff;
  cursor: pointer;
  box-shadow: var(--shadow-lg);
  transition: transform 0.28s ease, box-shadow 0.28s ease;
}

.feature-card:hover {
  transform: translateY(-4px);
}

.feature-cover-wrap {
  border-radius: 20px;
  overflow: hidden;
  box-shadow: 0 18px 36px rgba(0, 0, 0, 0.22);
}

.feature-cover {
  width: 100%;
  height: 100%;
  min-height: 280px;
  object-fit: cover;
}

.feature-content {
  display: flex;
  flex-direction: column;
  justify-content: center;
}

.feature-label {
  display: inline-flex;
  width: fit-content;
  padding: 6px 12px;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.14);
  font-size: 0.78rem;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.feature-title {
  margin: 18px 0 10px;
  font-size: clamp(1.8rem, 3vw, 2.5rem);
  line-height: 1.12;
}

.feature-author {
  margin: 0;
  color: rgba(255, 255, 255, 0.74);
  font-size: 1rem;
}

.feature-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  margin-top: 24px;
}

.feature-meta .pill-meta {
  background: rgba(255, 255, 255, 0.12);
  border-color: rgba(255, 255, 255, 0.16);
  color: #fff;
}

.feature-link {
  color: rgba(255, 255, 255, 0.78);
  font-weight: 600;
}

.feature-empty {
  display: flex;
  flex-direction: column;
  justify-content: center;
  padding: 24px;
  background: rgba(255, 255, 255, 0.72);
  border: 1px dashed var(--line-strong);
  color: var(--text-secondary);
}

.feature-empty-title {
  font-size: 1.2rem;
  font-weight: 700;
  color: var(--text-primary);
}

.book-section {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.section-head {
  display: flex;
  align-items: end;
  justify-content: space-between;
  gap: 16px;
}

.section-title {
  margin: 12px 0 0;
  font-size: 2rem;
  letter-spacing: -0.03em;
}

.section-description {
  max-width: 420px;
  margin: 0;
  color: var(--text-secondary);
  line-height: 1.75;
  text-align: right;
}

.book-list {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 18px;
}

.book-card {
  padding: 16px;
  cursor: pointer;
  transition: transform 0.28s ease, box-shadow 0.28s ease, border-color 0.28s ease;
}

.book-card:hover,
.update-card:hover {
  transform: translateY(-4px);
  box-shadow: var(--shadow-lg);
}

.cover-panel {
  position: relative;
  margin-bottom: 14px;
}

.book-cover {
  width: 100%;
  aspect-ratio: 3 / 4.2;
  object-fit: cover;
  border-radius: 18px;
  box-shadow: 0 18px 28px rgba(23, 49, 39, 0.16);
}

.book-badge {
  position: absolute;
  left: 12px;
  bottom: 12px;
  padding: 6px 10px;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.88);
  color: var(--highlight);
  font-size: 0.82rem;
  font-weight: 700;
}

.book-copy {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.book-title,
.update-title {
  margin: 0;
  font-size: 1.02rem;
  font-weight: 700;
  line-height: 1.4;
  overflow: hidden;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}

.book-author,
.update-author {
  margin: 0;
  color: var(--text-secondary);
  font-size: 0.92rem;
}

.book-summary {
  margin: 0;
  color: var(--text-tertiary);
  font-size: 0.86rem;
  line-height: 1.65;
}

.update-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 18px;
}

.update-card {
  display: grid;
  grid-template-columns: 112px minmax(0, 1fr);
  gap: 18px;
  padding: 16px;
  cursor: pointer;
  transition: transform 0.28s ease, box-shadow 0.28s ease, border-color 0.28s ease;
}

.update-cover {
  width: 112px;
  height: 152px;
  object-fit: cover;
  border-radius: 16px;
  box-shadow: 0 14px 24px rgba(23, 49, 39, 0.14);
}

.update-body {
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  gap: 10px;
}

.update-top {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.update-time {
  color: var(--text-tertiary);
  font-size: 0.84rem;
}

.update-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.update-link {
  color: var(--accent);
  font-weight: 700;
  font-size: 0.92rem;
}

.main-footer {
  padding: 0 20px 28px;
}

.footer-inner {
  width: min(100%, var(--content-width));
  margin: 0 auto;
  padding: 22px 26px;
  display: flex;
  justify-content: space-between;
  gap: 16px;
  border: 1px solid var(--line-soft);
  border-radius: 24px;
  background: rgba(255, 255, 255, 0.68);
  color: var(--text-secondary);
  backdrop-filter: blur(16px);
}

@media (max-width: 1100px) {
  .hero-panel,
  .book-list,
  .update-grid {
    grid-template-columns: 1fr;
  }

  .feature-card {
    grid-template-columns: 140px minmax(0, 1fr);
  }

  .section-head {
    align-items: flex-start;
    flex-direction: column;
  }

  .section-description {
    max-width: none;
    text-align: left;
  }
}

@media (max-width: 720px) {
  .hero-panel {
    padding: 22px;
  }

  .hero-metrics {
    grid-template-columns: 1fr;
  }

  .feature-card,
  .update-card {
    grid-template-columns: 1fr;
  }

  .update-cover,
  .feature-cover {
    width: 100%;
    height: auto;
  }

  .footer-inner {
    flex-direction: column;
    align-items: flex-start;
  }
}
</style>

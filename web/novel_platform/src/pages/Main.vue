<script setup>
import { computed, onMounted, ref } from 'vue'
import { ArrowDown, ArrowRight } from '@element-plus/icons-vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import axios from 'axios'
import BookCover from '../components/BookCover.vue'
import Header from '../components/Header.vue'
import LoginForm from '../components/LoginForm.vue'
import Modal from '../components/Modal.vue'
import { useUserStore } from '../stores/user'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const books = ref([])
const catalogState = ref('loading')
const popularBooks = computed(() => books.value.filter((book) => !book.updated_time))
const newArrivals = computed(() => books.value
  .filter((book) => book.updated_time)
  .sort((a, b) => b.updated_time.localeCompare(a.updated_time)))
const featuredBook = computed(() => popularBooks.value[0] || newArrivals.value[0])

async function fetchBooks() {
  catalogState.value = 'loading'
  try {
    const { data } = await axios.get('/api/bff_user/get_main_page_books', { params: { showAll: 0 } })
    if (data.code !== 0) throw new Error(data.message)
    books.value = data.data?.book_infos || []
    catalogState.value = 'ready'
  } catch {
    catalogState.value = 'error'
  }
}

onMounted(() => {
  fetchBooks()
  if (route.query.relogin === '1') {
    userStore.openLoginModal('login')
    router.replace('/main')
  }
})
</script>

<template>
  <div class="home-page">
    <a class="skip-link" href="#home-content">跳到书架内容</a>
    <div class="home-header">
      <Header mode="home" />
    </div>

    <main id="home-content" class="home-content" tabindex="-1">
      <section class="home-hero" aria-labelledby="home-heading">
        <div class="hero-copy">
          <h1 id="home-heading">AI 插画，<br>让文字走进眼睛</h1>
          <p>从热门作品到最近更新，找一本想读的小说。</p>
          <div v-if="featuredBook" class="hero-actions">
            <a v-if="popularBooks.length" class="hero-button" href="#popular-books">
              浏览热门 <ArrowDown aria-hidden="true" />
            </a>
            <a v-if="newArrivals.length" class="hero-link" href="#recent-books">最近更新</a>
          </div>
        </div>

        <RouterLink
          v-if="featuredBook"
          :to="{ name: 'book-detail', params: { id: featuredBook.book_id } }"
          class="hero-book"
        >
          <BookCover :src="featuredBook.cover_uri" priority class="hero-art" />
          <div class="hero-book-caption">
            <div>
              <strong>{{ featuredBook.book_name }}</strong>
              <span v-if="featuredBook.author_name">{{ featuredBook.author_name }}</span>
            </div>
            <span class="hero-book-arrow"><ArrowRight aria-hidden="true" /></span>
          </div>
        </RouterLink>
        <div v-else-if="catalogState === 'loading'" class="hero-art-pending" aria-hidden="true"></div>
      </section>

      <div v-if="catalogState === 'error'" class="catalog-message" role="alert">
        <div>
          <h2>书架加载失败</h2>
          <p>请检查网络连接后重试。</p>
        </div>
        <button class="soft-button" type="button" @click="fetchBooks">重新加载</button>
      </div>
      <div v-else-if="catalogState === 'ready' && !featuredBook" class="catalog-message">
        <div>
          <h2>书架暂时空着</h2>
          <p>有作品发布后，就能在这里浏览。</p>
        </div>
        <button class="soft-button" type="button" @click="fetchBooks">刷新书架</button>
      </div>

      <section
        v-if="popularBooks.length || catalogState === 'loading'"
        id="popular-books"
        class="shelf-section"
        aria-labelledby="popular-heading"
        :aria-busy="catalogState === 'loading'"
      >
        <h2 id="popular-heading" class="shelf-heading">热门推荐</h2>
        <p v-if="catalogState === 'loading'" class="sr-only" role="status">正在加载书架</p>
        <ul v-if="catalogState === 'loading'" class="book-shelf" aria-hidden="true">
          <li v-for="index in 5" :key="index" class="cover-skeleton"></li>
        </ul>
        <ul v-else class="book-shelf">
          <li v-for="book in popularBooks" :key="book.book_id">
            <RouterLink :to="{ name: 'book-detail', params: { id: book.book_id } }" class="shelf-book">
              <BookCover :src="book.cover_uri" class="shelf-cover" />
              <h3>{{ book.book_name }}</h3>
              <div class="book-byline">
                <span v-if="book.author_name">{{ book.author_name }}</span>
                <span v-if="Number(book.heat) > 0">热度 {{ book.heat }}</span>
              </div>
            </RouterLink>
          </li>
        </ul>
      </section>

      <section
        v-if="newArrivals.length"
        id="recent-books"
        class="shelf-section"
        aria-labelledby="recent-heading"
      >
        <h2 id="recent-heading" class="shelf-heading">最近更新</h2>
        <ul class="recent-list">
          <li v-for="book in newArrivals" :key="book.book_id">
            <RouterLink :to="{ name: 'book-detail', params: { id: book.book_id } }" class="recent-book">
              <BookCover :src="book.cover_uri" class="recent-cover" />
              <div class="recent-copy">
                <h3>{{ book.book_name }}</h3>
                <p>
                  <span v-if="book.author_name">{{ book.author_name }}</span>
                  <time :datetime="book.updated_time.replace(' ', 'T')">{{ book.updated_time }}</time>
                </p>
              </div>
              <ArrowRight class="recent-arrow" aria-hidden="true" />
            </RouterLink>
          </li>
        </ul>
      </section>
    </main>

    <footer class="home-footer"><span>漫插书城</span></footer>

    <Modal v-if="userStore.showLoginModal" @close="userStore.closeLoginModal">
      <LoginForm
        :initial-state="userStore.loginModalInitialTab"
        @success="userStore.closeLoginModal"
      />
    </Modal>
  </div>
</template>

<style scoped>
.home-page {
  --home-width: 1216px;
  --home-gutter: clamp(1rem, 4vw, 3.5rem);
  --home-paper: #f7f6f0;
  --home-serif: "Songti SC", "Source Han Serif SC", "Noto Serif CJK SC", STSong, SimSun, serif;
  min-height: 100vh;
  background: var(--home-paper);
  color: var(--text-primary);
  display: flex;
  flex-direction: column;
}

.home-header {
  background: #fffef9;
  border-bottom: 1px solid var(--line-soft);
}

.home-content,
.home-footer {
  width: min(calc(100% - 2 * var(--home-gutter)), var(--home-width));
  margin-inline: auto;
}

.home-content {
  flex: 1;
  padding-block: clamp(1.125rem, 2.5vw, 2rem) clamp(3rem, 6vw, 5rem);
}

.home-hero {
  display: grid;
  grid-template-columns: 1fr 1fr;
  min-height: 342px;
  overflow: hidden;
  border-radius: var(--radius-md);
  background: var(--accent-strong);
  color: #fffdf3;
}

.home-hero:has(.hero-copy:only-child) {
  grid-template-columns: 1fr;
  min-height: 0;
}

.hero-copy {
  align-self: center;
  min-width: 0;
  padding: clamp(1.5rem, 4vw, 3.75rem);
  padding-block: clamp(1.5rem, 3.2vw, 3rem);
  padding-right: clamp(1.25rem, 2.5vw, 2.5rem);
}

.hero-copy h1 {
  margin: 0;
  font: 800 clamp(2rem, 4.35vw, 3.8rem) / 1.17 var(--home-serif);
  letter-spacing: -0.025em;
}

.hero-copy p {
  max-width: 34ch;
  margin: 1rem 0 0;
  color: #d9e9df;
  line-height: 1.7;
}

.hero-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5rem 1.375rem;
  margin-top: 1.75rem;
}

.hero-button,
.hero-link {
  display: inline-flex;
  align-items: center;
  gap: 0.625rem;
  min-height: 44px;
  color: inherit;
  font-size: 0.9375rem;
  font-weight: 650;
  text-decoration: none;
}

.hero-button {
  padding-inline: 1rem;
  border-radius: 8px;
  background: #f5ead4;
  color: var(--accent-strong);
  transition: background-color 180ms ease-out;
}

.hero-button:hover { background: #fff8e9; }
.hero-link:hover { text-decoration: underline; text-underline-offset: 0.28em; }
.hero-button svg { width: 1em; }

.hero-book {
  position: relative;
  display: grid;
  align-items: end;
  min-width: 0;
  color: inherit;
  text-decoration: none;
  isolation: isolate;
  overflow: hidden;
}

.hero-art,
.hero-art-pending {
  position: absolute;
  inset: 0;
  --cover-position: center 47%;
}

.hero-art-pending {
  position: static;
  background: #245044;
}

.hero-book-caption::before {
  content: "";
  position: absolute;
  z-index: -1;
  inset: -2.5rem 0 0;
  background: linear-gradient(180deg, #112c2400, #112c24d9 2.5rem, #112c24);
  pointer-events: none;
}

.hero-book-caption {
  position: relative;
  z-index: 1;
  display: flex;
  align-items: end;
  justify-content: space-between;
  column-gap: 1rem;
  padding: clamp(1.125rem, 3vw, 2.25rem);
}

.hero-book-caption strong,
.hero-book-caption span {
  display: block;
  overflow-wrap: anywhere;
}

.hero-book-caption strong {
  display: -webkit-box;
  overflow: hidden;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  font: 800 clamp(1.375rem, 2.4vw, 2.25rem) / 1.25 var(--home-serif);
}

.hero-book-caption div span {
  margin-top: 0.35rem;
  color: #dce8e0;
  font-size: 0.875rem;
}

.hero-book-caption .hero-book-arrow {
  display: grid;
  width: 44px;
  height: 44px;
  flex: 0 0 44px;
  place-items: center;
  border: 1px solid #fffdf399;
  border-radius: 50%;
  transition: background-color 180ms ease-out, color 180ms ease-out;
}

.hero-book-arrow svg { width: 1.125rem; }
.hero-book:hover .hero-book-arrow { background: #fffdf3; color: var(--accent-strong); }

.shelf-section {
  margin-top: clamp(2rem, 4vw, 3.5rem);
  scroll-margin-top: 1.25rem;
}

.shelf-heading,
.catalog-message h2 {
  margin: 0 0 1.125rem;
  font: 800 clamp(1.5rem, 3vw, 2.125rem) / 1.25 var(--home-serif);
}

.book-shelf,
.recent-list {
  display: grid;
  list-style: none;
  padding: 0;
  margin: 0;
}

.book-shelf {
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: clamp(0.875rem, 2.5vw, 2rem);
}

.shelf-book,
.recent-book {
  display: block;
  color: inherit;
  text-decoration: none;
}

.shelf-cover,
.cover-skeleton {
  aspect-ratio: 2 / 3;
  border-radius: 8px;
  background: var(--accent-soft);
}

.shelf-cover {
  box-shadow: 0 8px 15px #1731271a;
  transition: box-shadow 200ms ease-out;
}

.shelf-book:hover .shelf-cover { box-shadow: 0 10px 22px #17312735; }

.shelf-book h3,
.recent-book h3 {
  margin: 0;
  font-size: 1rem;
  font-weight: 720;
  line-height: 1.4;
  overflow-wrap: anywhere;
}

.shelf-book h3 { margin-top: 0.875rem; }
.shelf-book:hover h3, .recent-book:hover h3 { text-decoration: underline; text-underline-offset: 0.22em; }

.book-byline,
.recent-copy p {
  display: flex;
  flex-wrap: wrap;
  gap: 0.125rem 0.75rem;
  margin: 0.375rem 0 0;
  color: var(--text-secondary);
  font-size: 0.8125rem;
  line-height: 1.5;
  overflow-wrap: anywhere;
}

.recent-list {
  grid-template-columns: repeat(2, minmax(0, 1fr));
  column-gap: clamp(1.5rem, 4vw, 3.25rem);
}

.recent-list li { border-top: 1px solid var(--line-strong); }

.recent-book {
  display: grid;
  grid-template-columns: 46px minmax(0, 1fr) 1rem;
  gap: 0.875rem;
  align-items: center;
  min-height: 88px;
  padding-block: 0.75rem;
}

.recent-cover {
  aspect-ratio: 2 / 3;
  border-radius: 4px;
}

.recent-arrow { width: 1rem; color: var(--accent); }
.recent-copy time { font-variant-numeric: tabular-nums; }

.catalog-message {
  display: flex;
  flex-wrap: wrap;
  gap: 1rem;
  align-items: center;
  justify-content: space-between;
  margin-top: clamp(1.5rem, 4vw, 3rem);
  padding-block: 1.25rem;
  border-block: 1px solid var(--line-strong);
}

.catalog-message h2 { margin-bottom: 0.4rem; font-size: 1.5rem; }
.catalog-message p { margin: 0; color: var(--text-secondary); }

.home-footer {
  padding-block: 1.375rem 1.75rem;
  border-top: 1px solid var(--line-strong);
  color: var(--text-secondary);
  font: 700 1.125rem / 1.2 var(--home-serif);
}

.home-page :is(a, button):focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 4px;
}

.home-hero a:focus-visible { outline-color: #fff5d9; }
.home-hero .hero-book:focus-visible { outline-offset: -5px; }

.skip-link {
  position: absolute;
  z-index: 1100;
  top: 0.75rem;
  left: var(--home-gutter);
  transform: translateY(-160%);
  padding: 0.75rem 1rem;
  background: var(--surface-strong);
  color: var(--accent-strong);
}

.skip-link:focus { transform: none; }

.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  margin: -1px;
  padding: 0;
  overflow: hidden;
  clip-path: inset(50%);
  white-space: nowrap;
}

@media (max-width: 820px) {
  .home-hero { min-height: 300px; }
  .book-shelf { grid-template-columns: repeat(3, minmax(0, 1fr)); }
}

@media (max-width: 590px) {
  .home-hero { grid-template-columns: minmax(0, 1fr); min-height: 0; }
  .hero-copy { padding: 1.5rem 1.25rem; }
  .hero-copy p { font-size: 0.9375rem; margin-top: 0.75rem; }
  .hero-actions { margin-top: 1rem; }
  .hero-book { min-height: 154px; }
  .hero-art-pending { min-height: 154px; }
  .hero-book-caption { padding: 0.875rem 1.125rem; }
  .book-shelf { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .recent-list { grid-template-columns: minmax(0, 1fr); }
}

@media (prefers-reduced-motion: reduce) {
  :global(html:has(.home-page)) { scroll-behavior: auto; }
  .home-page * { transition: none; }
}
</style>

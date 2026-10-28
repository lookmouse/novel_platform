<script setup>
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import axios from 'axios'
import { ElMessage } from 'element-plus'
import Header from '../components/Header.vue'
import { StarFilled } from '@element-plus/icons-vue'
import { useUserStore } from '../stores/user'
import authRequest from "@/utils/auth_request.js";

const userStore = useUserStore()
const route = useRoute()
const router = useRouter()
const bookId = route.params.id

const book = ref({})
const volumes = ref([])

// --- 收藏相关变量 ---
const isFavorited = ref(false)
const favLoading = ref(false)

// 获取书籍详情
const fetchBookDetail = async () => {
  try {
    const res = await authRequest.get(`/api/bff_user/book_info?book_id=${bookId}`)
    if (res.data.code === 0) {
      const data = res.data.data
      book.value = {
        title: data.book_name,
        author: data.author_name,
        coverUri: data.cover_uri,
        desc: data.description || "暂无简介...",
        heat: data.heat,
        category: data.category,
      }
      isFavorited.value=data.is_favorite
      const rawVolumes = data.volumes || []
      volumes.value = rawVolumes.map(v => ({ ...v, isOpen: true }))
    } else {
      ElMessage.error(res.data.message)
    }
  } catch (err) {
    console.error(err)
    ElMessage.error("加载失败")
  }
}

// 切换收藏状态
const toggleFavorite = async () => {
  if (favLoading.value) return
  favLoading.value = true
  const actionType = isFavorited.value ? 2 : 1

  try {
    const res = await authRequest.post('/api/bff_user/user/change_favorite_state', {
      book_id: bookId,
      action_type: actionType
    })

    if (res.data.code === 0) {
      isFavorited.value = !isFavorited.value
      ElMessage.success(isFavorited.value ? "收藏成功" : "已取消收藏")
    } else {
      ElMessage.error(res.data.message)
    }
  } catch (err) {
    console.error(err)
    ElMessage.error("操作失败，请确保已登录")
  } finally {
    favLoading.value = false
  }
}

const handleChapterClick = (chapterId) => {
  if (!userStore.token) {
    ElMessage.warning('请先登录后再阅读')
    userStore.openLoginModal('login')
    router.push({ name: 'main', query: { relogin: '1' } })
    return
  }
  router.push(`/reader/${chapterId}`)
}

const toggleVolume = (volume) => {
  volume.isOpen = !volume.isOpen
}

onMounted(() => {
  fetchBookDetail()
})
</script>

<template>
  <div class="workspace-layout workspace-shell">
    <Header mode="workspace" />

    <div class="workspace-container workspace-main">
      <div class="book-detail-page">
        <div class="book-header card">

          <div class="favorite-btn" @click="toggleFavorite">
            <el-icon class="star-icon" :class="{ 'is-active': isFavorited }">
              <StarFilled />
            </el-icon>
            <span class="fav-text">{{ isFavorited ? '已收藏' : '收藏' }}</span>
          </div>

          <div class="cover-wrapper">
            <img :src="book.coverUri" class="book-cover" alt="封面" />
          </div>

          <div class="book-info">
            <div class="info-top">
              <span class="section-kicker">Book Detail</span>
              <h1 class="title">{{ book.title }}</h1>
              <div class="author-row">
                <span class="pill-meta author">{{ book.author }}</span>
                <span class="pill-meta tag-badge">分类 {{ book.category }}</span>
                <span class="pill-meta heat-badge">热度 {{ book.heat }}</span>
              </div>
            </div>

            <div class="desc-box">
              <h3 class="desc-title">简介</h3>
              <p class="desc-content">{{ book.desc }}</p>
            </div>
          </div>
        </div>

        <div class="catalog card">
          <div class="catalog-header">
            <h2 class="catalog-title">目录</h2>
            <span class="tip">💡 点击章节开始阅读</span>
          </div>

          <div v-if="volumes.length === 0" class="empty-state-box">
            <div class="empty-icon">🍃作者还没有上传内容，静候作者佳音吧~</div>
          </div>

          <div v-for="vol in volumes" :key="vol.id" class="volume-item">
            <div class="volume-header" @click="toggleVolume(vol)">
              <span class="volume-name">第{{vol.orderNum}}卷: {{ vol.title }}</span>
              <span class="arrow" :class="{ 'open': vol.isOpen }">▼</span>
            </div>

            <div v-show="vol.isOpen" class="chapter-list">
              <template v-if="vol.chapters && vol.chapters.length>0">
                <div v-for="chap in vol.chapters" :key="chap.id" class="chapter-item" @click="handleChapterClick(chap.id)">
                  <span class="chap-title">第{{chap.order_num}}章: {{ chap.title }}</span>
                  <span class="free-tag">免费</span>
                </div>
              </template>
              <div v-else class="no-chapter-tip">暂无章节信息</div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.workspace-layout { display: flex; flex-direction: column; min-height: 100vh; width: 100%; }
.workspace-container { flex: 1; width: 100%; overflow-y: auto; }
.book-detail-page { max-width: 980px; margin: 0 auto; color: var(--text-primary); }
.no-chapter-tip { padding: 20px; text-align: center; color: var(--text-tertiary); font-size: 14px; background-color: rgba(255,255,255,0.66); border-radius: 16px; margin: 10px; }
.card {
  padding: 30px;
  margin-bottom: 24px;
  border-radius: 28px;
  background: linear-gradient(180deg, rgba(255, 255, 255, 0.92), rgba(248, 250, 247, 0.86));
  border: 1px solid var(--line-soft);
  box-shadow: var(--shadow-md);
  backdrop-filter: blur(18px);
}

.book-header { display: flex; gap: 40px; position: relative; }

.favorite-btn {
  position: absolute;
  top: 24px;
  right: 24px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  width: 56px;
  padding: 12px 0;
  border-radius: 18px;
  background: rgba(255, 255, 255, 0.84);
  border: 1px solid var(--line-soft);
  cursor: pointer;
  z-index: 10;
  transition: transform 0.2s, box-shadow 0.2s;
}
.favorite-btn:hover { transform: scale(1.1); }
.favorite-btn:hover { box-shadow: var(--shadow-sm); }
.star-icon { font-size: 22px; color: #dcdfe6; transition: all 0.3s ease; }
.star-icon.is-active { color: #f7ba2a; animation: star-pop 0.3s ease-in-out; }
.fav-text { font-size: 12px; color: var(--text-tertiary); user-select: none; white-space: nowrap; }
@keyframes star-pop { 0% { transform: scale(1); } 50% { transform: scale(1.3); } 100% { transform: scale(1); } }

.cover-wrapper {
  flex-shrink: 0;
}

.book-cover { width: 200px; height: 280px; object-fit: cover; border-radius: 22px; box-shadow: 0 22px 34px rgba(23,49,39,0.18); transition: transform 0.3s; }
.book-cover:hover { transform: scale(1.02); }

.book-info { flex: 1; display: flex; flex-direction: column; }

.info-top { padding-right: 40px; }
.title { margin: 14px 0 15px 0; font-size: clamp(2rem, 4vw, 3rem); color: var(--text-primary); word-break: break-word; line-height: 1.15; letter-spacing: -0.04em; }

.author-row { display: flex; align-items: center; flex-wrap: wrap; gap: 12px; margin-bottom: 25px; color: var(--text-secondary); }
.author { font-size: 16px; font-weight: 600; }
.tag-badge,
.heat-badge {
  font-size: 13px;
}
.heat-badge {
  background: rgba(201, 107, 44, 0.1);
  color: var(--highlight);
}

.desc-box { background: rgba(255,255,255,0.74); padding: 24px; border-radius: 22px; border: 1px solid var(--line-soft); flex: 1; }
.desc-title { margin: 0 0 12px 0; font-size: 16px; color: var(--accent); }
.desc-content { line-height: 1.9; color: var(--text-secondary); margin: 0; font-size: 14px; text-align: justify; }

.catalog-header { display: flex; justify-content: space-between; align-items: center; border-bottom: 1px solid var(--line-soft); padding-bottom: 16px; margin-bottom: 20px; }
.catalog-title { margin: 0; font-size: 24px; color: var(--text-primary); }
.tip { font-size: 12px; color: var(--text-tertiary); }
.volume-item { margin-bottom: 20px; }
.volume-header { background: rgba(41, 95, 78, 0.08); padding: 16px 20px; cursor: pointer; font-weight: 700; font-size: 16px; display: flex; justify-content: space-between; align-items: center; border-radius: 18px; margin-bottom: 10px; transition: background 0.2s; color: var(--text-primary); }
.volume-header:hover { background: rgba(41, 95, 78, 0.12); }
.arrow { transition: transform 0.3s; font-size: 12px; color: var(--text-tertiary); }
.arrow.open { transform: rotate(180deg); }

.chapter-list { display: flex; flex-direction: column; gap: 8px; padding: 0 10px; }
.chapter-item { width: 100%; padding: 14px 18px; border-radius: 16px; cursor: pointer; color: var(--text-secondary); font-size: 14px; background: rgba(255,255,255,0.86); border: 1px solid rgba(23,49,39,0.06); display: flex; justify-content: space-between; align-items: center; transition: all 0.2s ease; box-sizing: border-box; }
.chapter-item:hover { color: var(--accent); background-color: #fff; padding-left: 24px; box-shadow: var(--shadow-sm); }
.free-tag { color: #18794e; font-size: 10px; background: rgba(34, 197, 94, 0.1); padding: 4px 8px; border-radius: 999px; font-weight: 700; }

@media (max-width: 840px) {
  .book-header {
    flex-direction: column;
  }

  .favorite-btn {
    position: static;
    align-self: flex-end;
  }

  .info-top {
    padding-right: 0;
  }
}
</style>

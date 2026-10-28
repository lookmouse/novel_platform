<script setup>
import { ref, reactive } from 'vue'
import { useUserStore } from '../stores/user'
import { ElMessage } from 'element-plus'
import axios from 'axios'
import router from "@/router/index.js";

const userStore = useUserStore()

// 编辑模式开关
const isEditing = ref(false)

// 表单数据 (初始化为 store 中的数据)
const form = reactive({
  name: userStore.userInfo.name || '',
  password1: '', // 密码留空表示不修改
  password2: '',//确认密码
})

// 切换编辑状态
const toggleEdit = () => {
  if (isEditing.value) {
    // 取消编辑：重置数据
    form.name = userStore.userInfo.name
    form.password = ''
  }
  isEditing.value = !isEditing.value
}

// 保存修改
const handleSave = async () => {
  if (!form.name.trim()) {
    ElMessage.warning('昵称不能为空')
    return
  }
  if(form.password1!==form.password2) {
    ElMessage.warning('🙅两次输入的密码不相同')
    return
  }
  try {
    // 调用 BFF 接口更新信息
    const res = await axios.post('/api/bff_user/user/update_user_info', {
      new_name: form.name,
      new_password: form.password1 || undefined // 如果为空则不传
    })
    if (res.data.code === 0) {
      ElMessage.success('修改成功')
      // 更新本地 Store
      userStore.userInfo.name = form.name
      // 更新 localStorage (根据您的 store 实现，可能需要手动更新或 store 自动处理)
      localStorage.setItem('userInfo', JSON.stringify(userStore.userInfo))
      isEditing.value = false
      form.password = ''
      if (form.password1) {
        // 1) 先登出并设置“需要弹窗”的状态
        userStore.logout()
        userStore.openLoginModal('login')
        // 2) 再跳到首页，并携带 relogin=1
        await router.push({ name: 'main', query: { relogin: '1' } })
      }
    } else {
      ElMessage.error(res.data.message)
    }
  } catch (err) {
    console.error(err)
    ElMessage.error('保存失败，请稍后重试')
  }
}
</script>

<template>
  <div class="user-profile-card">
    <div class="card-header">
      <div class="profile-intro">
        <div class="avatar-badge">
          {{ (userStore.userInfo.name || '书').slice(0, 1) }}
        </div>
        <div>
          <h3 class="card-title">{{ userStore.userInfo.name || '未命名用户' }}</h3>
          <p class="card-subtitle">{{ userStore.userInfo.email }}</p>
        </div>
      </div>
      <button class="action-btn" @click="toggleEdit">{{ isEditing ? '取消' : '编辑资料' }}</button>
    </div>

    <div class="info-group">
      <div class="info-item">
        <label>邮箱：</label>
        <span class="static-text">{{ userStore.userInfo.email }}</span>
      </div>

      <div class="info-item">
        <label>昵称：</label>
        <input
            v-if="isEditing"
            v-model="form.name"
            type="text"
            class="input-field"
            placeholder="请输入昵称"
        />
        <span v-else class="static-text highlight">{{ userStore.userInfo.name }}</span>
      </div>

      <div class="info-item" v-if="isEditing">
        <label>新密码：</label>
        <input
            v-model="form.password1"
            type="password"
            class="input-field"
            placeholder="不修改请留空"
        />
      </div>
      <div class="info-item" v-if="isEditing">
        <label>确认密码：</label>
        <input
            v-model="form.password2"
            type="password"
            class="input-field"
            placeholder="再次输入新密码"
        />
      </div>
      <div class="info-item">
        <label>身份：</label>
        <span class="role-tag" :class="`role-${userStore.userInfo.type || 'user'}`">
          {{
            userStore.userInfo.type === 'user' ? '读者' :
                userStore.userInfo.type === 'author' ? '作者' :
                    userStore.userInfo.type === 'admin' ? '审核员' : '未知角色'
          }}
        </span>
      </div>
    </div>

    <div class="card-footer" v-if="isEditing">
      <button class="save-btn" @click="handleSave">保存修改</button>
    </div>
  </div>
</template>

<style scoped>
.user-profile-card {
  background: linear-gradient(180deg, rgba(255, 255, 255, 0.92), rgba(248, 250, 247, 0.88));
  border: 1px solid var(--line-soft);
  border-radius: 24px;
  box-shadow: var(--shadow-md);
  padding: 25px;
  backdrop-filter: blur(18px);
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 20px;
  padding-bottom: 18px;
  border-bottom: 1px solid var(--line-soft);
}

.profile-intro {
  display: flex;
  gap: 14px;
}

.avatar-badge {
  display: grid;
  place-items: center;
  width: 52px;
  height: 52px;
  border-radius: 18px;
  background: linear-gradient(135deg, var(--accent), var(--highlight));
  color: #fff;
  font-family: "Source Han Serif SC", "STSong", serif;
  font-size: 1.4rem;
  box-shadow: 0 16px 26px rgba(23, 63, 52, 0.2);
}

.card-title {
  margin: 0;
  font-size: 1.15rem;
  color: var(--text-primary);
}

.card-subtitle {
  margin: 6px 0 0;
  color: var(--text-tertiary);
  font-size: 0.88rem;
}

.action-btn {
  min-height: 40px;
  padding: 0 16px;
  background: rgba(255, 255, 255, 0.9);
  border: 1px solid rgba(41, 95, 78, 0.14);
  color: var(--accent);
  border-radius: 999px;
  cursor: pointer;
  font-size: 0.92rem;
  font-weight: 700;
  transition: all 0.24s ease;
}

.action-btn:hover {
  transform: translateY(-1px);
  background: rgba(255, 255, 255, 1);
  box-shadow: var(--shadow-sm);
}

.info-group {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.info-item {
  display: flex;
  align-items: center;
  font-size: 14px;
  min-height: 42px;
  padding: 10px 14px;
  border-radius: 16px;
  background: rgba(255, 255, 255, 0.7);
}

.info-item label {
  width: 80px;
  color: var(--text-tertiary);
}

.static-text {
  color: var(--text-primary);
  font-weight: 700;
  font-size: 15px;
}

.static-text.highlight {
  font-size: 15px;
}

.input-field {
  flex: 1;
  min-height: 42px;
  padding: 0 14px;
  border: 1px solid var(--line-strong);
  border-radius: 12px;
  font-size: 14px;
  outline: none;
  background: #fff;
  transition: border-color 0.2s ease, box-shadow 0.2s ease;
}

.input-field:focus {
  border-color: rgba(41, 95, 78, 0.32);
  box-shadow: 0 0 0 4px rgba(41, 95, 78, 0.08);
}

.role-tag {
  display: inline-flex;
  align-items: center;
  min-height: 32px;
  padding: 0 12px;
  border-radius: 999px;
  font-size: 13px;
  font-weight: 700;
  color: var(--text-primary);
  background: rgba(255, 255, 255, 0.86);
  border: 1px solid var(--line-soft);
}

.role-user {
  background: rgba(41, 95, 78, 0.1);
  color: var(--accent);
}

.role-author {
  background: rgba(201, 107, 44, 0.12);
  color: var(--highlight);
}

.role-admin {
  background: rgba(239, 68, 68, 0.1);
  color: #b45309;
}

.card-footer {
  margin-top: 20px;
  text-align: right;
}

.save-btn {
  min-height: 42px;
  padding: 0 22px;
  background: linear-gradient(135deg, var(--accent), var(--accent-strong));
  color: #fff;
  border: none;
  border-radius: 999px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 700;
  transition: transform 0.24s ease, box-shadow 0.24s ease;
}

.save-btn:hover {
  transform: translateY(-1px);
  box-shadow: 0 14px 26px rgba(23, 63, 52, 0.24);
}

@media (max-width: 720px) {
  .card-header {
    flex-direction: column;
    gap: 16px;
  }

  .action-btn {
    width: 100%;
  }
}
</style>

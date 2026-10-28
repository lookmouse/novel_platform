<script setup>
import { ref, reactive } from 'vue'
import { ElMessage } from 'element-plus'
import { Plus } from '@element-plus/icons-vue'
import axios from 'axios'

const props = defineProps({
  visible: Boolean
})

const emit = defineEmits(['update:visible', 'success'])

const form = reactive({
  title: '',
  categoryId: null,
  description: ''
})

// 封面相关状态
const coverFile = ref(null)    // 存储文件对象
const coverPreview = ref('')   // 存储本地预览地址

const loading = ref(false)

const categoryOptions = [
  { id: 1, name: '科幻小说' },
  { id: 2, name: '古典武侠' },
  { id: 3, name: '玄幻仙侠' },
  { id: 4, name: '赛博朋克' },
  { id: 5, name: '乡村风情' },
  { id: 6, name: '都市小说' }
]

// ✅ 核心修改：在 on-change 中进行校验
const handleCoverChange = (uploadFile) => {
  const rawFile = uploadFile.raw

  // 1. 校验格式
  if (rawFile.type !== 'image/jpeg' && rawFile.type !== 'image/png') {
    ElMessage.error('封面必须是 JPG 或 PNG 格式!')
    // 校验失败，重置为空
    coverFile.value = null
    coverPreview.value = ''
    return
  }

  // 2. 校验大小 (2MB)
  if (rawFile.size / 1024 / 1024 > 4) {
    ElMessage.error('封面大小不能超过 4MB!')
    // 校验失败，重置为空
    coverFile.value = null
    coverPreview.value = ''
    return
  }

  // 3. 校验通过，生成预览并保存文件
  coverPreview.value = URL.createObjectURL(rawFile)
  coverFile.value = rawFile
}

const handleSubmit = async () => {
  // 基础非空校验
  if (!coverFile.value) return ElMessage.warning('请先上传书皮')
  if (!form.title) return ElMessage.warning('请先输入书名')
  if (!form.categoryId) return ElMessage.warning('请先选择分类')
  if (!form.description) return ElMessage.warning('请先输入简介')

  loading.value = true
  try {
    const formData = new FormData()
    formData.append('book_name', form.title)
    formData.append('category_id', form.categoryId)
    formData.append('description', form.description)
    formData.append('cover_image', coverFile.value)

    // 调用后端接口
    // 注意：确保你的后端(Hertz)已经配置了足够的 MaxRequestBodySize，否则大文件仍可能被后端拒绝
    const res = await axios.post('/api/bff_user/author/create_book', formData)

    // 假设后端返回结构如下，请根据实际情况调整
    if (res.data.base && res.data.base.code === 0) {
      ElMessage.success('发布成功！')
      emit('success')
      handleClose()
      // 跳转逻辑
      window.location.href = `/author/book/${res.data.book_id}?new_book=true`
    } else {
      ElMessage.error(res.data.message || '创建失败')
    }
  } catch (err) {
    console.error(err)
    // 细化错误提示
    if (err.response && err.response.status === 413) {
      ElMessage.error('图片依然过大，被服务器拒绝了')
    } else {
      ElMessage.error('网络请求失败')
    }
  } finally {
    loading.value = false
  }
}

const handleClose = () => {
  emit('update:visible', false)
  // 重置表单
  form.title = ''
  form.categoryId = null
  form.description = ''
  // 清空封面
  coverFile.value = null
  coverPreview.value = ''
}
</script>

<template>
  <el-dialog
      :model-value="visible"
      title="📚 发布新书"
      width="640px"
      top="5vh"
      @close="handleClose"
      class="create-book-dialog"
  >
    <div class="form-body">

      <div class="form-item">
        <label class="required">封面</label>
        <div class="cover-wrapper">
          <el-upload
              class="cover-uploader"
              :show-file-list="false"
              :auto-upload="false"
              :on-change="handleCoverChange"
              accept="image/jpeg,image/png"
          >
            <img v-if="coverPreview" :src="coverPreview" class="cover-image" />
            <el-icon v-else class="cover-uploader-icon"><Plus /></el-icon>
          </el-upload>
          <span class="upload-tip">支持 jpg/png，建议比例 3:4，小于 2MB</span>
        </div>
      </div>

      <div class="form-item">
        <label class="required">书名</label>
        <el-input
            v-model="form.title"
            placeholder="给你的作品起个响亮的名字吧"
            maxlength="50"
            show-word-limit
        />
      </div>

      <div class="form-item">
        <label class="required">分类</label>
        <div class="category-group">
          <div
              v-for="item in categoryOptions"
              :key="item.id"
              class="cat-item"
              :class="{ active: form.categoryId === item.id }"
              @click="form.categoryId = item.id"
          >
            {{ item.name }}
          </div>
        </div>
      </div>

      <div class="form-item">
        <label class="required">简介</label>
        <el-input
            v-model="form.description"
            type="textarea"
            :rows="10"
            placeholder="简要介绍一下你的故事核心..."
            maxlength="500"
            show-word-limit
        />
      </div>
    </div>

    <template #footer>
      <span class="dialog-footer">
        <el-button @click="handleClose">取消</el-button>
        <el-button type="primary" :loading="loading" @click="handleSubmit">
          立即发布
        </el-button>
      </span>
    </template>
  </el-dialog>
</template>

<style scoped>
/* 表单布局 */
.form-body {
  padding: 20px 20px 10px;
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.form-item {
  display: flex;
  align-items: flex-start;
  gap: 15px;
}

.form-item label {
  width: 50px;
  text-align: right;
  font-weight: 500;
  color: #606266;
  margin-top: 6px;
  flex-shrink: 0;
}

.required::before {
  content: '*';
  color: #f56c6c;
  margin-right: 4px;
}

/* 分类选择器样式 */
.category-group {
  flex: 1;
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.cat-item {
  padding: 6px 16px;
  background-color: #fff;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  font-size: 13px;
  color: #606266;
  cursor: pointer;
  transition: all 0.2s;
  user-select: none;
}

.cat-item:hover {
  color: #409EFF;
  border-color: #c6e2ff;
  background-color: #ecf5ff;
}

/* 选中状态 */
.cat-item.active {
  background-color: #409EFF;
  border-color: #409EFF;
  color: white;
  box-shadow: 0 2px 6px rgba(64, 158, 255, 0.2);
}

/* 封面上传样式 */
.cover-wrapper {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.cover-uploader {
  border: 1px dashed #dcdfe6;
  border-radius: 6px;
  cursor: pointer;
  position: relative;
  overflow: hidden;
  transition: border-color 0.3s;
  width: 105px;
  height: 140px;
  display: flex;
  justify-content: center;
  align-items: center;
  background-color: #fafafa;
}

.cover-uploader:hover {
  border-color: #409EFF;
}

.cover-uploader-icon {
  font-size: 24px;
  color: #8c939d;
  width: 105px;
  height: 140px;
  display: flex;
  justify-content: center;
  align-items: center;
}

.cover-image {
  width: 105px;
  height: 140px;
  display: block;
  object-fit: cover;
}

.upload-tip {
  font-size: 12px;
  color: #999;
}
</style>
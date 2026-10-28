<script setup>
import { computed, ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { View, User, Timer, Document } from '@element-plus/icons-vue'
import Header from '../components/Header.vue'
import UserProfile from '../components/UserProfile.vue'
import authRequest from "@/utils/auth_request.js";
import AuditDiffDrawer from '../components/AuditDiffDrawer.vue'

// --- 1. 常量定义 ---
const TaskType = {
  NEW_BOOK: 1,
  NEW_VOLUME: 11,
  NEW_CHAPTER: 21,
  UPDATE_BOOK: 4,
  UPDATE_VOLUME: 14,
  UPDATE_CHAPTER: 24,
}

const submitting = ref(false)
const AuditAction = {
  PASS: 1,
  REJECT: 2
}

// --- 2. 状态定义 ---
const auditList = ref([])
const currentItem = ref(null)
const drawerVisible = ref(false)
const activeMainTab = ref('records')
const activeTaskTab = ref('pending')

// 分页相关
const pageSize = ref(20)
const currentPageMap = ref({
  pending: 1,
  reviewed: 1
})
const totalMap = ref({
  pending: 0,
  reviewed: 0
})
const configSaving = ref(false)
const agentConfig = ref({
  auto_review_enabled: true,
  tasks_per_minute: 60,
  rules: []
})

const enabledRuleCount = computed(() => agentConfig.value.rules.filter(rule => rule.enabled).length)
const currentPage = computed(() => currentPageMap.value[activeTaskTab.value] || 1)
const total = computed(() => totalMap.value[activeTaskTab.value] || 0)
const currentTabLabel = computed(() => activeTaskTab.value === 'pending' ? '待审核任务' : '已审核任务')
const overviewPrimaryLabel = computed(() => activeMainTab.value === 'records' ? currentTabLabel.value : '自动审核')
const overviewPrimaryValue = computed(() => activeMainTab.value === 'records' ? total.value : (agentConfig.value.auto_review_enabled ? '开启' : '关闭'))
const overviewSecondaryLabel = computed(() => activeMainTab.value === 'records' ? '启用规则数' : '审核速率(条/分钟)')
const overviewSecondaryValue = computed(() => activeMainTab.value === 'records' ? enabledRuleCount.value : (Number(agentConfig.value.tasks_per_minute) || 1))

const reviewScopeMap = {
  pending: 1,
  reviewed: 2
}

const DecisionSource = {
  PENDING: 'pending_queue',
  MANUAL: 'manual_admin',
  AGENT_LEGACY: 'agent_auto',
  AGENT_RULE: 'agent_rule_auto',
  AGENT_MODEL: 'agent_model_auto'
}

// --- 3. 核心逻辑 ---
const getAuditTaskList = async () => {
  try {
    const res = await authRequest.get(`/api/bff_user/admin/get_audit_tasks`, {
      params: {
        page_index: currentPage.value,
        page_size: pageSize.value,
        review_scope: reviewScopeMap[activeTaskTab.value]
      }
    })

    if (res.data.code === 0) {
      auditList.value = res.data.data.tasks || []
      totalMap.value[activeTaskTab.value] = Number(res.data.data.total) || 0
    } else {
      ElMessage.error(res.data.message)
    }
  } catch (err) {
    console.error(err)
    ElMessage.error("加载审核任务失败")
  }
}

const safeParse = (value, fallback = []) => {
  if (!value) return fallback
  if (Array.isArray(value)) return value
  try {
    return JSON.parse(value)
  } catch (error) {
    return fallback
  }
}

const normalizeRule = (rule, index) => ({
  id: rule.id || `rule_${index + 1}`,
  category: rule.category || `规则 ${index + 1}`,
  description: rule.description || '',
  enabled: rule.enabled !== false,
  priority: Number(rule.priority) || 0,
  threshold: Number(rule.threshold) || 1,
  reject_reason: rule.reject_reason || '',
  keywords: Array.isArray(rule.keywords) ? rule.keywords : [],
  regex_patterns: Array.isArray(rule.regex_patterns) ? rule.regex_patterns : [],
})

const ruleKeywordsText = (rule) => (rule.keywords || []).join('\n')
const ruleRegexText = (rule) => (rule.regex_patterns || []).join('\n')

const fetchAgentConfig = async () => {
  try {
    const res = await authRequest.get('/api/bff_user/admin/audit_agent_config')
    if (res.data.code === 0) {
      const data = res.data.data || {}
      agentConfig.value = {
        auto_review_enabled: data.auto_review_enabled !== false,
        tasks_per_minute: Number(data.tasks_per_minute) || 60,
        rules: safeParse(data.rules_json, []).map(normalizeRule)
      }
    } else {
      ElMessage.error(res.data.message || '加载审核 agent 配置失败')
    }
  } catch (error) {
    console.error(error)
    ElMessage.error('加载审核 agent 配置失败')
  }
}

const saveAgentConfig = async () => {
  if (configSaving.value) return
  configSaving.value = true
  try {
    const payload = {
      auto_review_enabled: agentConfig.value.auto_review_enabled,
      tasks_per_minute: Number(agentConfig.value.tasks_per_minute) || 1,
      rules_json: JSON.stringify(agentConfig.value.rules.map(rule => ({
        ...rule,
        keywords: rule.keywords,
        regex_patterns: rule.regex_patterns
      })))
    }
    const res = await authRequest.post('/api/bff_user/admin/audit_agent_config', payload)
    if (res.data.code === 0) {
      ElMessage.success('审核 agent 配置已保存')
      fetchAgentConfig()
    } else {
      ElMessage.error(res.data.message || '保存审核 agent 配置失败')
    }
  } catch (error) {
    console.error(error)
    ElMessage.error('保存审核 agent 配置失败')
  } finally {
    configSaving.value = false
  }
}

const updateRuleKeywords = (rule, value) => {
  rule.keywords = value
      .split('\n')
      .map(item => item.trim())
      .filter(Boolean)
}

const updateRuleRegex = (rule, value) => {
  rule.regex_patterns = value
      .split('\n')
      .map(item => item.trim())
      .filter(Boolean)
}

const handleCurrentChange = (val) => {
  currentPageMap.value[activeTaskTab.value] = val
  getAuditTaskList()
}

const handleSizeChange = (val) => {
  pageSize.value = val
  currentPageMap.value.pending = 1
  currentPageMap.value.reviewed = 1
  getAuditTaskList()
}

const handleTaskTabChange = () => {
  if (!currentPageMap.value[activeTaskTab.value]) {
    currentPageMap.value[activeTaskTab.value] = 1
  }
  getAuditTaskList()
}

const handleMainTabChange = (name) => {
  if (name === 'config') {
    fetchAgentConfig()
    return
  }
  getAuditTaskList()
}

// --- 4. 交互逻辑 ---
const handleAudit = (row) => {
  currentItem.value = row
  drawerVisible.value = true
}

// 处理通过
const handlePass = () => {
  const isOverride = currentItem.value?.status !== 0
  ElMessageBox.confirm(
      isOverride ? '确定将当前审核结果改为通过吗？' : '确定要通过此审核任务吗？',
      isOverride ? '改判确认' : '通过确认',
      { confirmButtonText: isOverride ? '改为通过' : '通过', cancelButtonText: '取消', type: 'success' }
  ).then(() => {
    completeAudit(AuditAction.PASS, "")
  }).catch(() => {})
}

// 处理驳回
const handleReject = () => {
  const isOverride = currentItem.value?.status !== 0
  ElMessageBox.prompt(isOverride ? '请输入改判为驳回的原因，反馈给作者：' : '请输入驳回原因，反馈给作者：', isOverride ? '改判确认' : '驳回确认', {
    confirmButtonText: isOverride ? '改为驳回' : '确认驳回',
    cancelButtonText: '取消',
    inputPattern: /\S+/,
    inputErrorMessage: '驳回的原因不能为空',
    inputType: 'textarea'
  }).then(({ value }) => {
    completeAudit(AuditAction.REJECT, value)
  }).catch(() => {})
}

// 提交 API
const completeAudit = async (actionType, reason) => {
  if (submitting.value) return
  submitting.value = true
  try {
    const isOverride = currentItem.value?.status !== 0
    const payload = {
      id: currentItem.value.id,
      action_type: actionType,
      reject_reason: reason
    }
    const res = await authRequest.post('/api/bff_user/admin/complete_audit_task', payload)
    if (res.data.code === 0) {
      const msg = actionType === AuditAction.PASS
          ? (isOverride ? '审核结果已改为通过。' : '审核通过，已发布！')
          : (isOverride ? '审核结果已改为驳回。' : '已驳回该申请。')
      ElMessage.success(msg)
      drawerVisible.value = false
      getAuditTaskList()
    } else {
      ElMessage.error(res.data.message || '操作失败')
    }
  } catch (err) {
    console.error("审核提交异常:", err)
    ElMessage.error('网络请求失败，请稍后重试')
  } finally {
    submitting.value = false
  }
}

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
    0: { type: 'warning', text: '待审核' },
    1: { type: 'success', text: '已通过' },
    2: { type: 'danger', text: '已驳回' }
  }
  return map[status] || { type: 'info', text: '未知' }
}

const getReviewerText = (reviewerId, status) => {
  const id = Number(reviewerId)
  if (status === 0) return '待审核'
  if (id === -1) return '审核Agent'
  if (id > 0) return `管理员#${id}`
  return '未知审核人'
}

const getReviewerTag = (reviewerId, status) => {
  const id = Number(reviewerId)
  if (status === 0) return 'warning'
  if (id === -1) return 'success'
  if (id > 0) return 'primary'
  return 'info'
}

const formatTimestamp = (value) => {
  if (!value) return '暂无'
  const date = typeof value === 'number' ? new Date(value) : new Date(Number(value))
  if (Number.isNaN(date.getTime())) return String(value)
  return date.toLocaleString()
}

const getHitSummary = (row) => {
  const hitList = safeParse(row.hit_details, [])
  if (!Array.isArray(hitList) || hitList.length === 0) {
    return row.reject_reason || '未命中规则'
  }
  return hitList
      .map(item => `${item.category}${item.matched_terms?.length ? `(${item.matched_terms.join('、')})` : ''}`)
      .join('；')
}

const resolveDecisionSource = (row) => {
  const source = row?.decision_source
  if (source && source !== DecisionSource.AGENT_LEGACY) return source
  if (Number(row?.reviewer_id) === -1) {
    const hitList = safeParse(row?.hit_details, [])
    return Array.isArray(hitList) && hitList.length > 0 ? DecisionSource.AGENT_RULE : DecisionSource.AGENT_MODEL
  }
  return source || DecisionSource.PENDING
}

const getDecisionSourceMeta = (row) => {
  const source = resolveDecisionSource(row)
  if (source === DecisionSource.MANUAL) {
    return { type: 'primary', text: '人工审核' }
  }
  if (source === DecisionSource.AGENT_RULE) {
    return { type: 'danger', text: '规则引擎拦截' }
  }
  if (source === DecisionSource.AGENT_MODEL) {
    return { type: 'success', text: '模型语义审核' }
  }
  if (source === DecisionSource.PENDING) {
    return { type: 'warning', text: '待处理' }
  }
  return { type: 'info', text: '未知来源' }
}

const canManualAudit = (row) => row?.status === 0

onMounted(() => {
  fetchAgentConfig()
  getAuditTaskList()
})
</script>

<template>
  <div class="workspace-layout workspace-shell">
    <Header mode="workspace" />
    <div class="workspace-container workspace-main">
      <div class="admin-layout-wrapper">
        <aside class="sidebar">
          <UserProfile />
        </aside>

        <div class="main-panel">
          <section class="overview-banner">
            <div>
              <h1 class="panel-hero-title">审核 Agent 控制台</h1>
              <p class="panel-hero-subtitle">自动处理文本色情、暴力、敏感政治内容审核，并在这里统一调规则、调速率、查审核记录。</p>
            </div>
            <div class="overview-stats">
              <div class="overview-stat">
                <span>{{ overviewPrimaryLabel }}</span>
                <strong>{{ overviewPrimaryValue }}</strong>
              </div>
              <div class="overview-stat">
                <span>{{ overviewSecondaryLabel }}</span>
                <strong>{{ overviewSecondaryValue }}</strong>
              </div>
            </div>
          </section>

          <el-tabs v-model="activeMainTab" class="main-tabs" @tab-change="handleMainTabChange">
            <el-tab-pane label="审核记录" name="records">
              <div class="records-pane">
                <div class="panel-header">
                  <div class="header-left">
                    <el-icon class="header-icon" :size="24" color="#F56C6C"><Document /></el-icon>
                    <span class="header-title">审核记录</span>
                  </div>
                  <div class="header-right">
                    <el-tag type="danger" effect="dark" round>{{ currentTabLabel }} / 第 {{ currentPage }} 页</el-tag>
                  </div>
                </div>

                <el-tabs v-model="activeTaskTab" class="audit-tabs" @tab-change="handleTaskTabChange">
                  <el-tab-pane label="待审核任务" name="pending" />
                  <el-tab-pane label="已审核任务" name="reviewed" />
                </el-tabs>

                <el-table
                    :data="auditList"
                    style="width: 100%; flex: 1;"
                    size="large"
                    :header-cell-style="{background:'#f9fafc', color:'#606266', fontWeight:'600'}"
                >
                  <el-table-column label="类型" min-width="140" align="center">
                    <template #default="scope">
                      <el-tag :type="getTypeTag(scope.row.task_type)" effect="plain">
                        {{ getTypeText(scope.row.task_type) }}
                      </el-tag>
                    </template>
                  </el-table-column>

                  <el-table-column label="任务ID" min-width="220" header-align="center">
                    <template #default="scope">
                      <div class="content-title-cell">
                        <span class="task-id">TaskID: {{ scope.row.task_id }}</span>
                      </div>
                    </template>
                  </el-table-column>

                  <el-table-column prop="user_id" label="提交人ID" min-width="150" align="center">
                    <template #default="scope">
                      <div class="center-flex-cell">
                        <el-icon><User /></el-icon>
                        <span>{{ scope.row.user_id }}</span>
                      </div>
                    </template>
                  </el-table-column>

                  <el-table-column prop="created_at" label="提交时间" min-width="200" align="center">
                    <template #default="scope">
                      <div class="center-flex-cell">
                        <el-icon><Timer /></el-icon>
                        <span>{{ formatTimestamp(scope.row.created_at) }}</span>
                      </div>
                    </template>
                  </el-table-column>

                  <el-table-column label="审核状态" min-width="140" align="center">
                    <template #default="scope">
                      <el-tag :type="getStatusTag(scope.row.status).type" effect="plain">
                        {{ getStatusTag(scope.row.status).text }}
                      </el-tag>
                    </template>
                  </el-table-column>

                  <el-table-column label="审核人" min-width="140" align="center">
                    <template #default="scope">
                      <el-tag :type="getReviewerTag(scope.row.reviewer_id, scope.row.status)" effect="plain">
                        {{ getReviewerText(scope.row.reviewer_id, scope.row.status) }}
                      </el-tag>
                    </template>
                  </el-table-column>

                  <el-table-column label="审核结果" min-width="240" align="left">
                    <template #default="scope">
                      <div class="result-cell">
                        <el-tag size="small" effect="plain" :type="getDecisionSourceMeta(scope.row).type">
                          {{ getDecisionSourceMeta(scope.row).text }}
                        </el-tag>
                        <span class="result-text">{{ getHitSummary(scope.row) }}</span>
                      </div>
                    </template>
                  </el-table-column>

                  <el-table-column label="完成时间" min-width="200" align="center">
                    <template #default="scope">
                      <div class="center-flex-cell">
                        <el-icon><Timer /></el-icon>
                        <span>{{ formatTimestamp(scope.row.reviewed_at) }}</span>
                      </div>
                    </template>
                  </el-table-column>

                  <el-table-column label="操作" min-width="140" align="center" fixed="right">
                    <template #default="scope">
                      <el-button type="primary" link :icon="View" @click="handleAudit(scope.row)">
                        {{ canManualAudit(scope.row) ? '审核' : '查看' }}
                      </el-button>
                    </template>
                  </el-table-column>

                  <template #empty>
                    <el-empty :description="activeTaskTab === 'pending' ? '暂无待审核任务' : '暂无已审核任务'" :image-size="80"/>
                  </template>
                </el-table>

                <div class="pagination-wrapper">
                  <el-pagination
                      background
                      layout="prev, pager, next"
                      :current-page="currentPage"
                      v-model:page-size="pageSize"
                      :page-sizes="[10, 20, 50, 100]"
                      :total="total"
                      @size-change="handleSizeChange"
                      @current-change="handleCurrentChange"
                  />
                </div>
              </div>
            </el-tab-pane>

            <el-tab-pane label="Agent 配置" name="config">
              <section class="config-panel">
                <div class="config-panel__header">
                  <div>
                    <h2>Agent 配置</h2>
                    <p>任务进入审核库后会先走规则引擎快速拦截，再交给大模型做语义判断。这里统一维护开关、速率和可扩展规则。</p>
                  </div>
                  <div class="config-panel__actions">
                    <el-button @click="fetchAgentConfig">重新加载</el-button>
                    <el-button type="primary" :loading="configSaving" @click="saveAgentConfig">保存配置</el-button>
                  </div>
                </div>

                <div class="config-grid">
                  <div class="config-stat-card">
                    <span>自动审核开关</span>
                    <el-switch v-model="agentConfig.auto_review_enabled" inline-prompt active-text="开" inactive-text="关" />
                    <small>关闭后任务会留在待审核状态，方便人工介入。</small>
                  </div>

                  <div class="config-stat-card">
                    <span>审核速率</span>
                    <div class="config-rate-row">
                      <el-input-number v-model="agentConfig.tasks_per_minute" :min="1" :max="600" />
                      <strong>条/分钟</strong>
                    </div>
                    <small>worker 会按这个速率拉取待处理任务。这里就是后台调速的位置。</small>
                  </div>
                </div>

                <div class="config-grid config-grid--meta">
                  <div class="config-stat-card">
                    <span>审核链路</span>
                    <small>阶段 1：规则引擎命中后直接驳回，并记录命中的规则模板和关键词。</small>
                    <small>阶段 2：规则通过后提交给大模型做语义审核，避免只靠关键词误判或漏判。</small>
                  </div>
                  <div class="config-stat-card">
                    <span>模型接入</span>
                    <small>语义审核通过 `svc_audit` 的 DeepSeek API 配置接入，模型名称和超时都做成环境变量可调。</small>
                  </div>
                </div>

                <div class="rule-list">
                  <article v-for="rule in agentConfig.rules" :key="rule.id" class="rule-card">
                    <div class="rule-card__header">
                      <div>
                        <h3>{{ rule.category }}</h3>
                        <p>{{ rule.description || '通过关键词/正则命中后自动驳回。' }}</p>
                      </div>
                      <div class="rule-card__meta">
                        <el-switch v-model="rule.enabled" inline-prompt active-text="启用" inactive-text="停用" />
                        <el-tag effect="plain">优先级 {{ rule.priority }}</el-tag>
                        <el-tag effect="plain" type="warning">阈值 {{ rule.threshold }}</el-tag>
                      </div>
                    </div>

                    <div class="rule-form-grid">
                      <div class="rule-form-item">
                        <label>关键词词库</label>
                        <el-input
                            :model-value="ruleKeywordsText(rule)"
                            type="textarea"
                            :rows="5"
                            placeholder="每行一个关键词"
                            @update:model-value="value => updateRuleKeywords(rule, value)"
                        />
                      </div>
                      <div class="rule-form-item">
                        <label>正则规则</label>
                        <el-input
                            :model-value="ruleRegexText(rule)"
                            type="textarea"
                            :rows="5"
                            placeholder="每行一个正则表达式，可留空"
                            @update:model-value="value => updateRuleRegex(rule, value)"
                        />
                      </div>
                    </div>

                    <div class="rule-form-item">
                      <label>驳回原因模板</label>
                      <el-input v-model="rule.reject_reason" placeholder="作者收到的默认驳回说明" />
                    </div>
                  </article>
                </div>
              </section>
            </el-tab-pane>
          </el-tabs>

        </div>
      </div>
    </div>

    <AuditDiffDrawer
        v-model:visible="drawerVisible"
        :task="currentItem"
        :mode="currentItem?.status === 0 ? 'audit' : 'read'"
        :loading="submitting"
        :show-actions="true"
        @approve="handlePass"
        @reject="handleReject"
    />

  </div>
</template>

<style scoped>
.workspace-layout { display: flex; flex-direction: column; min-height: 100vh; width: 100%; }
.workspace-container { flex: 1; width: 100%; overflow-y: auto; }
.admin-layout-wrapper { display: flex; gap: 24px; width: 100%; min-width: 0; align-items: flex-start; }

.sidebar { width: 280px; flex-shrink: 0; }

.main-panel {
  flex: 1;
  min-width: 0;
  background: linear-gradient(180deg, rgba(255, 255, 255, 0.92), rgba(248, 250, 247, 0.86));
  border-radius: 28px;
  border: 1px solid var(--line-soft);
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
    linear-gradient(135deg, rgba(255, 239, 238, 0.92), rgba(255, 255, 255, 0.8)),
    linear-gradient(180deg, rgba(255,255,255,0.22), transparent);
  border: 1px solid rgba(244, 63, 94, 0.12);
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
  grid-template-columns: repeat(2, minmax(140px, 1fr));
  gap: 12px;
  min-width: 300px;
}

.overview-stat {
  padding: 16px 18px;
  border-radius: 18px;
  background: rgba(255, 255, 255, 0.76);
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

.panel-header { display: flex; justify-content: space-between; align-items: center; padding-bottom: 24px; border-bottom: 1px solid var(--line-soft); margin-bottom: 20px; }
.header-left { display: flex; align-items: center; gap: 12px; }
.header-title { font-size: 22px; font-weight: 700; color: var(--text-primary); }

.main-tabs {
  margin-top: 4px;
}

.main-tabs :deep(.el-tabs__header) {
  margin-bottom: 24px;
}

.records-pane {
  min-height: 520px;
  display: flex;
  flex-direction: column;
}

.audit-tabs {
  margin-bottom: 16px;
}

.config-panel {
  padding: 24px;
  border-radius: 24px;
  background: rgba(255, 255, 255, 0.82);
  border: 1px solid var(--line-soft);
  box-shadow: var(--shadow-sm);
}

.config-panel__header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 20px;
}

.config-panel__header h2 {
  margin: 0;
  font-size: 22px;
  color: var(--text-primary);
}

.config-panel__header p {
  margin: 8px 0 0;
  max-width: 720px;
  color: var(--text-secondary);
  line-height: 1.7;
}

.config-panel__actions {
  display: flex;
  gap: 12px;
}

.config-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(220px, 1fr));
  gap: 16px;
  margin-bottom: 20px;
}

.config-grid--meta {
  margin-bottom: 20px;
}

.config-stat-card {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding: 18px;
  border-radius: 18px;
  border: 1px solid var(--line-soft);
  background: linear-gradient(180deg, rgba(255,255,255,0.95), rgba(247, 249, 245, 0.92));
}

.config-stat-card span {
  color: var(--text-primary);
  font-weight: 600;
}

.config-stat-card small {
  color: var(--text-secondary);
  line-height: 1.6;
}

.config-rate-row {
  display: flex;
  align-items: center;
  gap: 12px;
}

.rule-list {
  display: grid;
  gap: 16px;
}

.rule-card {
  padding: 20px;
  border-radius: 20px;
  border: 1px solid var(--line-soft);
  background: linear-gradient(180deg, rgba(255,255,255,0.95), rgba(248, 250, 247, 0.9));
}

.rule-card__header {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 16px;
}

.rule-card__header h3 {
  margin: 0;
  font-size: 18px;
  color: var(--text-primary);
}

.rule-card__header p {
  margin: 8px 0 0;
  color: var(--text-secondary);
  line-height: 1.65;
}

.rule-card__meta {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.rule-form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(220px, 1fr));
  gap: 16px;
  margin-bottom: 16px;
}

.rule-form-item {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.rule-form-item label {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-primary);
}

.content-title-cell { display: flex; flex-direction: column; align-items: center;}
.task-id { font-size: 13px; color: var(--text-primary); font-family: monospace; margin-bottom: 2px; }

.result-text {
  display: -webkit-box;
  overflow: hidden;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  line-height: 1.6;
  color: var(--text-secondary);
}

.result-cell {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.center-flex-cell {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  color: var(--text-secondary);
  white-space: nowrap;
}

.pagination-wrapper {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
  padding-top: 20px;
  border-top: 1px solid var(--line-soft);
  margin-top: auto;
}

@media (max-width: 1120px) {
  .admin-layout-wrapper {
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

  .config-panel__header,
  .rule-card__header {
    flex-direction: column;
  }

  .config-grid,
  .rule-form-grid {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 760px) {
  .main-panel {
    padding: 20px;
  }

  .overview-stats {
    grid-template-columns: 1fr;
  }

  .config-panel__actions {
    width: 100%;
    flex-direction: column;
  }
}
</style>

<template>
  <div>
    <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px">
      <h2>岗位列表</h2>
      <el-input v-model="keyword" placeholder="搜索岗位" style="width: 300px" @keyup.enter="search" clearable>
        <template #append>
          <el-button @click="search"><el-icon><Search /></el-icon></el-button>
        </template>
      </el-input>
    </div>

    <el-row :gutter="20" v-loading="loading">
      <el-col :span="8" v-for="job in jobs" :key="job.id" style="margin-bottom: 20px">
        <el-card shadow="hover" class="job-card">
          <template #header>
            <div style="display: flex; justify-content: space-between; align-items: center">
              <span class="job-title">{{ job.title }}</span>
              <el-tag type="success">{{ job.salary || '面议' }}</el-tag>
            </div>
          </template>
          <p class="job-location"><el-icon><Location /></el-icon> {{ job.location || '不限' }}</p>
          <p class="job-desc">{{ job.description?.substring(0, 100) }}...</p>
          <div style="display: flex; justify-content: space-between; align-items: center; margin-top: 16px">
            <span class="job-time">{{ job.created_at }}</span>
            <el-button type="primary" size="small" @click="handleApply(job)">投递简历</el-button>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-empty v-if="!loading && jobs.length === 0" description="暂无岗位" />

    <el-pagination style="margin-top: 20px; justify-content: center" background layout="total, prev, pager, next"
      :total="total" :page-size="pageSize" v-model:current-page="page" @current-change="loadJobs" />

    <el-dialog v-model="detailVisible" :title="currentJob?.title" width="600px">
      <el-descriptions :column="1" border>
        <el-descriptions-item label="工作地点">{{ currentJob?.location || '不限' }}</el-descriptions-item>
        <el-descriptions-item label="薪资范围">{{ currentJob?.salary || '面议' }}</el-descriptions-item>
        <el-descriptions-item label="岗位描述">{{ currentJob?.description }}</el-descriptions-item>
        <el-descriptions-item label="岗位要求">{{ currentJob?.requirements }}</el-descriptions-item>
      </el-descriptions>
      <template #footer>
        <el-button @click="detailVisible = false">关闭</el-button>
        <el-button type="primary" @click="confirmApply" :loading="applying">确认投递</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { listJobs, apply } from '../api'

const router = useRouter()
const loading = ref(false)
const applying = ref(false)
const jobs = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 9
const keyword = ref('')
const detailVisible = ref(false)
const currentJob = ref(null)

const loadJobs = async () => {
  loading.value = true
  try {
    const res = await listJobs({ page: page.value, page_size: pageSize, keyword: keyword.value })
    jobs.value = res.jobs || []
    total.value = res.total || 0
  } catch (e) {
    ElMessage.error('加载失败')
  } finally {
    loading.value = false
  }
}

const search = () => {
  page.value = 1
  loadJobs()
}

const handleApply = (job) => {
  const token = localStorage.getItem('token')
  if (!token) {
    ElMessage.warning('请先登录')
    router.push('/login')
    return
  }
  currentJob.value = job
  detailVisible.value = true
}

const confirmApply = async () => {
  applying.value = true
  try {
    await apply({ job_id: currentJob.value.id })
    ElMessage.success('投递成功')
    detailVisible.value = false
  } catch (e) {
    ElMessage.error(e.error || '投递失败，请确保已完善个人资料并上传简历')
  } finally {
    applying.value = false
  }
}

onMounted(loadJobs)
</script>

<style scoped>
.job-card {
  height: 100%;
}
.job-title {
  font-size: 16px;
  font-weight: bold;
  color: #333;
}
.job-location {
  color: #666;
  font-size: 14px;
  display: flex;
  align-items: center;
  gap: 4px;
}
.job-desc {
  color: #999;
  font-size: 13px;
  line-height: 1.6;
  height: 60px;
  overflow: hidden;
}
.job-time {
  color: #999;
  font-size: 12px;
}
</style>

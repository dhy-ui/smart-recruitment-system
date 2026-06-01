<template>
  <div>
    <h2>投递管理</h2>
    <el-table :data="applications" border stripe v-loading="loading">
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="job_title" label="岗位名称" width="180" />
      <el-table-column prop="candidate_name" label="候选人" width="120" />
      <el-table-column prop="candidate_phone" label="电话" width="140" />
      <el-table-column prop="candidate_education" label="学历" width="100" />
      <el-table-column prop="candidate_school" label="院校" width="150" />
      <el-table-column prop="candidate_skills" label="技能" width="200" />
      <el-table-column prop="status" label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="statusType(row.status)">{{ statusText(row.status) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="created_at" label="投递时间" width="180" />
      <el-table-column label="简历" width="100" fixed="right">
        <template #default="{ row }">
          <el-button size="small" type="primary" @click="downloadResume(row.resume_url)" :disabled="!row.resume_url">
            下载
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-pagination style="margin-top: 20px; justify-content: flex-end" background layout="total, prev, pager, next"
      :total="total" :page-size="pageSize" v-model:current-page="page" @current-change="loadApplications" />
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { listApplicationsForHR, getDownloadURL } from '../api'

const loading = ref(false)
const applications = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 10

const statusText = (s) => ({ 1: '已投递', 2: '已查看', 3: '通过', 4: '拒绝' }[s] || '未知')
const statusType = (s) => ({ 1: '', 2: 'warning', 3: 'success', 4: 'danger' }[s] || 'info')

const loadApplications = async () => {
  loading.value = true
  try {
    const res = await listApplicationsForHR({ page: page.value, page_size: pageSize })
    applications.value = res.applications || []
    total.value = res.total || 0
  } catch (e) {
    ElMessage.error('加载失败')
  } finally {
    loading.value = false
  }
}

const downloadResume = async (fileKey) => {
  if (!fileKey) return
  try {
    const res = await getDownloadURL({ file_key: fileKey })
    window.open(res.download_url, '_blank')
  } catch (e) {
    ElMessage.error('获取下载链接失败')
  }
}

onMounted(loadApplications)
</script>

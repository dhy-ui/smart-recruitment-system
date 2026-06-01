<template>
  <div>
    <h2>我的投递</h2>
    <el-table :data="applications" border stripe v-loading="loading">
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="job_title" label="岗位名称" />
      <el-table-column prop="status" label="状态" width="120">
        <template #default="{ row }">
          <el-tag :type="statusType(row.status)">{{ statusText(row.status) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="created_at" label="投递时间" width="180" />
    </el-table>

    <el-empty v-if="!loading && applications.length === 0" description="暂无投递记录" />

    <el-pagination style="margin-top: 20px; justify-content: flex-end" background layout="total, prev, pager, next"
      :total="total" :page-size="pageSize" v-model:current-page="page" @current-change="loadApplications" />
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { listMyApplications } from '../api'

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
    const res = await listMyApplications({ page: page.value, page_size: pageSize })
    applications.value = res.applications || []
    total.value = res.total || 0
  } catch (e) {
    ElMessage.error('加载失败')
  } finally {
    loading.value = false
  }
}

onMounted(loadApplications)
</script>

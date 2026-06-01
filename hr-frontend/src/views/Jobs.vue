<template>
  <div>
    <div style="display: flex; justify-content: space-between; margin-bottom: 20px">
      <h2>岗位管理</h2>
      <el-button type="primary" @click="showDialog()">新增岗位</el-button>
    </div>

    <el-table :data="jobs" border stripe v-loading="loading">
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="title" label="岗位名称" width="200" />
      <el-table-column prop="location" label="工作地点" width="120" />
      <el-table-column prop="salary" label="薪资" width="120" />
      <el-table-column prop="status" label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="row.status === 1 ? 'success' : 'info'">
            {{ row.status === 1 ? '上架' : '下架' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="created_at" label="创建时间" width="180" />
      <el-table-column label="操作" width="200" fixed="right">
        <template #default="{ row }">
          <el-button size="small" @click="showDialog(row)">编辑</el-button>
          <el-button size="small" type="danger" @click="handleDelete(row.id)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-pagination style="margin-top: 20px; justify-content: flex-end" background layout="total, prev, pager, next"
      :total="total" :page-size="pageSize" v-model:current-page="page" @current-change="loadJobs" />

    <el-dialog v-model="dialogVisible" :title="form.id ? '编辑岗位' : '新增岗位'" width="600px">
      <el-form :model="form" :rules="rules" ref="formRef" label-width="100px">
        <el-form-item label="岗位名称" prop="title">
          <el-input v-model="form.title" />
        </el-form-item>
        <el-form-item label="工作地点" prop="location">
          <el-input v-model="form.location" />
        </el-form-item>
        <el-form-item label="薪资范围" prop="salary">
          <el-input v-model="form.salary" placeholder="如: 15k-25k" />
        </el-form-item>
        <el-form-item label="岗位描述" prop="description">
          <el-input v-model="form.description" type="textarea" :rows="4" />
        </el-form-item>
        <el-form-item label="岗位要求" prop="requirements">
          <el-input v-model="form.requirements" type="textarea" :rows="4" />
        </el-form-item>
        <el-form-item label="状态" v-if="form.id">
          <el-radio-group v-model="form.status">
            <el-radio :value="1">上架</el-radio>
            <el-radio :value="2">下架</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSubmit" :loading="submitting">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { listHRJobs, createJob, updateJob, deleteJob } from '../api'

const loading = ref(false)
const submitting = ref(false)
const dialogVisible = ref(false)
const jobs = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 10
const formRef = ref(null)

const form = reactive({
  id: null,
  title: '',
  description: '',
  requirements: '',
  salary: '',
  location: '',
  status: 1
})

const rules = {
  title: [{ required: true, message: '请输入岗位名称', trigger: 'blur' }],
  description: [{ required: true, message: '请输入岗位描述', trigger: 'blur' }],
  requirements: [{ required: true, message: '请输入岗位要求', trigger: 'blur' }]
}

const loadJobs = async () => {
  loading.value = true
  try {
    const res = await listHRJobs({ page: page.value, page_size: pageSize })
    jobs.value = res.jobs || []
    total.value = res.total || 0
  } catch (e) {
    ElMessage.error('加载失败')
  } finally {
    loading.value = false
  }
}

const showDialog = (row = null) => {
  if (row) {
    Object.assign(form, row)
  } else {
    Object.assign(form, { id: null, title: '', description: '', requirements: '', salary: '', location: '', status: 1 })
  }
  dialogVisible.value = true
}

const handleSubmit = async () => {
  await formRef.value.validate()
  submitting.value = true
  try {
    if (form.id) {
      await updateJob(form.id, form)
      ElMessage.success('更新成功')
    } else {
      await createJob(form)
      ElMessage.success('创建成功')
    }
    dialogVisible.value = false
    loadJobs()
  } catch (e) {
    ElMessage.error(e.error || '操作失败')
  } finally {
    submitting.value = false
  }
}

const handleDelete = async (id) => {
  await ElMessageBox.confirm('确定删除该岗位吗？', '提示', { type: 'warning' })
  try {
    await deleteJob(id)
    ElMessage.success('删除成功')
    loadJobs()
  } catch (e) {
    ElMessage.error(e.error || '删除失败')
  }
}

onMounted(loadJobs)
</script>

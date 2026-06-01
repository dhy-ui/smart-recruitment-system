<template>
  <div>
    <h2>个人档案</h2>
    <el-card>
      <el-form :model="form" :rules="rules" ref="formRef" label-width="120px">
        <el-form-item label="姓名" prop="name">
          <el-input v-model="form.name" />
        </el-form-item>
        <el-form-item label="联系电话" prop="phone">
          <el-input v-model="form.phone" />
        </el-form-item>
        <el-form-item label="最高学历" prop="education">
          <el-select v-model="form.education" placeholder="请选择">
            <el-option label="大专" value="大专" />
            <el-option label="本科" value="本科" />
            <el-option label="硕士" value="硕士" />
            <el-option label="博士" value="博士" />
          </el-select>
        </el-form-item>
        <el-form-item label="毕业院校" prop="school">
          <el-input v-model="form.school" />
        </el-form-item>
        <el-form-item label="工作/项目经历" prop="experience">
          <el-input v-model="form.experience" type="textarea" :rows="4" />
        </el-form-item>
        <el-form-item label="核心技能" prop="skills">
          <el-input v-model="form.skills" placeholder="多个技能用逗号分隔，如: Go,Vue,MySQL" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSave" :loading="saving">
            {{ hasProfile ? '更新档案' : '创建档案' }}
          </el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card style="margin-top: 20px">
      <template #header><span>简历上传</span></template>
      <div v-if="form.resume_url" style="margin-bottom: 16px">
        <el-tag type="success">已上传简历</el-tag>
      </div>
      <el-upload
        :before-upload="beforeUpload"
        :http-request="customUpload"
        :show-file-list="false"
        accept=".pdf,.doc,.docx"
      >
        <el-button type="primary" :loading="uploading">
          {{ form.resume_url ? '重新上传简历' : '上传简历' }}
        </el-button>
        <template #tip>
          <div class="el-upload__tip">仅支持 PDF、DOC、DOCX 格式，文件大小不超过 10MB</div>
        </template>
      </el-upload>
    </el-card>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getProfile, createProfile, updateProfile, getUploadURL } from '../api'
import axios from 'axios'

const formRef = ref(null)
const saving = ref(false)
const uploading = ref(false)
const hasProfile = ref(false)

const form = reactive({
  name: '',
  phone: '',
  education: '',
  school: '',
  experience: '',
  skills: '',
  resume_url: ''
})

const rules = {
  name: [{ required: true, message: '请输入姓名', trigger: 'blur' }],
  phone: [{ required: true, message: '请输入联系电话', trigger: 'blur' }],
  education: [{ required: true, message: '请选择学历', trigger: 'change' }],
  school: [{ required: true, message: '请输入毕业院校', trigger: 'blur' }],
  experience: [{ required: true, message: '请输入工作/项目经历', trigger: 'blur' }],
  skills: [{ required: true, message: '请输入核心技能', trigger: 'blur' }]
}

const loadProfile = async () => {
  try {
    const res = await getProfile()
    Object.assign(form, res)
    hasProfile.value = true
  } catch (e) {
    hasProfile.value = false
  }
}

const handleSave = async () => {
  await formRef.value.validate()
  saving.value = true
  try {
    if (hasProfile.value) {
      await updateProfile(form)
      ElMessage.success('档案更新成功')
    } else {
      await createProfile(form)
      hasProfile.value = true
      ElMessage.success('档案创建成功')
    }
  } catch (e) {
    ElMessage.error(e.error || '保存失败')
  } finally {
    saving.value = false
  }
}

const beforeUpload = (file) => {
  const allowedTypes = [
    'application/pdf',
    'application/msword',
    'application/vnd.openxmlformats-officedocument.wordprocessingml.document'
  ]
  const ext = file.name.split('.').pop().toLowerCase()
  if (!['pdf', 'doc', 'docx'].includes(ext)) {
    ElMessage.error('仅支持 PDF、DOC、DOCX 格式')
    return false
  }
  if (!allowedTypes.includes(file.type) && !['pdf', 'doc', 'docx'].includes(ext)) {
    ElMessage.error('文件格式不合法')
    return false
  }
  if (file.size > 10 * 1024 * 1024) {
    ElMessage.error('文件大小不能超过 10MB')
    return false
  }
  return true
}

const customUpload = async ({ file }) => {
  uploading.value = true
  try {
    console.log('=== 开始上传简历 ===')
    console.log('文件名:', file.name)
    console.log('文件大小:', file.size)
    console.log('文件类型:', file.type)
    
    console.log('步骤1: 获取上传URL...')
    const res = await getUploadURL({ filename: file.name })
    console.log('获取到的响应:', res)
    console.log('上传URL:', res.upload_url)
    console.log('文件Key:', res.file_key)
    
    console.log('步骤2: 上传文件到OSS...')
    const uploadResponse = await axios.put(res.upload_url, file, {
      headers: { 'Content-Type': 'application/octet-stream' }
    })
    console.log('OSS上传响应:', uploadResponse)
    
    form.resume_url = res.file_key
    console.log('=== 上传成功 ===')
    ElMessage.success('简历上传成功')
  } catch (e) {
    console.error('=== 上传失败 ===')
    console.error('错误对象:', e)
    console.error('错误消息:', e.message)
    console.error('错误响应:', e.response)
    console.error('错误数据:', e.response?.data)
    console.error('错误状态码:', e.response?.status)
    
    const errorMsg = e.response?.data?.error || e.error || e.message || '上传失败'
    ElMessage.error(`上传失败: ${errorMsg}`)
  } finally {
    uploading.value = false
  }
}

onMounted(loadProfile)
</script>

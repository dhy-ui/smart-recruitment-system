<template>
  <el-container style="min-height: 100vh">
    <el-header style="display: flex; align-items: center; justify-content: space-between; background: #fff; border-bottom: 1px solid #eee; box-shadow: 0 2px 8px rgba(0,0,0,0.06)">
      <div style="display: flex; align-items: center; gap: 30px">
        <h3 style="margin: 0; color: #185a9d">招聘平台</h3>
        <el-menu :default-active="route.path" mode="horizontal" router :ellipsis="false">
          <el-menu-item index="/jobs">岗位浏览</el-menu-item>
          <el-menu-item index="/profile" v-if="isLoggedIn">个人档案</el-menu-item>
          <el-menu-item index="/my-applications" v-if="isLoggedIn">我的投递</el-menu-item>
        </el-menu>
      </div>
      <div>
        <template v-if="isLoggedIn">
          <span style="margin-right: 12px">{{ username }}</span>
          <el-button size="small" @click="logout">退出</el-button>
        </template>
        <el-button v-else type="primary" size="small" @click="$router.push('/login')">登录/注册</el-button>
      </div>
    </el-header>
    <el-main style="background: #f5f7fa; padding: 24px">
      <router-view />
    </el-main>
  </el-container>
</template>

<script setup>
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'

const route = useRoute()
const router = useRouter()

const isLoggedIn = computed(() => !!localStorage.getItem('token'))
const username = computed(() => {
  const user = JSON.parse(localStorage.getItem('user') || '{}')
  return user.username || ''
})

const logout = () => {
  localStorage.removeItem('token')
  localStorage.removeItem('user')
  router.push('/jobs')
  location.reload()
}
</script>

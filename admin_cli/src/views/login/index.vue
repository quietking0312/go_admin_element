<template>
  <div class="login-container">
    <el-card class="login-box">
      <template #header>
        <h2 class="login-title">{{ t('login.title') }}</h2>
      </template>
      <el-form :model="loginForm" :rules="rules" ref="loginFormRef">
        <el-form-item prop="username">
          <el-input 
            v-model="loginForm.username" 
            :placeholder="t('login.username')"
            :prefix-icon="User"
            size="large"
          />
        </el-form-item>
        <el-form-item prop="password">
          <el-input 
            v-model="loginForm.password" 
            type="password" 
            :placeholder="t('login.password')"
            :prefix-icon="Lock"
            size="large"
            @keyup.enter="handleLogin"
          />
        </el-form-item>
        <el-form-item>
          <el-button 
            type="primary" 
            size="large" 
            :loading="loading" 
            @click="handleLogin"
            style="width: 100%"
          >
            {{ t('login.login') }}
          </el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { ElMessage } from 'element-plus'
import { User, Lock } from '@element-plus/icons-vue'
import type { FormInstance, FormRules } from 'element-plus'
import { login } from '@/api/user'
import { useUserStore } from '@/stores/user'
import { usePermissionStore } from '@/stores/permission'

const router = useRouter()
const route = useRoute()
const { t } = useI18n()
const userStore = useUserStore()
const permissionStore = usePermissionStore()

const loginFormRef = ref<FormInstance>()
const loading = ref(false)

const loginForm = reactive({
  username: '',
  password: '',
})

const rules: FormRules = {
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }],
}

const handleLogin = async () => {
  if (!loginFormRef.value) return
  
  await loginFormRef.value.validate(async (valid) => {
    if (valid) {
      loading.value = true
      try {
        // 1. 调用登录接口
        const data = await login({
          username: loginForm.username,
          password: loginForm.password,
        })
        
        // 2. 保存 token
        userStore.setToken(data.token)
        
        // 3. 获取用户信息和权限
        await userStore.fetchUserInfo()
        
        // 4. 获取用户菜单
        const menuData = await userStore.fetchUserMenus()
        
        // 5. 生成动态路由
        const routes = permissionStore.generateAndSetRoutes(menuData.menus)
        console.log('Login - Generated routes:', routes)
        
        // 6. 动态添加路由到路由器（404 保持在静态路由末尾）
        routes.forEach((route) => {
          if (!router.hasRoute(route.name as string)) {
            router.addRoute(route)
            console.log('Login - Added route:', route.name, route.path)
          }
        })
        
        ElMessage.success('登录成功')
        
        // 7. 跳转到首页或重定向页面
        const redirect = route.query.redirect as string
        router.push(redirect || '/dashboard')
      } catch (error: any) {
        // 错误消息已经在拦截器中显示，这里记录日志
        console.error('登录失败:', error)
      } finally {
        loading.value = false
      }
    }
  })
}
</script>

<style scoped>
.login-container {
  height: 100vh;
  display: flex;
  justify-content: center;
  align-items: center;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);

  .login-box {
    width: 400px;
    
    .login-title {
      text-align: center;
      margin: 0;
      color: #303133;
    }
  }
}
</style>

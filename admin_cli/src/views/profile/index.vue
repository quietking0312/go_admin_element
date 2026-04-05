<template>
  <div class="profile-container">
    <el-row :gutter="20">
      <!-- 左侧：用户信息卡片 -->
      <el-col :span="8">
        <el-card class="user-card">
          <div class="user-info">
            <el-avatar :size="100" :src="userInfo.avatar || defaultAvatar" />
            <h3 class="username">{{ userInfo.nickname || userInfo.username }}</h3>
            <p class="user-role">{{ userInfo.role || '普通用户' }}</p>
            <p class="user-email">{{ userInfo.email }}</p>
          </div>
          <div class="user-stats">
            <div class="stat-item">
              <div class="stat-value">128</div>
              <div class="stat-label">项目</div>
            </div>
            <div class="stat-item">
              <div class="stat-value">56</div>
              <div class="stat-label">待办</div>
            </div>
            <div class="stat-item">
              <div class="stat-value">24</div>
              <div class="stat-label">消息</div>
            </div>
          </div>
        </el-card>

        <el-card class="skill-card" style="margin-top: 20px">
          <template #header>
            <span>技能标签</span>
          </template>
          <div class="skill-tags">
            <el-tag v-for="skill in skills" :key="skill" class="skill-tag">
              {{ skill }}
            </el-tag>
          </div>
        </el-card>
      </el-col>

      <!-- 右侧：编辑表单 -->
      <el-col :span="16">
        <el-card>
          <template #header>
            <span>基本信息</span>
          </template>
          <el-form
            ref="formRef"
            :model="form"
            :rules="rules"
            label-width="100px"
            class="profile-form"
          >
            <el-form-item label="用户名">
              <el-input v-model="form.username" disabled />
            </el-form-item>
            <el-form-item label="昵称" prop="nickname">
              <el-input v-model="form.nickname" placeholder="请输入昵称" />
            </el-form-item>
            <el-form-item label="邮箱" prop="email">
              <el-input v-model="form.email" placeholder="请输入邮箱" />
            </el-form-item>
            <el-form-item label="电话" prop="phone">
              <el-input v-model="form.phone" placeholder="请输入电话" />
            </el-form-item>
            <el-form-item label="性别">
              <el-radio-group v-model="form.gender">
                <el-radio :label="1">男</el-radio>
                <el-radio :label="2">女</el-radio>
                <el-radio :label="0">保密</el-radio>
              </el-radio-group>
            </el-form-item>
            <el-form-item label="个人简介">
              <el-input
                v-model="form.bio"
                type="textarea"
                rows="4"
                placeholder="请输入个人简介"
              />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="handleSave" :loading="saving">
                保存修改
              </el-button>
              <el-button @click="handleReset">重置</el-button>
            </el-form-item>
          </el-form>
        </el-card>

        <el-card style="margin-top: 20px">
          <template #header>
            <span>修改密码</span>
          </template>
          <el-form
            ref="passwordFormRef"
            :model="passwordForm"
            :rules="passwordRules"
            label-width="120px"
          >
            <el-form-item label="当前密码" prop="oldPassword">
              <el-input
                v-model="passwordForm.oldPassword"
                type="password"
                placeholder="请输入当前密码"
                show-password
              />
            </el-form-item>
            <el-form-item label="新密码" prop="newPassword">
              <el-input
                v-model="passwordForm.newPassword"
                type="password"
                placeholder="请输入新密码"
                show-password
              />
            </el-form-item>
            <el-form-item label="确认新密码" prop="confirmPassword">
              <el-input
                v-model="passwordForm.confirmPassword"
                type="password"
                placeholder="请再次输入新密码"
                show-password
              />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="handleChangePassword" :loading="changingPassword">
                修改密码
              </el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'
import { useUserStore } from '@/stores/user'
import { updateUser } from '@/api/user'

const userStore = useUserStore()
const defaultAvatar = 'https://cube.elemecdn.com/0/88/03b0d39583f48206768a7534e55bcpng.png'

// 用户信息
const userInfo = reactive({
  username: '',
  nickname: '',
  email: '',
  phone: '',
  avatar: '',
  role: '',
  gender: 0,
  bio: ''
})

// 表单数据
const formRef = ref<FormInstance>()
const form = reactive({
  username: '',
  nickname: '',
  email: '',
  phone: '',
  gender: 0,
  bio: ''
})

const rules: FormRules = {
  nickname: [{ required: true, message: '请输入昵称', trigger: 'blur' }],
  email: [
    { required: true, message: '请输入邮箱', trigger: 'blur' },
    { type: 'email', message: '邮箱格式不正确', trigger: 'blur' }
  ],
  phone: [{ required: true, message: '请输入电话', trigger: 'blur' }]
}

const saving = ref(false)

// 密码表单
const passwordFormRef = ref<FormInstance>()
const passwordForm = reactive({
  oldPassword: '',
  newPassword: '',
  confirmPassword: ''
})

const validateConfirmPassword = (rule: any, value: string, callback: any) => {
  if (value !== passwordForm.newPassword) {
    callback(new Error('两次输入的密码不一致'))
  } else {
    callback()
  }
}

const passwordRules: FormRules = {
  oldPassword: [{ required: true, message: '请输入当前密码', trigger: 'blur' }],
  newPassword: [
    { required: true, message: '请输入新密码', trigger: 'blur' },
    { min: 6, message: '密码长度不能少于6位', trigger: 'blur' }
  ],
  confirmPassword: [
    { required: true, message: '请再次输入新密码', trigger: 'blur' },
    { validator: validateConfirmPassword, trigger: 'blur' }
  ]
}

const changingPassword = ref(false)

// 技能标签
const skills = ['Vue.js', 'TypeScript', 'Go', 'Node.js', 'Docker', 'Kubernetes']

// 初始化数据
onMounted(() => {
  // 从 store 获取用户信息
  if (userStore.userInfo) {
    Object.assign(userInfo, userStore.userInfo)
    Object.assign(form, {
      username: userStore.userInfo.username || '',
      nickname: userStore.userInfo.nickname || '',
      email: userStore.userInfo.email || '',
      phone: userStore.userInfo.phone || '',
      gender: 0,
      bio: ''
    })
  }
})

// 保存用户信息
const handleSave = async () => {
  if (!formRef.value) return
  
  await formRef.value.validate(async (valid) => {
    if (!valid) return
    
    saving.value = true
    try {
      // 从 store 获取当前用户ID
      const userId = userStore.userInfo?.id
      if (!userId) {
        ElMessage.error('获取用户信息失败')
        return
      }
      
      await updateUser(userId, {
        nickname: form.nickname,
        email: form.email,
        phone: form.phone,
        // gender 和 bio 字段后端模型暂时不支持
      })
      
      // 更新本地 store 中的用户信息
      if (userStore.userInfo) {
        userStore.userInfo.nickname = form.nickname
        userStore.userInfo.email = form.email
        userStore.userInfo.phone = form.phone
      }
      
      ElMessage.success('保存成功')
    } catch (error: any) {
      ElMessage.error(error.response?.data?.message || '保存失败')
      console.error('保存失败:', error)
    } finally {
      saving.value = false
    }
  })
}

// 重置表单
const handleReset = () => {
  Object.assign(form, {
    username: userInfo.username,
    nickname: userInfo.nickname,
    email: userInfo.email,
    phone: userInfo.phone,
    gender: userInfo.gender,
    bio: userInfo.bio
  })
}

// 修改密码
const handleChangePassword = async () => {
  if (!passwordFormRef.value) return
  
  await passwordFormRef.value.validate(async (valid) => {
    if (!valid) return
    
    changingPassword.value = true
    try {
      // TODO: 调用 API 修改密码
      // await changePassword(passwordForm)
      ElMessage.success('密码修改成功')
      passwordForm.oldPassword = ''
      passwordForm.newPassword = ''
      passwordForm.confirmPassword = ''
    } catch (error) {
      console.error('修改密码失败:', error)
    } finally {
      changingPassword.value = false
    }
  })
}
</script>

<style scoped lang="scss">
.profile-container {
  padding: 20px;

  .user-card {
    text-align: center;

    .user-info {
      padding: 20px 0;

      .username {
        margin: 15px 0 5px;
        font-size: 20px;
        font-weight: 500;
      }

      .user-role {
        color: #909399;
        font-size: 14px;
        margin: 5px 0;
      }

      .user-email {
        color: #606266;
        font-size: 13px;
        margin: 5px 0;
      }
    }

    .user-stats {
      display: flex;
      justify-content: space-around;
      padding: 20px 0;
      border-top: 1px solid #ebeef5;

      .stat-item {
        text-align: center;

        .stat-value {
          font-size: 20px;
          font-weight: bold;
          color: #303133;
        }

        .stat-label {
          font-size: 12px;
          color: #909399;
          margin-top: 5px;
        }
      }
    }
  }

  .skill-card {
    .skill-tags {
      display: flex;
      flex-wrap: wrap;
      gap: 10px;

      .skill-tag {
        margin-right: 0;
      }
    }
  }

  .profile-form {
    max-width: 500px;
  }
}
</style>

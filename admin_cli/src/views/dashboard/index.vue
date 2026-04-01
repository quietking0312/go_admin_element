<template>
  <div class="dashboard">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>{{ t('menu.dashboard') }}</span>
        </div>
      </template>
      <div class="welcome">
        <h2>Welcome to Admin Dashboard</h2>
        <p>这是一个基于 Vue 3 + Element Plus 的管理后台模板</p>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
</script>

<style scoped>
.dashboard {
  .welcome {
    text-align: center;
    padding: 40px 0;
    
    h2 {
      margin-bottom: 16px;
      color: #303133;
    }
    
    p {
      color: #606266;
    }
  }
}
</style>

<template>
  <el-container class="layout-container">
    <!-- 侧边栏 -->
    <Sidebar :is-collapse="isCollapse" />
    
    <el-container class="main-container">
      <!-- 顶部导航 -->
      <Header :is-collapse="isCollapse" @toggle="toggleSidebar" />
      
      <!-- 主内容区 -->
      <el-main class="main-content">
        <router-view v-slot="{ Component }">
          <transition name="fade-transform" mode="out-in">
            <component :is="Component" />
          </transition>
        </router-view>
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import Sidebar from './components/Sidebar.vue'
import Header from './components/Header.vue'

const isCollapse = ref(false)

function toggleSidebar() {
  isCollapse.value = !isCollapse.value
}
</script>

<style scoped lang="scss">
.layout-container {
  height: 100vh;
  width: 100vw;

  .main-container {
    flex-direction: column;
    background-color: #f0f2f5;

    .main-content {
      padding: 20px;
      overflow-y: auto;
    }
  }
}

// 路由切换动画
.fade-transform-leave-active,
.fade-transform-enter-active {
  transition: all 0.3s;
}

.fade-transform-enter-from {
  opacity: 0;
  transform: translateX(-30px);
}

.fade-transform-leave-to {
  opacity: 0;
  transform: translateX(30px);
}
</style>

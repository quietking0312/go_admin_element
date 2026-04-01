<template>
  <div class="settings">
    <el-card>
      <template #header>
        <span>{{ t('settings.title') }}</span>
      </template>
      <el-form label-width="120px">
        <!-- 语言设置 -->
        <el-form-item :label="t('settings.language')">
          <el-radio-group v-model="settings.currentLocale" @change="settings.setLocale">
            <el-radio-button 
              v-for="item in settings.localeOptions" 
              :key="item.value" 
              :label="item.value"
            >
              {{ item.label }}
            </el-radio-button>
          </el-radio-group>
        </el-form-item>

        <!-- 侧边栏 Logo 显示设置 -->
        <el-form-item :label="t('settings.showSidebarLogo')">
          <el-switch
            v-model="settings.showLogo"
            :active-text="t('common.show')"
            :inactive-text="t('common.hide')"
            @change="settings.setShowLogo"
          />
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useSettingsStore } from '@/stores/settings'

const { t } = useI18n()
const settings = useSettingsStore()
</script>

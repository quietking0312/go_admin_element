import type { App } from 'vue'
import SvgIcon from './index.vue'

// 注册全局组件
export function setupSvgIcon(app: App) {
  app.component('SvgIcon', SvgIcon)
}

export default SvgIcon

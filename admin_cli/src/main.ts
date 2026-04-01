import { createApp } from 'vue'
import { createPinia } from 'pinia'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'

import App from './App.vue'
import router from './router'
import i18n from './i18n'
import SvgIcon from './components/SvgIcon/index.vue'

// 注册 SVG 图标
import 'virtual:svg-icons-register'

const app = createApp(App)

app.use(createPinia())
app.use(router)
app.use(i18n)
app.use(ElementPlus)

// 注册全局 SVG 组件
app.component('SvgIcon', SvgIcon)

app.mount('#app')

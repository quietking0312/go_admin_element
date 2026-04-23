<template>
  <div class="qr-code-wrapper">
    <img
      v-if="qrDataUrl"
      :src="qrDataUrl"
      :alt="alt"
      :style="imgStyle"
      class="qr-code-image"
      @load="handleLoad"
      @error="handleError"
    />
    <div v-else-if="loading" class="qr-code-loading">
      <el-icon class="is-loading"><Loading /></el-icon>
    </div>
    <div v-else-if="errorMsg" class="qr-code-error">
      <el-icon><Warning /></el-icon>
      <span>{{ errorMsg }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch, computed, onMounted } from 'vue'
import QRCode from 'qrcode'
import { Loading, Warning } from '@element-plus/icons-vue'

interface Props {
  content: string
  size?: number
  colorDark?: string
  colorLight?: string
  logo?: string
  logoSize?: number
  margin?: number
  errorCorrectionLevel?: 'L' | 'M' | 'Q' | 'H'
  downloadName?: string
  alt?: string
}

const props = withDefaults(defineProps<Props>(), {
  size: 200,
  colorDark: '#000000',
  colorLight: '#ffffff',
  logoSize: 0.2,
  margin: 2,
  errorCorrectionLevel: 'H',
  downloadName: 'qrcode',
  alt: '二维码',
})

const emit = defineEmits<{
  load: [dataUrl: string]
  error: [error: Error]
}>()

const qrDataUrl = ref('')
const loading = ref(false)
const errorMsg = ref('')

const imgStyle = computed(() => ({
  width: `${props.size}px`,
  height: `${props.size}px`,
}))

async function generateQRCode() {
  if (!props.content) {
    errorMsg.value = '内容不能为空'
    return
  }

  loading.value = true
  errorMsg.value = ''
  qrDataUrl.value = ''

  try {
    const baseQrUrl = await QRCode.toDataURL(props.content, {
      width: props.size,
      margin: props.margin,
      color: {
        dark: props.colorDark,
        light: props.colorLight,
      },
      errorCorrectionLevel: props.errorCorrectionLevel,
    })

    if (props.logo) {
      qrDataUrl.value = await composeLogo(baseQrUrl, props.logo)
    } else {
      qrDataUrl.value = baseQrUrl
    }
  } catch (err) {
    errorMsg.value = '二维码生成失败'
    emit('error', err as Error)
  } finally {
    loading.value = false
  }
}

function composeLogo(qrUrl: string, logoUrl: string): Promise<string> {
  return new Promise((resolve, reject) => {
    const canvas = document.createElement('canvas')
    const ctx = canvas.getContext('2d')
    if (!ctx) {
      reject(new Error('Canvas not supported'))
      return
    }

    const size = props.size
    canvas.width = size
    canvas.height = size

    const qrImg = new Image()
    qrImg.crossOrigin = 'anonymous'
    qrImg.onload = () => {
      ctx.drawImage(qrImg, 0, 0, size, size)

      const logoImg = new Image()
      logoImg.crossOrigin = 'anonymous'
      logoImg.onload = () => {
        const logoWidth = size * props.logoSize
        const logoHeight = logoWidth * (logoImg.height / logoImg.width)
        const x = (size - logoWidth) / 2
        const y = (size - logoHeight) / 2

        const padding = 4
        ctx.save()
        ctx.fillStyle = props.colorLight
        roundRect(ctx, x - padding, y - padding, logoWidth + padding * 2, logoHeight + padding * 2, 4)
        ctx.fill()
        ctx.restore()

        ctx.drawImage(logoImg, x, y, logoWidth, logoHeight)
        resolve(canvas.toDataURL('image/png'))
      }
      logoImg.onerror = () => reject(new Error('Logo 图片加载失败'))
      logoImg.src = logoUrl
    }
    qrImg.onerror = () => reject(new Error('二维码图片生成失败'))
    qrImg.src = qrUrl
  })
}

function roundRect(ctx: CanvasRenderingContext2D, x: number, y: number, w: number, h: number, r: number) {
  ctx.beginPath()
  ctx.moveTo(x + r, y)
  ctx.arcTo(x + w, y, x + w, y + h, r)
  ctx.arcTo(x + w, y + h, x, y + h, r)
  ctx.arcTo(x, y + h, x, y, r)
  ctx.arcTo(x, y, x + w, y, r)
  ctx.closePath()
}

function handleLoad() {
  emit('load', qrDataUrl.value)
}

function handleError() {
  emit('error', new Error('图片加载失败'))
}

defineExpose({
  download() {
    if (!qrDataUrl.value) return
    const link = document.createElement('a')
    link.download = `${props.downloadName}.png`
    link.href = qrDataUrl.value
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
  },
})

watch(
  () => [props.content, props.size, props.colorDark, props.colorLight, props.logo, props.margin, props.errorCorrectionLevel],
  () => generateQRCode(),
  { deep: true }
)

onMounted(() => {
  generateQRCode()
})
</script>

<style scoped>
.qr-code-wrapper {
  display: inline-flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
}

.qr-code-image {
  display: block;
  border-radius: 4px;
}

.qr-code-loading,
.qr-code-error {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  width: v-bind('`${props.size}px`');
  height: v-bind('`${props.size}px`');
  color: var(--el-text-color-secondary);
  font-size: 14px;
}

.qr-code-loading .el-icon {
  font-size: 24px;
}

.qr-code-error .el-icon {
  font-size: 24px;
  color: var(--el-color-danger);
}
</style>

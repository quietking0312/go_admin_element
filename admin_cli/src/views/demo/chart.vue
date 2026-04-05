<template>
  <div class="chart-demo">
    <el-row :gutter="20">
      <!-- 访问趋势 -->
      <el-col :span="24">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>访问趋势</span>
              <el-radio-group v-model="timeRange" size="small" @change="handleTimeRangeChange">
                <el-radio-button label="week">近一周</el-radio-button>
                <el-radio-button label="month">近一月</el-radio-button>
                <el-radio-button label="year">近一年</el-radio-button>
              </el-radio-group>
            </div>
          </template>
          <v-chart class="chart" :option="visitOption" autoresize />
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top: 20px;">
      <!-- 用户增长 -->
      <el-col :span="12">
        <el-card>
          <template #header>
            <span>用户增长趋势</span>
          </template>
          <v-chart class="chart-small" :option="userOption" autoresize />
        </el-card>
      </el-col>

      <!-- 销售统计 -->
      <el-col :span="12">
        <el-card>
          <template #header>
            <span>销售统计</span>
          </template>
          <v-chart class="chart-small" :option="salesOption" autoresize />
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top: 20px;">
      <!-- 实时数据 -->
      <el-col :span="24">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>实时数据监控</span>
              <el-switch
                v-model="isRealtime"
                active-text="开启"
                inactive-text="关闭"
                @change="handleRealtimeChange"
              />
            </div>
          </template>
          <v-chart class="chart" :option="realtimeOption" autoresize />
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted } from 'vue'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { LineChart, BarChart } from 'echarts/charts'
import {
  GridComponent,
  TooltipComponent,
  LegendComponent,
  TitleComponent,
  ToolboxComponent,
  DataZoomComponent,
} from 'echarts/components'
import VChart from 'vue-echarts'

// 注册 ECharts 组件
use([
  CanvasRenderer,
  LineChart,
  BarChart,
  GridComponent,
  TooltipComponent,
  LegendComponent,
  TitleComponent,
  ToolboxComponent,
  DataZoomComponent,
])

// 时间范围
const timeRange = ref('week')

// 实时数据开关
const isRealtime = ref(false)
let realtimeTimer: ReturnType<typeof setInterval> | null = null

// 生成日期数组
const generateDates = (days: number) => {
  const dates: string[] = []
  for (let i = days - 1; i >= 0; i--) {
    const date = new Date()
    date.setDate(date.getDate() - i)
    dates.push(date.toLocaleDateString('zh-CN', { month: 'short', day: 'numeric' }))
  }
  return dates
}

// 生成随机数据
const generateData = (count: number, min: number, max: number) => {
  return Array.from({ length: count }, () => Math.floor(Math.random() * (max - min + 1)) + min)
}

// 访问趋势图表配置
const visitOption = ref({
  tooltip: {
    trigger: 'axis',
    axisPointer: {
      type: 'cross',
      label: {
        backgroundColor: '#6a7985',
      },
    },
  },
  legend: {
    data: ['访问量', '独立访客', '跳出率'],
    bottom: 0,
  },
  toolbox: {
    feature: {
      saveAsImage: {},
      dataZoom: {},
      restore: {},
    },
  },
  grid: {
    left: '3%',
    right: '4%',
    bottom: '10%',
    containLabel: true,
  },
  xAxis: {
    type: 'category',
    boundaryGap: false,
    data: generateDates(7),
  },
  yAxis: [
    {
      type: 'value',
      name: '数量',
      position: 'left',
    },
    {
      type: 'value',
      name: '百分比(%)',
      position: 'right',
      min: 0,
      max: 100,
    },
  ],
  series: [
    {
      name: '访问量',
      type: 'line',
      smooth: true,
      areaStyle: {
        opacity: 0.3,
      },
      emphasis: {
        focus: 'series',
      },
      data: generateData(7, 1000, 5000),
    },
    {
      name: '独立访客',
      type: 'line',
      smooth: true,
      areaStyle: {
        opacity: 0.3,
      },
      emphasis: {
        focus: 'series',
      },
      data: generateData(7, 500, 3000),
    },
    {
      name: '跳出率',
      type: 'line',
      yAxisIndex: 1,
      smooth: true,
      lineStyle: {
        type: 'dashed',
      },
      data: generateData(7, 20, 60),
    },
  ],
})

// 用户增长趋势
const userOption = ref({
  tooltip: {
    trigger: 'axis',
  },
  legend: {
    data: ['新增用户', '活跃用户'],
    bottom: 0,
  },
  grid: {
    left: '3%',
    right: '4%',
    bottom: '10%',
    containLabel: true,
  },
  xAxis: {
    type: 'category',
    data: generateDates(12),
  },
  yAxis: {
    type: 'value',
  },
  series: [
    {
      name: '新增用户',
      type: 'line',
      smooth: true,
      itemStyle: {
        color: '#67C23A',
      },
      areaStyle: {
        color: {
          type: 'linear',
          x: 0,
          y: 0,
          x2: 0,
          y2: 1,
          colorStops: [
            { offset: 0, color: 'rgba(103, 194, 58, 0.3)' },
            { offset: 1, color: 'rgba(103, 194, 58, 0.05)' },
          ],
        },
      },
      data: generateData(12, 50, 200),
    },
    {
      name: '活跃用户',
      type: 'line',
      smooth: true,
      itemStyle: {
        color: '#409EFF',
      },
      data: generateData(12, 300, 800),
    },
  ],
})

// 销售统计
const salesOption = ref({
  tooltip: {
    trigger: 'axis',
    axisPointer: {
      type: 'shadow',
    },
  },
  legend: {
    data: ['销售额', '订单数'],
    bottom: 0,
  },
  grid: {
    left: '3%',
    right: '4%',
    bottom: '10%',
    containLabel: true,
  },
  xAxis: {
    type: 'category',
    data: ['周一', '周二', '周三', '周四', '周五', '周六', '周日'],
  },
  yAxis: [
    {
      type: 'value',
      name: '销售额(元)',
      position: 'left',
    },
    {
      type: 'value',
      name: '订单数',
      position: 'right',
    },
  ],
  series: [
    {
      name: '销售额',
      type: 'bar',
      itemStyle: {
        color: {
          type: 'linear',
          x: 0,
          y: 0,
          x2: 0,
          y2: 1,
          colorStops: [
            { offset: 0, color: '#F56C6C' },
            { offset: 1, color: '#E6A23C' },
          ],
        },
      },
      data: generateData(7, 5000, 15000),
    },
    {
      name: '订单数',
      type: 'line',
      yAxisIndex: 1,
      smooth: true,
      itemStyle: {
        color: '#409EFF',
      },
      data: generateData(7, 50, 150),
    },
  ],
})

// 实时数据
const realtimeOption = ref({
  title: {
    text: '系统负载',
    left: 'center',
  },
  tooltip: {
    trigger: 'axis',
    formatter: (params: any) => {
      params = params[0]
      return `${params.name}<br/>负载: ${params.value.toFixed(2)}%`
    },
    axisPointer: {
      animation: false,
    },
  },
  xAxis: {
    type: 'category',
    splitLine: {
      show: false,
    },
    data: Array.from({ length: 20 }, (_, i) => i.toString()),
  },
  yAxis: {
    type: 'value',
    boundaryGap: [0, '100%'],
    splitLine: {
      show: true,
    },
    max: 100,
  },
  series: [
    {
      name: '系统负载',
      type: 'line',
      showSymbol: false,
      smooth: true,
      areaStyle: {
        color: {
          type: 'linear',
          x: 0,
          y: 0,
          x2: 0,
          y2: 1,
          colorStops: [
            { offset: 0, color: 'rgba(64, 158, 255, 0.5)' },
            { offset: 1, color: 'rgba(64, 158, 255, 0.05)' },
          ],
        },
      },
      lineStyle: {
        color: '#409EFF',
        width: 2,
      },
      data: generateData(20, 20, 80),
    },
  ],
})

// 时间范围切换
const handleTimeRangeChange = () => {
  const days = timeRange.value === 'week' ? 7 : timeRange.value === 'month' ? 30 : 12
  const dates =
    timeRange.value === 'year'
      ? Array.from({ length: 12 }, (_, i) => `${i + 1}月`)
      : generateDates(days)

  const series = visitOption.value.series
  if (visitOption.value.xAxis && series && series.length >= 3) {
    visitOption.value.xAxis.data = dates
    ;(series[0] as any).data = generateData(days, 1000, 5000)
    ;(series[1] as any).data = generateData(days, 500, 3000)
    ;(series[2] as any).data = generateData(days, 20, 60)
  }
}

// 实时数据开关
const handleRealtimeChange = (val: boolean) => {
  if (val) {
    realtimeTimer = setInterval(() => {
      const series = realtimeOption.value.series?.[0]
      if (series && Array.isArray(series.data)) {
        series.data.shift()
        series.data.push(Math.floor(Math.random() * 60) + 20)
      }
    }, 1000)
  } else {
    if (realtimeTimer) {
      clearInterval(realtimeTimer)
      realtimeTimer = null
    }
  }
}

onUnmounted(() => {
  if (realtimeTimer) {
    clearInterval(realtimeTimer)
  }
})

onMounted(() => {
  // 初始加载
})
</script>

<style scoped>
.chart-demo {
  padding: 20px;
}

.chart {
  height: 400px;
}

.chart-small {
  height: 300px;
}
</style>

<script lang="ts" setup>
import type { EchartsUIType } from '@vben/plugins/echarts';

import { nextTick, onMounted, ref, watch } from 'vue';

import { EchartsUI, useEcharts } from '@vben/plugins/echarts';
import { usePreferences } from '@vben/preferences';

import { getDashboardLoginChartApi } from '#/api/core/dashboard';
import { $t } from '#/locales';
import { logger } from '#/utils/logger';

import { Button, Skeleton } from 'tdesign-vue-next';

interface Props {
  days?: number;
}

const props = withDefaults(defineProps<Props>(), {
  days: 10,
});

const emit = defineEmits<{
  loaded: [total: number];
}>();

const { isDark } = usePreferences();
const chartRef = ref<EchartsUIType>();
const { renderEcharts } = useEcharts(chartRef);

const loading = ref(true);
const loadError = ref(false);
const chartPayload = ref<{ chartsData: number[]; xAxis: string[] } | null>(
  null,
);

function drawChart() {
  if (!chartPayload.value || !chartRef.value) return;
  const dark = isDark.value;
  const primaryColor = dark ? '#3c7eff' : '#165dff';
  const gridLineColor = dark ? '#333335' : '#e5e6eb';
  const axisLineColor = dark ? '#333335' : '#e5e6eb';
  const labelColor = dark ? 'rgba(255,255,255,0.65)' : '#86909c';

  renderEcharts({
    tooltip: {
      trigger: 'axis',
      backgroundColor: dark ? '#2e2e30' : '#ffffff',
      borderColor: dark ? '#3c3c3f' : '#e5e6eb',
      borderWidth: 1,
      textStyle: {
        color: dark ? 'rgba(255,255,255,0.9)' : '#1d2129',
        fontSize: 12,
      },
      axisPointer: {
        type: 'line',
        lineStyle: {
          color: primaryColor,
          width: 1,
          type: 'dashed',
        },
      },
    },
    grid: {
      bottom: 12,
      containLabel: true,
      left: 16,
      right: 40,
      top: 24,
    },
    xAxis: {
      type: 'category',
      boundaryGap: false,
      data: chartPayload.value.xAxis,
      axisLabel: {
        color: labelColor,
        fontSize: 12,
        margin: 12,
        hideOverlap: true,
        showMaxLabel: true,
        alignMaxLabel: 'right',
      },
      axisLine: { lineStyle: { color: axisLineColor } },
      axisTick: { show: false },
      splitLine: { show: false },
    },
    yAxis: [
      {
        type: 'value',
        minInterval: 1,
        axisLabel: {
          color: labelColor,
          fontSize: 12,
        },
        axisTick: { show: false },
        axisLine: { show: false },
        splitNumber: 4,
        splitLine: {
          lineStyle: {
            color: gridLineColor,
            type: 'dashed',
          },
        },
      },
    ],
    series: [
      {
        name: $t('dashboard.analytics.loginTimes'),
        type: 'line',
        smooth: 0.35,
        showSymbol: false,
        symbol: 'circle',
        symbolSize: 6,
        data: chartPayload.value.chartsData,
        lineStyle: {
          color: primaryColor,
          width: 2,
        },
        itemStyle: {
          color: primaryColor,
          borderColor: dark ? '#232324' : '#ffffff',
          borderWidth: 2,
        },
        areaStyle: {
          color: {
            type: 'linear',
            x: 0,
            y: 0,
            x2: 0,
            y2: 1,
            colorStops: [
              {
                offset: 0,
                color: dark
                  ? 'rgba(60, 126, 255, 0.26)'
                  : 'rgba(22, 93, 255, 0.14)',
              },
              {
                offset: 1,
                color: dark
                  ? 'rgba(60, 126, 255, 0.00)'
                  : 'rgba(22, 93, 255, 0.00)',
              },
            ],
          },
        },
      },
    ],
  });
}

async function loadChartData() {
  loading.value = true;
  loadError.value = false;
  try {
    const data = await getDashboardLoginChartApi(props.days);
    const series = data.chartsData || [];
    chartPayload.value = {
      xAxis: data.xAxis || [],
      chartsData: series,
    };
    const sum = series.reduce((acc, n) => acc + Number(n || 0), 0);
    emit('loaded', sum);
    loading.value = false;
    await nextTick();
    drawChart();
  } catch (error) {
    loadError.value = true;
    loading.value = false;
    logger.error('Failed to load dashboard login chart', error);
  }
}

watch(
  () => props.days,
  () => {
    void loadChartData();
  },
);

watch(isDark, () => {
  drawChart();
});

onMounted(() => {
  void loadChartData();
});
</script>

<template>
  <div class="relative h-[310px] w-full min-w-0 overflow-hidden">
    <div
      v-if="loadError"
      class="flex h-full flex-col items-center justify-center gap-3 text-sm text-muted-foreground"
    >
      <span>{{ $t('common.loadFailed') }}</span>
      <Button size="small" variant="outline" @click="loadChartData">
        {{ $t('common.retry') }}
      </Button>
    </div>
    <template v-else>
      <EchartsUI ref="chartRef" class="h-[310px] w-full" />
      <div
        v-if="loading && !chartPayload"
        class="absolute inset-0 flex flex-col justify-center gap-4 rounded-md bg-card p-6"
      >
        <Skeleton :loading="true" animation="gradient" :row-col="[{ width: '35%' }, { width: '100%', height: '180px' }]" />
      </div>
    </template>
  </div>
</template>

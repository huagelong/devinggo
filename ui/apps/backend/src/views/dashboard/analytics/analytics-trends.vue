<script lang="ts" setup>
import type { EchartsUIType } from '@vben/plugins/echarts';
import type { DashboardLoginChart } from '#/api/core/dashboard';

import { onMounted, ref, watch } from 'vue';
import { EchartsUI, useEcharts } from '@vben/plugins/echarts';
import { usePreferences } from '@vben/preferences';
import { $t } from '#/locales';

const props = defineProps<{ data: DashboardLoginChart }>();
const { isDark } = usePreferences();
const chartRef = ref<EchartsUIType>();
const { renderEcharts } = useEcharts(chartRef);

function drawChart() {
  if (!chartRef.value) return;
  const dark = isDark.value;
  const primaryColor = dark ? '#3c7eff' : '#165dff';
  const gridLineColor = dark ? '#333335' : '#e5e6eb';
  const axisLineColor = dark ? '#333335' : '#e5e6eb';
  const labelColor = dark ? 'rgba(255,255,255,0.65)' : '#596778';

  renderEcharts({
    animation: false,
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
      data: props.data.xAxis,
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
        smooth: false,
        showSymbol: false,
        symbol: 'circle',
        symbolSize: 6,
        data: props.data.chartsData,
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

watch([isDark, () => props.data], drawChart);
onMounted(drawChart);
</script>

<template>
  <EchartsUI ref="chartRef" height="clamp(240px, 30cqi, 340px)" class="mt-3 grow" />
  <details class="mt-2 text-xs text-muted-foreground">
    <summary class="w-fit cursor-pointer">
      {{ $t('dashboard.analytics.dailyBreakdown') }}
    </summary>
    <dl class="mt-2 tabular-nums">
      <div
        v-for="(day, index) in data.xAxis"
        :key="day"
        class="flex justify-between border-b border-border py-1"
      >
        <dt>{{ day }}</dt>
        <dd>{{ data.chartsData[index] }}</dd>
      </div>
    </dl>
  </details>
</template>

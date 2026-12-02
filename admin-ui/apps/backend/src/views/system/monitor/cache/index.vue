<script lang="ts" setup>
import type { MonitorApi } from '#/api/system/monitor';
import type { EchartsUIType } from '@vben/plugins/echarts';
import type {
  PrimaryTableCol,
  TableRowData,
} from 'tdesign-vue-next/es/table/type';

import { computed, onMounted, ref, watch } from 'vue';

import { Page } from '@vben/common-ui';
import { $t } from '@vben/locales';
import { EchartsUI, useEcharts } from '@vben/plugins/echarts';
import { usePreferences } from '@vben/preferences';

import { message } from '#/adapter/tdesign';
import {
  clearAllCache,
  deleteCacheKey,
  getCacheInfo,
  viewCache,
} from '#/api/system/monitor';
import { logger } from '#/utils/logger';

import {
  BrowseIcon,
  DeleteIcon,
  RefreshIcon,
  SearchIcon,
} from '#/components/icons';
import {
  Button,
  DialogPlugin,
  Input,
  Popconfirm,
  Space,
  Table,
  Tooltip,
} from 'tdesign-vue-next';

defineOptions({ name: 'SystemCache' });

const { isDark } = usePreferences();

const loading = ref(false);
const clearingAll = ref(false);
const batchDeleting = ref(false);
const serverInfo = ref<MonitorApi.CacheServerInfo>({});
const cacheKeys = ref<string[]>([]);
const selectedKeys = ref<string[]>([]);
const searchKey = ref('');
const cacheContent = ref('');
const activeKey = ref('');
const lastUpdated = ref('');

const memoryChartRef = ref<EchartsUIType>();
const { renderEcharts: renderMemoryChart } = useEcharts(memoryChartRef);

interface StatItem {
  label: string;
  tone?: 'danger' | 'default' | 'success' | 'warning';
  unit?: string;
  value: number | string;
}

interface StatGroup {
  items: StatItem[];
  title: string;
}

const statGroups = computed<StatGroup[]>(() => {
  const s = serverInfo.value;
  const blocked = Number(s.blocked_clients || 0);
  const rejected = Number(s.rejected_conn || 0);
  const fragRatio = Number(s.mem_fragment_ratio || 0);
  const hitRate = s.hit_rate;

  return [
    {
      title: $t('system.monitor.cache.groupRuntime'),
      items: [
        {
          label: $t('system.monitor.cache.redisVersion'),
          value: s.version || '-',
        },
        {
          label: $t('system.monitor.cache.runMode'),
          value: s.redis_mode || '-',
        },
        { label: $t('system.monitor.cache.port'), value: s.port || '-' },
        {
          label: $t('system.monitor.cache.runDays'),
          value: s.run_days || '-',
          unit: $t('common.daysUnit'),
        },
        {
          label: $t('system.monitor.cache.aofStatus'),
          value: s.aof_enabled || '-',
          tone:
            String(s.aof_enabled || '').toLowerCase() === '1' ||
            String(s.aof_enabled || '').toLowerCase() === 'yes' ||
            String(s.aof_enabled || '') === '开启'
              ? 'success'
              : 'default',
        },
      ],
    },
    {
      title: $t('system.monitor.cache.groupTraffic'),
      items: [
        {
          label: $t('system.monitor.cache.clientConnections'),
          value: s.clients || '-',
        },
        {
          label: $t('system.monitor.cache.qps'),
          value: s.qps || '-',
          unit: 'ops/s',
        },
        {
          label: $t('system.monitor.cache.hitRate'),
          value: hitRate != null ? `${hitRate.toFixed(2)}%` : '-',
          tone:
            hitRate != null && hitRate >= 80
              ? 'success'
              : hitRate != null && hitRate < 50
                ? 'warning'
                : 'default',
        },
        {
          label: $t('system.monitor.cache.totalCommands'),
          value: s.total_commands || '-',
        },
        {
          label: $t('system.monitor.cache.blockedClients'),
          value: s.blocked_clients ?? '-',
          tone: blocked > 0 ? 'warning' : 'default',
        },
      ],
    },
    {
      title: $t('system.monitor.cache.groupMemory'),
      items: [
        {
          label: $t('system.monitor.cache.systemUsedKeys'),
          value: s.sys_total_keys ?? '-',
        },
        {
          label: $t('system.monitor.cache.expiredKeys'),
          value: s.expired_keys || '-',
        },
        {
          label: $t('system.monitor.cache.memoryPeak'),
          value: s.memory_peak || '-',
        },
        {
          label: $t('system.monitor.cache.memFragmentRatio'),
          value: s.mem_fragment_ratio || '-',
          tone: fragRatio > 1.5 ? 'warning' : 'default',
        },
        {
          label: $t('system.monitor.cache.rejectedConn'),
          value: s.rejected_conn ?? '-',
          tone: rejected > 0 ? 'danger' : 'default',
        },
      ],
    },
  ];
});

function getToneClass(tone?: StatItem['tone']) {
  switch (tone) {
    case 'danger': {
      return 'text-destructive';
    }
    case 'success': {
      return 'text-emerald-600 dark:text-emerald-400';
    }
    case 'warning': {
      return 'text-amber-600 dark:text-amber-400';
    }
    default: {
      return 'text-foreground';
    }
  }
}

const memoryValue = computed(() => {
  const val = serverInfo.value.use_memory;
  if (!val) return 0;
  const num = Number.parseFloat(val);
  return Number.isNaN(num) ? 0 : num;
});

const memoryUnit = computed(() => {
  const val = serverInfo.value.use_memory;
  if (!val) return 'MB';
  const match = val.match(/[a-zA-Z]+$/);
  return match ? match[0].toUpperCase() : 'MB';
});

function renderMemoryGauge() {
  const value = memoryValue.value;
  const unit = memoryUnit.value;
  let displayValue = value;
  let displayUnit = unit;

  if (unit === 'B' || (!unit && value > 1024 * 1024 * 1024)) {
    displayValue = value / 1024 / 1024 / 1024;
    displayUnit = 'GB';
  } else if (unit === 'K' || unit === 'KB' || (!unit && value > 1024 * 1024)) {
    displayValue = value / 1024 / 1024;
    displayUnit = 'MB';
  }

  const maxValue = displayValue > 0 ? Math.ceil(displayValue * 2.5) : 10;
  const dark = isDark.value;
  const primaryColor = dark ? '#3c7eff' : '#165dff';
  const detailColor = dark ? 'rgba(255,255,255,0.9)' : '#1d2129';
  const mutedColor = dark ? 'rgba(255,255,255,0.55)' : '#86909c';
  const trackColor = dark ? '#333335' : '#f2f3f5';

  renderMemoryChart({
    series: [
      {
        type: 'gauge',
        center: ['50%', '58%'],
        radius: '92%',
        startAngle: 200,
        endAngle: -20,
        min: 0,
        max: maxValue,
        splitNumber: 4,
        itemStyle: { color: primaryColor },
        progress: { show: true, width: 10, roundCap: true },
        pointer: { show: false },
        axisLine: {
          roundCap: true,
          lineStyle: { width: 10, color: [[1, trackColor]] },
        },
        axisTick: { show: false },
        splitLine: { show: false },
        axisLabel: { show: false },
        title: {
          show: true,
          offsetCenter: [0, '36%'],
          fontSize: 12,
          color: mutedColor,
        },
        detail: {
          valueAnimation: true,
          fontSize: 22,
          fontWeight: 600,
          offsetCenter: [0, '-4%'],
          formatter: `{value} ${displayUnit}`,
          color: detailColor,
        },
        data: [
          {
            value: Number(displayValue.toFixed(2)),
            name: $t('system.monitor.cache.memoryUsage'),
          },
        ],
      },
    ],
  });
}

watch(
  [() => serverInfo.value.use_memory, isDark],
  () => {
    if (serverInfo.value.use_memory) {
      renderMemoryGauge();
    }
  },
  { immediate: true },
);

const columns = computed<PrimaryTableCol<TableRowData>[]>(() => [
  { colKey: 'row-select', type: 'multiple', width: 46 },
  { colKey: 'name', title: $t('system.monitor.cache.keyName'), ellipsis: true },
  { colKey: 'action', title: $t('common.action'), width: 150, align: 'right' },
]);

const filteredData = computed(() => {
  if (!searchKey.value) return cacheKeys.value.map((name) => ({ name }));
  const keyword = searchKey.value.toLowerCase();
  return cacheKeys.value
    .filter((name) => name.toLowerCase().includes(keyword))
    .map((name) => ({ name }));
});

const formattedContent = computed(() => {
  if (!cacheContent.value) return '';
  try {
    const parsed = JSON.parse(cacheContent.value);
    return JSON.stringify(parsed, null, 2);
  } catch {
    return cacheContent.value;
  }
});

const isJsonContent = computed(() => {
  if (!cacheContent.value) return false;
  try {
    JSON.parse(cacheContent.value);
    return true;
  } catch {
    return false;
  }
});

async function fetchCacheInfo() {
  loading.value = true;
  try {
    const response = await getCacheInfo();
    serverInfo.value = response.server || {};
    cacheKeys.value = response.keys || [];
    lastUpdated.value = new Date().toLocaleTimeString();
  } catch (error) {
    logger.error(error);
    message.error($t('common.cacheInfoFailed'));
  } finally {
    loading.value = false;
  }
}

async function handleViewKey(key: string) {
  activeKey.value = key;
  try {
    const response = await viewCache({ key });
    cacheContent.value = response?.content || '';
  } catch (error) {
    logger.error(error);
    message.error($t('common.cacheViewFailed'));
  }
}

async function handleDeleteKey(key: string) {
  try {
    await deleteCacheKey({ key });
    message.success($t('common.deleteSuccess'));
    if (activeKey.value === key) {
      activeKey.value = '';
      cacheContent.value = '';
    }
    selectedKeys.value = selectedKeys.value.filter((k) => k !== key);
    await fetchCacheInfo();
  } catch (error) {
    logger.error(error);
    message.error($t('common.deleteFailed'));
  }
}

function handleClearAll() {
  const dialog = DialogPlugin.confirm({
    header: $t('common.clearAllCache'),
    body: $t('system.monitor.cache.clearAllDangerBody', [
      cacheKeys.value.length,
    ]),
    theme: 'danger',
    confirmBtn: {
      content: $t('system.monitor.cache.clearAll'),
      theme: 'danger',
    },
    onConfirm: async () => {
      clearingAll.value = true;
      dialog.update({
        confirmBtn: {
          content: $t('system.monitor.cache.clearAll'),
          theme: 'danger',
          loading: true,
        },
      });
      try {
        await clearAllCache();
        message.success($t('common.clearCacheSuccess'));
        cacheContent.value = '';
        activeKey.value = '';
        selectedKeys.value = [];
        await fetchCacheInfo();
        dialog.hide();
      } catch (error) {
        logger.error(error);
        message.error($t('common.clearCacheFailed'));
      } finally {
        clearingAll.value = false;
        dialog.update({
          confirmBtn: {
            content: $t('system.monitor.cache.clearAll'),
            theme: 'danger',
            loading: false,
          },
        });
      }
    },
  });
}

async function handleBatchDelete() {
  if (selectedKeys.value.length === 0) {
    message.warning($t('common.selectCacheFirst'));
    return;
  }

  batchDeleting.value = true;
  try {
    for (const key of selectedKeys.value) {
      await deleteCacheKey({ key });
    }
    message.success($t('common.batchDeleteSuccess'));
    selectedKeys.value = [];
    cacheContent.value = '';
    activeKey.value = '';
    await fetchCacheInfo();
  } catch (error) {
    logger.error(error);
    message.error($t('common.batchDeleteFailed'));
  } finally {
    batchDeleting.value = false;
  }
}

function handleSelectChange(value: Array<number | string>) {
  selectedKeys.value = value.map((item) => String(item));
}

function handleCopyContent() {
  if (!cacheContent.value) return;
  navigator.clipboard
    .writeText(formattedContent.value)
    .then(() => {
      message.success($t('common.copySuccess'));
    })
    .catch(() => {
      message.error($t('common.copyFailed'));
    });
}

onMounted(() => {
  void fetchCacheInfo();
});
</script>

<template>
  <Page auto-content-height>
    <div class="flex h-full flex-col gap-3.5">
      <!-- Top Header Bar -->
      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="flex items-center gap-3">
          <h1 class="text-base font-semibold tracking-tight text-foreground">
            {{ $t('system.monitor.cache.redisInfo') }}
          </h1>
          <span
            v-if="lastUpdated"
            class="text-xs tabular-nums text-muted-foreground"
          >
            {{ $t('common.lastUpdatedAt', [lastUpdated]) }}
          </span>
        </div>
        <Tooltip :content="$t('common.refresh')">
          <Button
            :aria-label="$t('common.refresh')"
            :loading="loading"
            size="small"
            variant="outline"
            @click="fetchCacheInfo"
          >
            <template #icon><RefreshIcon /></template>
            {{ $t('common.refresh') }}
          </Button>
        </Tooltip>
      </div>

      <!-- Compact 4-Column Telemetry Strip (3 Stat Groups + Clean Arc Gauge) -->
      <div class="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-4">
        <section
          v-for="group in statGroups"
          :key="group.title"
          class="rounded-lg border border-border bg-card px-4 py-3.5"
        >
          <h2 class="mb-2 text-[13px] font-medium text-foreground">
            {{ group.title }}
          </h2>
          <div class="divide-y divide-border/60">
            <div
              v-for="item in group.items"
              :key="item.label"
              class="flex items-center justify-between py-1.5 text-xs"
            >
              <span class="text-muted-foreground">{{ item.label }}</span>
              <span
                class="font-semibold tabular-nums"
                :class="getToneClass(item.tone)"
              >
                {{ item.value }}
                <span
                  v-if="item.unit"
                  class="ml-0.5 text-xs font-normal text-muted-foreground"
                >
                  {{ item.unit }}
                </span>
              </span>
            </div>
          </div>
        </section>

        <section
          class="flex min-w-0 flex-col overflow-hidden rounded-lg border border-border bg-card px-4 py-3.5"
        >
          <h2 class="text-[13px] font-medium text-foreground">
            {{ $t('system.monitor.cache.memoryUsage') }}
          </h2>
          <EchartsUI ref="memoryChartRef" class="h-36 flex-1" />
        </section>
      </div>

      <!-- Unified One-Surface Cache Data Management -->
      <section
        class="flex min-h-0 flex-1 flex-col rounded-lg border border-border bg-card"
      >
        <div
          class="flex flex-wrap items-center justify-between gap-2 border-b border-border/70 px-5 py-3.5"
        >
          <div class="flex items-center gap-2">
            <h2 class="text-sm font-semibold text-foreground">
              {{ $t('system.monitor.cache.dataManagement') }}
            </h2>
            <span
              class="rounded-full bg-muted px-2 py-0.5 text-xs font-medium tabular-nums text-muted-foreground"
            >
              {{ filteredData.length }}
            </span>
          </div>
          <Space>
            <Popconfirm
              :content="
                $t('common.batchDeleteCountConfirm', [selectedKeys.length])
              "
              :disabled="selectedKeys.length === 0"
              @confirm="handleBatchDelete"
            >
              <Button
                :disabled="selectedKeys.length === 0"
                :loading="batchDeleting"
                size="small"
                theme="danger"
                variant="outline"
              >
                {{ $t('common.batchDelete')
                }}<template v-if="selectedKeys.length > 0">
                  ({{ selectedKeys.length }})
                </template>
              </Button>
            </Popconfirm>
            <Button
              :loading="clearingAll"
              size="small"
              theme="danger"
              @click="handleClearAll"
            >
              <template #icon><DeleteIcon /></template>
              {{ $t('system.monitor.cache.clearAll') }}
            </Button>
          </Space>
        </div>

        <div class="flex min-h-0 flex-1 flex-col gap-4 p-5 lg:flex-row">
          <!-- Left: Cache Key Table -->
          <div class="flex min-h-0 flex-1 flex-col lg:w-3/5">
            <Input
              v-model="searchKey"
              :placeholder="$t('system.monitor.cache.searchKeyPlaceholder')"
              clearable
              class="mb-3 w-full"
            >
              <template #prefix-icon><SearchIcon /></template>
            </Input>

            <div class="min-h-0 flex-1 overflow-auto">
              <Table
                :columns="columns"
                :data="filteredData"
                :loading="loading"
                :selected-row-keys="selectedKeys"
                row-key="name"
                hover
                class="cursor-pointer"
                @row-click="({ row }) => handleViewKey(row?.name)"
                @select-change="handleSelectChange"
              >
                <template #name="{ row }">
                  <span
                    class="font-mono text-xs"
                    :class="
                      activeKey === row?.name
                        ? 'font-semibold text-primary'
                        : 'text-foreground'
                    "
                  >
                    {{ row?.name }}
                  </span>
                </template>
                <template #action="{ row }">
                  <Space size="small">
                    <Button
                      size="small"
                      theme="primary"
                      variant="text"
                      @click="handleViewKey(row?.name)"
                    >
                      <template #icon><BrowseIcon /></template>
                      {{ $t('common.detail') }}
                    </Button>
                    <Popconfirm
                      :content="
                        $t('system.monitor.cache.confirmDeleteKey', [row?.name])
                      "
                      @confirm="handleDeleteKey(row?.name)"
                    >
                      <Button size="small" theme="danger" variant="text">
                        <template #icon><DeleteIcon /></template>
                        {{ $t('common.delete') }}
                      </Button>
                    </Popconfirm>
                  </Space>
                </template>
              </Table>
            </div>
          </div>

          <!-- Right: Cache Content Inspector -->
          <div class="flex min-h-0 flex-col gap-2.5 lg:w-2/5">
            <div class="flex items-center justify-between gap-2">
              <div class="flex min-w-0 items-center gap-2">
                <span class="shrink-0 text-xs font-semibold text-foreground">
                  {{ $t('system.monitor.cache.contentTitle') }}
                </span>
                <span
                  v-if="activeKey"
                  class="truncate rounded-sm bg-primary/10 px-1.5 py-0.5 font-mono text-xs text-primary"
                >
                  {{ activeKey }}
                </span>
                <span
                  v-if="isJsonContent"
                  class="shrink-0 rounded-sm bg-[#e8ffea] px-1.5 py-0.5 text-xs font-medium text-[#00b42a] dark:bg-emerald-500/15 dark:text-emerald-400"
                >
                  JSON
                </span>
              </div>
              <Button
                v-if="cacheContent"
                size="small"
                variant="text"
                theme="primary"
                @click="handleCopyContent"
              >
                {{ $t('common.copy') }}
              </Button>
            </div>
            <div
              class="min-h-[180px] flex-1 overflow-auto rounded-lg border border-border bg-muted/45 p-3.5"
            >
              <pre
                v-if="formattedContent"
                class="m-0 font-mono text-xs leading-relaxed text-foreground"
              >{{ formattedContent }}</pre>
              <div
                v-else
                class="flex h-full items-center justify-center text-xs text-muted-foreground"
              >
                {{ $t('system.monitor.cache.contentPlaceholder') }}
              </div>
            </div>
          </div>
        </div>
      </section>
    </div>
  </Page>
</template>

<style scoped>
pre {
  white-space: pre-wrap;
  word-break: break-all;
}
</style>

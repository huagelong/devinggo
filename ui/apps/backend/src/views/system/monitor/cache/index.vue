<script lang="ts" setup>
import { dialog as confirmationDialog } from '#/adapter/confirm-dialog';
import CrudTableFrame from '#/components/crud/crud-table-frame.vue';

import type { MonitorApi } from '#/api/system/monitor';
import type {
  PrimaryTableCol,
  TableRowData,
} from 'tdesign-vue-next/es/table/type';

import { computed, onMounted, ref } from 'vue';

import { Page, VbenIcon } from '@vben/common-ui';
import { $t } from '@vben/locales';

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
  Input,
  Popconfirm,
  Space,
  Table,
} from 'tdesign-vue-next';

defineOptions({ name: 'SystemCache' });

const loading = ref(false);
const clearingAll = ref(false);
const batchDeleting = ref(false);
const backend = ref<MonitorApi.CacheInfo['backend']>();
const serverInfo = ref<MonitorApi.CacheServerInfo>({});
const cacheKeys = ref<string[]>([]);
const selectedKeys = ref<string[]>([]);
const searchKey = ref('');
const cacheContent = ref('');
const activeKey = ref('');
const lastUpdated = ref('');

type Tone = 'danger' | 'default' | 'success' | 'warning';

function getToneClass(tone?: Tone) {
  switch (tone) {
    case 'danger': {
      return 'text-destructive';
    }
    case 'success': {
      return 'text-[#00b42a] dark:text-emerald-400';
    }
    case 'warning': {
      return 'text-[#ff7d00] dark:text-amber-400';
    }
    default: {
      return 'text-foreground';
    }
  }
}

function parseByteSize(raw?: string): number {
  if (!raw) return 0;
  const num = Number.parseFloat(raw);
  if (Number.isNaN(num)) return 0;
  const unit = raw.replace(/^[\d.\s]+/, '').trim().toUpperCase();
  if (unit.startsWith('G')) return num * 1024 * 1024 * 1024;
  if (unit.startsWith('M')) return num * 1024 * 1024;
  if (unit.startsWith('K')) return num * 1024;
  return num;
}

const memoryPercent = computed(() => {
  const used = parseByteSize(serverInfo.value.use_memory);
  const peak = parseByteSize(serverInfo.value.memory_peak);
  if (used <= 0 || peak <= 0) return 0;
  return Math.min(100, Math.max(4, Math.round((used / peak) * 100)));
});

const hitRateTone = computed<Tone>(() => {
  const rate = serverInfo.value.hit_rate;
  if (rate == null) return 'default';
  if (rate >= 80) return 'success';
  if (rate < 50) return 'warning';
  return 'default';
});

const fragRatioTone = computed<Tone>(() => {
  const ratio = Number(serverInfo.value.mem_fragment_ratio || 0);
  return ratio > 1.5 ? 'warning' : 'default';
});

const blockedTone = computed<Tone>(() =>
  Number(serverInfo.value.blocked_clients || 0) > 0 ? 'warning' : 'default',
);

const rejectedTone = computed<Tone>(() =>
  Number(serverInfo.value.rejected_conn || 0) > 0 ? 'danger' : 'default',
);

const aofEnabled = computed(() => {
  const val = String(serverInfo.value.aof_enabled || '').toLowerCase();
  return val === '1' || val === 'yes' || val === '开启';
});

const columns = computed<PrimaryTableCol<TableRowData>[]>(() => [
  { colKey: 'row-select', type: 'multiple', width: 46 },
  { colKey: 'name', title: $t('system.monitor.cache.keyName'), ellipsis: true },
  { colKey: 'action', title: $t('common.action'), width: 156, align: 'right' },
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
    backend.value = response.backend;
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
  if (!key) return;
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
  const dialog = confirmationDialog.confirm({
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
    <div class="flex h-full min-w-0 flex-col gap-4">
      <section class="rounded-md border border-border bg-card">
        <div
          class="flex flex-wrap items-center justify-between gap-3 border-b border-border px-5 py-3.5"
        >
          <div class="flex flex-wrap items-center gap-3">
            <h1 class="text-base font-semibold tracking-tight text-foreground">
              {{ $t('system.monitor.cache.overview') }}
            </h1>
            <div
              v-if="backend === 'redis'"
              class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground"
            >
              <span
                class="inline-flex items-center gap-1.5 rounded bg-muted px-2 py-0.5 font-mono text-foreground"
              >
                <span class="size-1.5 rounded-full bg-[#00b42a]" />
                Redis v{{ serverInfo.version || '-' }}
              </span>
              <span class="rounded bg-muted px-2 py-0.5">
                {{ serverInfo.redis_mode || '-' }} · :{{ serverInfo.port || '-' }}
              </span>
              <span
                class="rounded px-2 py-0.5"
                :class="
                  aofEnabled
                    ? 'bg-[#e8ffea] text-[#00b42a] dark:bg-emerald-500/15 dark:text-emerald-400'
                    : 'bg-muted text-muted-foreground'
                "
              >
                AOF {{ serverInfo.aof_enabled || '-' }}
              </span>
            </div>
            <span
              v-else-if="backend === 'database'"
              class="rounded bg-muted px-2 py-0.5 text-xs text-muted-foreground"
            >
              {{ $t('system.monitor.cache.databaseStorage') }}
            </span>
          </div>

          <div class="flex items-center gap-3">
            <span
              v-if="lastUpdated"
              class="text-xs tabular-nums text-muted-foreground"
            >
              {{ $t('common.lastUpdatedAt', [lastUpdated]) }}
            </span>
            <Button
              :aria-label="$t('common.refresh')"
              :loading="loading"
              variant="outline"
              @click="fetchCacheInfo"
            >
              <template #icon><RefreshIcon /></template>
              {{ $t('common.refresh') }}
            </Button>
          </div>
        </div>

        <div
          v-if="backend === 'redis'"
          class="grid grid-cols-1 divide-y divide-border sm:grid-cols-2 sm:divide-y-0 xl:grid-cols-4 xl:divide-x"
        >
          <!-- KPI 1: Memory -->
          <div class="flex flex-col justify-between gap-3 px-5 py-4">
            <div>
              <div class="text-sm text-muted-foreground">
                {{ $t('system.monitor.cache.memoryUsage') }}
              </div>
              <div
                class="mt-1.5 text-2xl font-semibold tracking-tight tabular-nums text-foreground"
              >
                {{ serverInfo.use_memory || '-' }}
              </div>
              <div class="mt-2.5 h-1.5 w-full overflow-hidden rounded-full bg-muted">
                <div
                  class="h-full rounded-full bg-primary transition-all duration-300"
                  :style="{ width: `${memoryPercent}%` }"
                />
              </div>
            </div>
            <div class="space-y-1.5 text-sm">
              <div class="flex items-center justify-between">
                <span class="text-muted-foreground">
                  {{ $t('system.monitor.cache.memoryPeak') }}
                </span>
                <span class="font-medium tabular-nums text-foreground">
                  {{ serverInfo.memory_peak || '-' }}
                </span>
              </div>
              <div class="flex items-center justify-between">
                <span class="text-muted-foreground">
                  {{ $t('system.monitor.cache.memFragmentRatio') }}
                </span>
                <span
                  class="font-medium tabular-nums"
                  :class="getToneClass(fragRatioTone)"
                >
                  {{ serverInfo.mem_fragment_ratio || '-' }}
                </span>
              </div>
            </div>
          </div>

          <!-- KPI 2: Hit Rate & Throughput -->
          <div class="flex flex-col justify-between gap-3 px-5 py-4">
            <div>
              <div class="text-sm text-muted-foreground">
                {{ $t('system.monitor.cache.hitRate') }}
              </div>
              <div
                class="mt-1.5 text-2xl font-semibold tracking-tight tabular-nums"
                :class="getToneClass(hitRateTone)"
              >
                {{
                  serverInfo.hit_rate != null
                    ? `${serverInfo.hit_rate.toFixed(2)}%`
                    : '-'
                }}
              </div>
            </div>
            <div class="space-y-1.5 text-sm">
              <div class="flex items-center justify-between">
                <span class="text-muted-foreground">
                  {{ $t('system.monitor.cache.qps') }}
                </span>
                <span class="font-medium tabular-nums text-foreground">
                  {{ serverInfo.qps ?? '-' }}
                  <span class="text-xs font-normal text-muted-foreground">ops/s</span>
                </span>
              </div>
              <div class="flex items-center justify-between">
                <span class="text-muted-foreground">
                  {{ $t('system.monitor.cache.totalCommands') }}
                </span>
                <span class="font-medium tabular-nums text-foreground">
                  {{ serverInfo.total_commands || '-' }}
                </span>
              </div>
            </div>
          </div>

          <!-- KPI 3: Client Connections -->
          <div class="flex flex-col justify-between gap-3 px-5 py-4">
            <div>
              <div class="text-sm text-muted-foreground">
                {{ $t('system.monitor.cache.clientConnections') }}
              </div>
              <div
                class="mt-1.5 text-2xl font-semibold tracking-tight tabular-nums text-foreground"
              >
                {{ serverInfo.clients ?? '-' }}
              </div>
            </div>
            <div class="space-y-1.5 text-sm">
              <div class="flex items-center justify-between">
                <span class="text-muted-foreground">
                  {{ $t('system.monitor.cache.blockedClients') }}
                </span>
                <span
                  class="font-medium tabular-nums"
                  :class="getToneClass(blockedTone)"
                >
                  {{ serverInfo.blocked_clients ?? '-' }}
                </span>
              </div>
              <div class="flex items-center justify-between">
                <span class="text-muted-foreground">
                  {{ $t('system.monitor.cache.rejectedConn') }}
                </span>
                <span
                  class="font-medium tabular-nums"
                  :class="getToneClass(rejectedTone)"
                >
                  {{ serverInfo.rejected_conn ?? '-' }}
                </span>
              </div>
            </div>
          </div>

          <!-- KPI 4: Keyspace & Uptime -->
          <div class="flex flex-col justify-between gap-3 px-5 py-4">
            <div>
              <div class="text-sm text-muted-foreground">
                {{ $t('system.monitor.cache.systemUsedKeys') }}
              </div>
              <div
                class="mt-1.5 text-2xl font-semibold tracking-tight tabular-nums text-foreground"
              >
                {{ serverInfo.sys_total_keys ?? '-' }}
              </div>
            </div>
            <div class="space-y-1.5 text-sm">
              <div class="flex items-center justify-between">
                <span class="text-muted-foreground">
                  {{ $t('system.monitor.cache.expiredKeys') }}
                </span>
                <span class="font-medium tabular-nums text-foreground">
                  {{ serverInfo.expired_keys || '-' }}
                </span>
              </div>
              <div class="flex items-center justify-between">
                <span class="text-muted-foreground">
                  {{ $t('system.monitor.cache.runDays') }}
                </span>
                <span class="font-medium tabular-nums text-foreground">
                  {{ serverInfo.run_days ?? '-' }}
                  <span class="text-xs font-normal text-muted-foreground">
                    {{ $t('common.daysUnit') }}
                  </span>
                </span>
              </div>
            </div>
          </div>
        </div>
        <div v-else-if="backend === 'database'" class="px-5 py-4">
          <div class="text-sm text-muted-foreground">
            {{ $t('system.monitor.cache.activeKeys') }}
          </div>
          <div class="mt-1.5 text-2xl font-semibold tracking-tight tabular-nums text-foreground">
            {{ cacheKeys.length }}
          </div>
        </div>
      </section>

      <!-- Unified Split-Pane Cache Key Explorer -->
      <section
        class="flex min-h-0 flex-1 flex-col overflow-hidden rounded-md border border-border bg-card"
      >
        <div
          class="flex flex-wrap items-center justify-between gap-3 border-b border-border px-5 py-3.5"
        >
          <div class="flex items-center gap-2">
            <h2 class="text-sm font-semibold text-foreground">
              {{ $t('system.monitor.cache.dataManagement') }}
            </h2>
            <span
              class="rounded bg-muted px-2 py-0.5 text-xs font-medium tabular-nums text-muted-foreground"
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
              theme="danger"
              variant="outline"
              @click="handleClearAll"
            >
              <template #icon><DeleteIcon /></template>
              {{ $t('system.monitor.cache.clearAll') }}
            </Button>
          </Space>
        </div>

        <div class="grid min-h-0 flex-1 grid-cols-1 lg:grid-cols-12">
          <!-- Left: Cache Key Table -->
          <div class="flex min-h-0 flex-col p-5 lg:col-span-7">
            <Input
              v-model="searchKey"
              :placeholder="$t('system.monitor.cache.searchKeyPlaceholder')"
              clearable
              class="mb-3.5 w-full"
            >
              <template #prefix-icon><SearchIcon /></template>
            </Input>

            <div class="min-h-0 flex-1 overflow-auto">
              <CrudTableFrame :columns="columns" @refresh="fetchCacheInfo" v-slot="{ columns: visibleTableColumns }">
                <Table
                  :columns="visibleTableColumns"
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
                      class="font-mono text-sm"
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
                        @click.stop="handleViewKey(row?.name)"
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
                        <Button
                          size="small"
                          theme="danger"
                          variant="text"
                          @click.stop
                        >
                          <template #icon><DeleteIcon /></template>
                          {{ $t('common.delete') }}
                        </Button>
                      </Popconfirm>
                    </Space>
                  </template>
                </Table>
              </CrudTableFrame>
            </div>
          </div>

          <!-- Right: Cache Content Inspector -->
          <div
            class="flex min-h-0 flex-col gap-3 border-t border-border bg-muted/25 p-5 lg:col-span-5 lg:border-l lg:border-t-0"
          >
            <div class="flex items-center justify-between gap-2">
              <div class="flex min-w-0 items-center gap-2">
                <span class="shrink-0 text-sm font-semibold text-foreground">
                  {{ $t('system.monitor.cache.contentTitle') }}
                </span>
                <span
                  v-if="activeKey"
                  class="truncate rounded bg-primary/10 px-2 py-0.5 font-mono text-xs text-primary"
                >
                  {{ activeKey }}
                </span>
                <span
                  v-if="isJsonContent"
                  class="shrink-0 rounded bg-[#e8ffea] px-1.5 py-0.5 text-xs font-medium text-[#00b42a] dark:bg-emerald-500/15 dark:text-emerald-400"
                >
                  JSON
                </span>
              </div>
              <Button
                v-if="cacheContent"
                size="small"
                variant="outline"
                theme="default"
                @click="handleCopyContent"
              >
                {{ $t('common.copy') }}
              </Button>
            </div>

            <div
              class="min-h-[200px] flex-1 overflow-auto rounded-md border border-border bg-card p-4"
            >
              <pre
                v-if="formattedContent"
                class="m-0 font-mono text-sm leading-relaxed text-foreground"
              >{{ formattedContent }}</pre>
              <div
                v-else
                class="flex h-full flex-col items-center justify-center gap-2.5 text-center"
              >
                <div
                  class="flex size-10 items-center justify-center rounded-full bg-muted text-muted-foreground"
                >
                  <VbenIcon icon="lucide:code-2" class="size-5" />
                </div>
                <div class="text-sm text-muted-foreground">
                  {{ $t('system.monitor.cache.contentPlaceholder') }}
                </div>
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

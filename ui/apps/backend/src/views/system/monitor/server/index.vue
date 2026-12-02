<script lang="ts" setup>
import type { MonitorApi } from '#/api/system/monitor';

import { onMounted, onUnmounted, ref, watch } from 'vue';

import { Page } from '@vben/common-ui';
import { $t } from '@vben/locales';

import { message } from '#/adapter/tdesign';
import { getServerInfo } from '#/api/system/monitor';
import { logger } from '#/utils/logger';
import { formatQueueMonitorTime } from '#/utils/queue-monitor-time';

import {
  CpuIcon,
  DesktopIcon,
  RefreshIcon,
  ServerIcon,
} from '#/components/icons';
import {
  Button,
  Card,
  Progress,
  Space,
  Switch,
  Tag,
} from 'tdesign-vue-next';

defineOptions({ name: 'SystemServer' });

const loading = ref(false);
const serverInfo = ref<MonitorApi.ServerInfoResponse | null>(null);
const hasServerApi = ref(true);
const autoRefresh = ref(true);
const lastUpdated = ref('');
const refreshTimer = ref<ReturnType<typeof setInterval>>();

function formatBytes(bytes: number): string {
  if (bytes === 0) return '0 B';
  const k = 1024;
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return `${Number.parseFloat((bytes / k ** i).toFixed(2))} ${sizes[i]}`;
}

function formatUptime(seconds: number): string {
  const days = Math.floor(seconds / 86400);
  const hours = Math.floor((seconds % 86400) / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);
    const parts: string[] = [];
    if (days > 0) parts.push(`${days}${$t('system.monitor.server.day')}`);
    if (hours > 0) parts.push(`${hours}${$t('system.monitor.server.hour')}`);
    if (minutes > 0) parts.push(`${minutes}${$t('system.monitor.server.minute')}`);
    return parts.join(' ') || `${seconds}${$t('system.monitor.server.second')}`;
}

async function fetchServerInfo() {
  if (!hasServerApi.value) return;

  loading.value = true;
  try {
    const response = await getServerInfo();
    serverInfo.value = response;
    lastUpdated.value = new Date().toLocaleTimeString();
  } catch (error: unknown) {
    if ((error as { response?: { status?: number } })?.response?.status === 404) {
      hasServerApi.value = false;
      stopAutoRefresh();
      message.info($t('common.serverMonitorNotAvailable'));
    } else {
      logger.error(error);
      message.error($t('common.serverInfoFailed'));
    }
  } finally {
    loading.value = false;
  }
}

function startAutoRefresh() {
  stopAutoRefresh();
  if (!autoRefresh.value || !hasServerApi.value) return;
  refreshTimer.value = setInterval(() => {
    void fetchServerInfo();
  }, 10000);
}

function stopAutoRefresh() {
  if (refreshTimer.value) {
    clearInterval(refreshTimer.value);
    refreshTimer.value = undefined;
  }
}

watch(autoRefresh, (enabled) => {
  if (enabled) {
    startAutoRefresh();
  } else {
    stopAutoRefresh();
  }
});

onMounted(() => {
  void fetchServerInfo();
  startAutoRefresh();
});

onUnmounted(() => {
  stopAutoRefresh();
});
</script>

<template>
  <Page auto-content-height>
    <div class="flex flex-col gap-3">
      <!-- API Not Available Notice -->
      <Card v-if="!hasServerApi">
        <div class="flex flex-col items-center justify-center py-12 text-muted-foreground/80">
          <ServerIcon class="mb-4 text-6xl" />
          <div class="text-lg">{{ $t('system.monitor.server.apiNotAvailable') }}</div>
          <div class="text-sm">{{ $t('system.monitor.server.apiNotAvailableDesc') }}</div>
        </div>
      </Card>

      <!-- Server Info Content -->
      <template v-else>
        <!-- System Overview -->
        <Card :title="$t('system.monitor.server.systemOverview')">
          <template #actions>
            <div class="flex flex-wrap items-center gap-3">
              <span v-if="lastUpdated" class="text-xs text-muted-foreground">
                {{ $t('common.lastUpdatedAt', [lastUpdated]) }}
              </span>
              <div class="flex items-center gap-1.5 text-xs text-muted-foreground">
                <span>{{ $t('system.monitor.db.autoRefresh') }}</span>
                <Switch v-model="autoRefresh" size="small" />
              </div>
              <Tag
                :theme="loading ? 'default' : autoRefresh ? 'success' : 'warning'"
                variant="light"
              >
                {{
                  loading
                    ? $t('system.monitor.server.refreshing')
                    : autoRefresh
                      ? $t('system.monitor.server.realtimeMonitoring')
                      : $t('system.monitor.server.paused')
                }}
              </Tag>
              <Button
                :loading="loading"
                size="small"
                variant="outline"
                @click="fetchServerInfo"
              >
                <template #icon><RefreshIcon /></template>
                {{ $t('common.refresh') }}
              </Button>
            </div>
          </template>
          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
            <div>
              <div class="mb-1.5 flex items-center gap-2 text-sm font-medium text-muted-foreground">
                <DesktopIcon />
                {{ $t('system.monitor.server.os') }}
              </div>
              <div class="font-mono text-sm text-foreground">{{ serverInfo?.os || '-' }}</div>
            </div>
            <div>
              <div class="mb-1.5 flex items-center gap-2 text-sm font-medium text-muted-foreground">
                <ServerIcon />
                {{ $t('system.monitor.server.arch') }}
              </div>
              <div class="font-mono text-sm text-foreground">{{ serverInfo?.arch || '-' }}</div>
            </div>
            <div>
              <div class="mb-1.5 text-sm font-medium text-muted-foreground">{{ $t('system.monitor.server.hostname') }}</div>
              <div class="font-mono text-sm text-foreground">{{ serverInfo?.hostname || '-' }}</div>
            </div>
            <div>
              <div class="mb-1.5 text-sm font-medium text-muted-foreground">{{ $t('system.monitor.server.uptime') }}</div>
              <div class="text-sm tabular-nums text-foreground">
                {{ serverInfo?.uptime ? formatUptime(serverInfo.uptime) : '-' }}
              </div>
            </div>
            <div>
              <div class="mb-1.5 text-sm font-medium text-muted-foreground">{{ $t('system.monitor.server.serverTime') }}</div>
              <div class="font-mono text-sm tabular-nums text-foreground">{{ formatQueueMonitorTime(serverInfo?.server_time) || '-' }}</div>
            </div>
            <div>
              <div class="mb-1.5 text-sm font-medium text-muted-foreground">{{ $t('system.monitor.server.goVersion') }}</div>
              <div class="font-mono text-sm tabular-nums text-foreground">{{ serverInfo?.go_runtime?.go_version || '-' }}</div>
            </div>
            <div>
              <div class="mb-1.5 text-sm font-medium text-muted-foreground">{{ $t('system.monitor.server.goroutines') }}</div>
              <div class="font-mono text-sm tabular-nums text-foreground">{{ serverInfo?.go_runtime?.goroutines || '-' }}</div>
            </div>
            <div>
              <div class="mb-1.5 text-sm font-medium text-muted-foreground">{{ $t('system.monitor.server.gcStats') }}</div>
              <div class="font-mono text-sm tabular-nums text-foreground">{{ serverInfo?.go_runtime?.gc_stats || '-' }}</div>
            </div>
          </div>
        </Card>

        <Card :title="$t('system.monitor.server.resourceUsage')">
          <template #actions><span class="text-xs text-muted-foreground">{{ $t('system.monitor.queue.snapshotAt') }} · {{ formatQueueMonitorTime(serverInfo?.server_time) || '—' }}</span></template>
        <div class="resource-grid">
          <section><h3>{{ $t('system.monitor.server.cpuUsage') }}</h3>
            <div class="flex flex-col gap-3 py-2">
              <Progress v-if="serverInfo?.cpu"
                :percentage="Number((serverInfo?.cpu?.usage ?? 0).toFixed(1))"
                :status="(serverInfo?.cpu?.usage ?? 0) > 80 ? 'error' : (serverInfo?.cpu?.usage ?? 0) > 60 ? 'warning' : 'active'"
                :label="`${(serverInfo?.cpu?.usage ?? 0).toFixed(1)}%`"
              />
              <div class="text-sm tabular-nums text-muted-foreground">
                <Space>
                  <span class="inline-flex items-center gap-1.5">
                    <CpuIcon />
                    {{ $t('system.monitor.server.cores') }}: {{ serverInfo?.cpu?.num ?? '-' }}
                  </span>
                  <span>{{ $t('system.monitor.server.model') }}: {{ serverInfo?.cpu?.model ?? '-' }}</span>
                </Space>
              </div>
            </div>
          </section>

          <section><h3>{{ $t('system.monitor.server.memoryUsage') }}</h3>
            <div class="flex flex-col gap-3 py-2">
              <Progress v-if="serverInfo?.memory"
                :percentage="Number((serverInfo?.memory?.usage ?? 0).toFixed(1))"
                :status="(serverInfo?.memory?.usage ?? 0) > 80 ? 'error' : (serverInfo?.memory?.usage ?? 0) > 60 ? 'warning' : 'active'"
                :label="`${(serverInfo?.memory?.usage ?? 0).toFixed(1)}%`"
              />
              <div class="text-sm tabular-nums text-muted-foreground">
                <Space>
                  <span>
                    {{ $t('system.monitor.server.used') }}: {{ serverInfo?.memory ? formatBytes(serverInfo.memory.used) : '—' }}
                  </span>
                  <span>
                    {{ $t('system.monitor.server.total') }}: {{ serverInfo?.memory ? formatBytes(serverInfo.memory.total) : '—' }}
                  </span>
                  <span>
                    {{ $t('system.monitor.server.available') }}: {{ serverInfo?.memory ? formatBytes(serverInfo.memory.free) : '—' }}
                  </span>
                </Space>
              </div>
            </div>
          </section>
          <section><h3>{{ $t('system.monitor.server.diskInfo') }}</h3>
          <div class="divide-y divide-border">
            <div
              v-for="(disk, index) in serverInfo?.disks ?? []"
              :key="index"
              class="py-2"
            >
              <div class="mb-2 font-mono text-[13px] font-medium text-foreground">
                {{ disk.mount_point }}
              </div>
              <Progress
                :percentage="Number(disk.usage.toFixed(1))"
                :status="disk.usage > 80 ? 'error' : disk.usage > 60 ? 'warning' : 'active'"
                :label="`${disk.usage.toFixed(1)}%`"
              />
              <div class="mt-2 text-xs tabular-nums text-muted-foreground">
                <Space>
                  <span>{{ $t('system.monitor.server.fileSystem') }}: {{ disk.file_system }}</span>
                  <span>
                    {{ $t('system.monitor.server.total') }}: {{ formatBytes(disk.total) }}
                  </span>
                  <span>
                    {{ $t('system.monitor.server.used') }}: {{ formatBytes(disk.used) }}
                  </span>
                </Space>
              </div>
            </div>
          </div>
          <div
            v-if="!serverInfo?.disks?.length"
            class="py-8 text-center text-muted-foreground"
          >
            {{ $t('system.monitor.server.noDiskInfo') }}
          </div>
          </section>
        </div>
        </Card>

        <!-- Go Runtime -->
        <Card :title="$t('system.monitor.server.goRuntime')">
          <div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
            <div>
              <div class="mb-1.5 text-sm font-medium text-muted-foreground">{{ $t('system.monitor.server.heapAlloc') }}</div>
              <div class="font-mono text-sm tabular-nums text-foreground">
                {{ formatBytes(serverInfo?.go_runtime?.heap_alloc ?? 0) }}
              </div>
            </div>
            <div>
              <div class="mb-1.5 text-sm font-medium text-muted-foreground">{{ $t('system.monitor.server.heapSysMemory') }}</div>
              <div class="font-mono text-sm tabular-nums text-foreground">
                {{ formatBytes(serverInfo?.go_runtime?.heap_sys ?? 0) }}
              </div>
            </div>
            <div>
              <div class="mb-1.5 text-sm font-medium text-muted-foreground">{{ $t('system.monitor.server.stackInUse') }}</div>
              <div class="font-mono text-sm tabular-nums text-foreground">
                {{ formatBytes(serverInfo?.go_runtime?.stack_in_use ?? 0) }}
              </div>
            </div>
          </div>
        </Card>
      </template>
    </div>
  </Page>
</template>

<style scoped>
.resource-grid { display: grid; gap: 16px; }
.resource-grid section { min-width: 0; overflow-wrap: anywhere; }
.resource-grid section + section { border-top: 1px solid hsl(var(--border)); padding-top: 12px; }
.resource-grid h3 { font-size: 14px; font-weight: 500; }
@media (min-width: 1024px) {
  .resource-grid { grid-template-columns: repeat(3, minmax(0, 1fr)); }
  .resource-grid section + section { border-top: 0; border-inline-start: 1px solid hsl(var(--border)); padding: 0 0 0 16px; }
}
</style>

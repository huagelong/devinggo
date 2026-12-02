<script lang="ts" setup>
import type { NoticeApi } from '#/api/system/notice';

import { computed, onMounted, ref } from 'vue';
import { useRouter } from 'vue-router';

import { Page, VbenIcon } from '@vben/common-ui';
import { preferences } from '@vben/preferences';
import { useAccessStore } from '@vben/stores';

import { getDashboardStatisticsApi } from '#/api/core/dashboard';
import { getNoticeList } from '#/api/system/common';
import { $t } from '#/locales';
import { logger } from '#/utils/logger';

import { RefreshIcon } from '#/components/icons';
import { Button, Skeleton } from 'tdesign-vue-next';

import AnalyticsTrends from './analytics-trends.vue';

defineOptions({ name: 'DashboardAnalytics' });

interface OverviewMetric {
  icon: string;
  key: string;
  title: string;
  totalTitle: string;
  totalValue: number;
  value: number;
}

const router = useRouter();
const accessStore = useAccessStore();

const loading = ref(true);
const loadError = ref(false);
const daysRange = ref<7 | 10 | 30>(10);
const periodLoginTotal = ref(0);
const notices = ref<NoticeApi.ListItem[]>([]);

const rangeOptions: Array<7 | 10 | 30> = [7, 10, 30];

const stats = ref({
  usersNew: 0,
  usersTotal: 0,
  attachmentsNew: 0,
  attachmentsTotal: 0,
  loginsNew: 0,
  loginsTotal: 0,
  operationsNew: 0,
  operationsTotal: 0,
});

const overviewItems = computed<OverviewMetric[]>(() => [
  {
    key: 'users',
    icon: 'lucide:users',
    title: $t('dashboard.analytics.userCount'),
    totalTitle: $t('dashboard.analytics.totalUserCount'),
    value: stats.value.usersNew,
    totalValue: stats.value.usersTotal,
  },
  {
    key: 'logins',
    icon: 'lucide:log-in',
    title: $t('dashboard.analytics.loginCount'),
    totalTitle: $t('dashboard.analytics.totalLoginCount'),
    value: stats.value.loginsNew,
    totalValue: stats.value.loginsTotal,
  },
  {
    key: 'operations',
    icon: 'lucide:activity',
    title: $t('dashboard.analytics.operationCount'),
    totalTitle: $t('dashboard.analytics.totalOperationCount'),
    value: stats.value.operationsNew,
    totalValue: stats.value.operationsTotal,
  },
  {
    key: 'attachments',
    icon: 'lucide:paperclip',
    title: $t('dashboard.analytics.attachmentCount'),
    totalTitle: $t('dashboard.analytics.totalAttachmentCount'),
    value: stats.value.attachmentsNew,
    totalValue: stats.value.attachmentsTotal,
  },
]);

function findMenu(menus: any[], matchPaths: string[], matchTitle: string): any {
  for (const menu of menus) {
    const path = String(menu.path || '');
    if (
      matchPaths.some((p) => path === p || path.endsWith(p)) ||
      menu.name === matchTitle
    ) {
      return menu;
    }
    if (menu.children?.length > 0) {
      const found = findMenu(menu.children, matchPaths, matchTitle);
      if (found) return found;
    }
  }
  return undefined;
}

const quickLinks = computed(() => {
  const candidates = [
    {
      icon: 'lucide:users',
      matchPaths: ['/system/user', '/user'],
      matchTitle: '用户管理',
      title: $t('system.user.title'),
    },
    {
      icon: 'lucide:shield',
      matchPaths: ['/system/role', '/role'],
      matchTitle: '角色管理',
      title: $t('system.role.title'),
    },
    {
      icon: 'lucide:menu',
      matchPaths: ['/system/menu', '/menu'],
      matchTitle: '菜单管理',
      title: $t('system.menu.manageTitle'),
    },
    {
      icon: 'lucide:book-open',
      matchPaths: ['/system/dict', '/dict'],
      matchTitle: '数据字典',
      title: $t('system.dict.title'),
    },
    {
      icon: 'lucide:clock',
      matchPaths: ['/system/crontab', '/crontab'],
      matchTitle: '定时任务',
      title: $t('system.crontab.title'),
    },
    {
      icon: 'lucide:settings',
      matchPaths: ['/system/config', '/config'],
      matchTitle: '配置',
      title: $t('system.config.title'),
    },
  ];
  return candidates
    .map((c) => {
      const m = findMenu(accessStore.accessMenus, c.matchPaths, c.matchTitle);
      if (!m) return null;
      return {
        icon: m.icon || c.icon,
        path: m.path as string,
        title: (m.name as string) || c.title,
      };
    })
    .filter((item): item is NonNullable<typeof item> => item !== null);
});

const noticeMenuPath = computed(() => {
  const m = findMenu(
    accessStore.accessMenus,
    ['/system/notice', '/notice'],
    '系统公告',
  );
  return m?.path as string | undefined;
});

const formattedToday = computed(() =>
  new Date().toLocaleDateString(preferences.app.locale || 'zh-CN', {
    month: 'short',
    day: 'numeric',
    weekday: 'short',
  }),
);

async function initData() {
  loading.value = true;
  loadError.value = false;
  try {
    const [data, noticeRes] = await Promise.all([
      getDashboardStatisticsApi(),
      getNoticeList({ page: 1, pageSize: 3 }).catch(() => ({ items: [] })),
    ]);
    stats.value = {
      usersNew: data.userStats?.new || 0,
      usersTotal: data.userStats?.total || 0,
      attachmentsNew: data.attachmentStats?.new || 0,
      attachmentsTotal: data.attachmentStats?.total || 0,
      loginsNew: data.loginStats?.new || 0,
      loginsTotal: data.loginStats?.total || 0,
      operationsNew: data.operationStats?.new || 0,
      operationsTotal: data.operationStats?.total || 0,
    };
    notices.value = noticeRes.items || [];
  } catch (error) {
    loadError.value = true;
    logger.error('Failed to load dashboard statistics', error);
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  void initData();
});
</script>

<template>
  <Page>
    <div class="flex flex-col gap-4">
      <!-- Page Header -->
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-3">
          <h1 class="text-xl font-semibold tracking-tight text-foreground">
            {{ $t('page.dashboard.analytics') }}
          </h1>
          <span
            class="inline-flex items-center gap-1.5 rounded-md border border-border bg-card px-2.5 py-1 text-xs font-normal tabular-nums text-muted-foreground"
          >
            <VbenIcon icon="lucide:calendar" class="h-3.5 w-3.5" />
            {{ formattedToday }}
          </span>
        </div>
        <Button
          :loading="loading"
          size="small"
          variant="outline"
          @click="initData"
        >
          <template #icon><RefreshIcon /></template>
          {{ $t('common.refresh') }}
        </Button>
      </div>

      <div
        v-if="loadError"
        role="alert"
        class="flex items-center justify-between rounded-lg border border-destructive/40 bg-destructive/10 px-4 py-3 text-sm text-destructive"
      >
        <span>{{ $t('common.loadFailed') }}</span>
        <Button size="small" theme="danger" variant="outline" @click="initData">
          {{ $t('common.retry') }}
        </Button>
      </div>

      <!-- Arco Design Pro KPI Strip (Restrained Neutral Hierarchy) -->
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
        <div
          v-for="item in overviewItems"
          :key="item.key"
          class="rounded-lg border border-border bg-card p-5"
        >
          <Skeleton :loading="loading" animation="gradient">
            <div class="flex items-center justify-between pb-2">
              <span class="text-[13px] font-medium text-muted-foreground">
                {{ item.title }}
              </span>
              <span
                class="flex h-8 w-8 items-center justify-center rounded-md bg-muted text-muted-foreground"
              >
                <VbenIcon :icon="item.icon" class="h-4 w-4 shrink-0" />
              </span>
            </div>
            <div
              class="text-2xl font-semibold tracking-tight tabular-nums text-foreground"
            >
              {{ item.value.toLocaleString() }}
            </div>
            <div
              class="mt-3 flex items-center justify-between border-t border-border pt-2.5 text-xs text-muted-foreground"
            >
              <span>{{ item.totalTitle }}</span>
              <span class="font-medium tabular-nums text-foreground">
                {{ item.totalValue.toLocaleString() }}
              </span>
            </div>
          </Skeleton>
        </div>
      </div>

      <!-- Main Asymmetric Content: 2/3 Chart + 1/3 Quick Access & Notices -->
      <div class="grid grid-cols-1 gap-4 xl:grid-cols-3">
        <!-- Login Trends Card -->
        <section class="min-w-0 overflow-hidden rounded-lg border border-border bg-card p-5 xl:col-span-2">
          <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
            <div class="flex items-baseline gap-2.5">
              <h2 class="text-base font-medium tracking-tight text-foreground">
                {{ $t('dashboard.analytics.loginChart') }}
              </h2>
              <span class="text-xs tabular-nums text-muted-foreground">
                {{
                  $t('dashboard.analytics.periodTotal', [
                    periodLoginTotal.toLocaleString(),
                  ])
                }}
              </span>
            </div>

            <!-- Range Segmented Control -->
            <div
              role="group"
              :aria-label="$t('dashboard.analytics.loginChart')"
              class="inline-flex items-center rounded-md bg-muted p-0.5"
            >
              <button
                v-for="d in rangeOptions"
                :key="d"
                type="button"
                :aria-pressed="daysRange === d"
                class="rounded-sm px-2.5 py-1 text-xs font-medium tabular-nums transition-all focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-primary"
                :class="
                  daysRange === d
                    ? 'bg-card text-primary'
                    : 'text-muted-foreground hover:text-foreground'
                "
                @click="daysRange = d"
              >
                {{ d }} {{ $t('common.daysUnit') }}
              </button>
            </div>
          </div>

          <AnalyticsTrends
            :days="daysRange"
            @loaded="(sum) => (periodLoginTotal = sum)"
          />
        </section>

        <!-- Right Column: Quick Access + Recent Notices -->
        <div class="flex flex-col gap-4">
          <section class="rounded-lg border border-border bg-card p-5">
            <div class="mb-3.5 flex items-center justify-between">
              <h2 class="text-base font-medium tracking-tight text-foreground">
                {{ $t('dashboard.analytics.quickAccess') }}
              </h2>
              <button
                type="button"
                class="text-xs font-medium text-muted-foreground underline-offset-4 transition hover:text-primary hover:underline"
                @click="router.push('/workspace')"
              >
                {{ $t('dashboard.workspace.more') }}
              </button>
            </div>

            <div class="grid grid-cols-2 gap-2">
              <button
                v-for="link in quickLinks"
                :key="link.path"
                type="button"
                class="flex items-center gap-2.5 rounded-md border border-border bg-card px-3 py-2.5 text-left text-[13px] font-medium text-foreground transition-colors hover:border-primary/40 hover:bg-muted focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
                @click="router.push(link.path)"
              >
                <VbenIcon
                  :icon="link.icon"
                  class="h-4 w-4 shrink-0 text-muted-foreground"
                  fallback
                />
                <span class="truncate">{{ link.title }}</span>
              </button>
            </div>
          </section>

          <section
            class="flex flex-1 flex-col rounded-lg border border-border bg-card p-5"
          >
            <div class="mb-3 flex items-center justify-between">
              <h2 class="text-base font-medium tracking-tight text-foreground">
                {{ $t('dashboard.analytics.recentNotices') }}
              </h2>
              <button
                v-if="noticeMenuPath"
                type="button"
                class="text-xs font-medium text-muted-foreground underline-offset-4 transition hover:text-primary hover:underline"
                @click="router.push(noticeMenuPath)"
              >
                {{ $t('dashboard.workspace.viewAll') }}
              </button>
            </div>

            <div
              v-if="notices.length === 0"
              class="flex flex-1 items-center justify-center py-6 text-xs text-muted-foreground"
            >
              {{ $t('dashboard.workspace.noNotice') }}
            </div>

            <div v-else class="divide-y divide-border">
              <button
                v-for="notice in notices"
                :key="notice.id"
                type="button"
                :disabled="!noticeMenuPath"
                class="flex w-full items-center justify-between gap-3 py-2.5 text-left transition hover:text-primary disabled:cursor-default"
                @click="noticeMenuPath && router.push(noticeMenuPath)"
              >
                <span class="truncate text-[13px] font-medium text-foreground">
                  {{ notice.title }}
                </span>
                <span
                  class="shrink-0 text-xs tabular-nums text-muted-foreground"
                >
                  {{
                    notice.created_at
                      ? new Date(notice.created_at).toLocaleDateString(
                          preferences.app.locale || 'zh-CN',
                        )
                      : ''
                  }}
                </span>
              </button>
            </div>
          </section>
        </div>
      </div>
    </div>
  </Page>
</template>

<script lang="ts" setup>
import type { MenuRecordRaw } from '@vben/types';

import { computed, onMounted, ref, watch } from 'vue';

import { Page, VbenIcon } from '@vben/common-ui';
import { preferences } from '@vben/preferences';
import { useAccessStore } from '@vben/stores';
import { useNow } from '@vueuse/core';
import { Button } from 'tdesign-vue-next';

import {
  getDashboardLoginChartApi,
  getDashboardStatisticsApi,
} from '#/api/core/dashboard';
import { getQueueMessageReceiveListApi } from '#/api/core/message';
import { RefreshIcon } from '#/components/icons';
import { $t } from '#/locales';
import { sanitizeHtml } from '#/utils/sanitize';

import AnalyticsTrends from './analytics-trends.vue';
import { useOverviewSection } from './use-overview-section';

defineOptions({ name: 'DashboardAnalytics' });

const accessStore = useAccessStore();
const ranges = [7, 10, 30] as const;
const days = ref<(typeof ranges)[number]>(7);
const now = useNow({ interval: 60_000 });
const today = computed(() =>
  now.value.toLocaleDateString(preferences.app.locale, {
    month: 'long',
    day: 'numeric',
    weekday: 'short',
  }),
);
const number = computed(() => new Intl.NumberFormat(preferences.app.locale));
const metrics = [
  ['loginStats', 'loginCount', 'totalLoginCount'],
  ['userStats', 'userCount', 'totalUserCount'],
  ['operationStats', 'operationCount', 'totalOperationCount'],
  ['attachmentStats', 'attachmentCount', 'totalAttachmentCount'],
] as const;

const {
  data: stats,
  load: loadStats,
  status: statsStatus,
} = useOverviewSection(getDashboardStatisticsApi);
const {
  data: trend,
  load: loadTrend,
  status: trendStatus,
} = useOverviewSection((signal) =>
  getDashboardLoginChartApi(days.value, signal),
);
const {
  data: notices,
  load: loadNotices,
  status: noticeStatus,
} = useOverviewSection(async () => {
  const list = await getQueueMessageReceiveListApi({
    page: 1,
    pageSize: 3,
    orderType: 'desc',
    content_type: 'announcement',
    read_status: 'all',
  });
  return list.items ?? [];
});
const trendTotal = computed(() =>
  trend.value?.chartsData.reduce((sum, n) => sum + n, 0),
);
const busy = computed(() =>
  [statsStatus.value, trendStatus.value, noticeStatus.value].includes(
    'loading',
  ),
);

function refresh() {
  void loadStats();
  void loadTrend();
  void loadNotices();
}

watch(days, loadTrend);
watch(() => now.value.toDateString(), refresh);
onMounted(refresh);

function findMenu(
  menus: MenuRecordRaw[],
  matchPaths: string[],
  matchTitle: string,
): MenuRecordRaw | undefined {
  for (const menu of menus) {
    const path = String(menu.path || '');
    if (
      matchPaths.some((p) => path === p || path.endsWith(p)) ||
      menu.name === matchTitle
    ) {
      return menu;
    }
    if (menu.children?.length) {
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
      title: $t('dashboard.analytics.scheduledTasks'),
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
        icon: c.icon,
        path: m.path,
        title: c.title,
      };
    })
    .filter((item): item is NonNullable<typeof item> => item !== null);
});
</script>

<template>
  <Page auto-content-height>
    <article
      class="overview dg-workbench flex min-h-full flex-col text-card-foreground"
    >
      <div class="dg-workbench-panel">
        <header class="flex flex-wrap items-center justify-between gap-3">
          <span class="text-sm font-medium tabular-nums">{{ today }}</span>
          <div>
            <Button
              :loading="busy"
              size="small"
              variant="outline"
              @click="refresh"
            >
              <template #icon><RefreshIcon /></template>{{ $t('common.refresh') }}
            </Button>
          </div>
        </header>

        <section class="metrics" :aria-busy="statsStatus === 'loading'">
          <dl class="metric-list">
            <div
              v-for="[key, label, totalLabel] in metrics"
              :key="key"
              class="metric"
            >
              <dt>{{ $t(`dashboard.analytics.${label}`) }}</dt>
              <dd class="metric-value">
                {{ stats ? number.format(stats[key].new) : '—' }}
              </dd>
              <dd class="text-xs text-muted-foreground">
                {{ $t(`dashboard.analytics.${totalLabel}`) }} ·
                {{ stats ? number.format(stats[key].total) : '—' }}
              </dd>
            </div>
          </dl>
          <div v-if="statsStatus === 'error'" role="alert" class="section-state">
            {{ $t('dashboard.analytics.metricsFailed') }}
            <Button size="small" variant="outline" @click="loadStats">{{
              $t('common.retry')
            }}</Button>
          </div>
        </section>

      </div>

      <div class="overview-body flex-1">
        <section class="dg-workbench-panel flex min-w-0 flex-col">
          <header class="flex flex-wrap items-start justify-between gap-3">
            <div>
              <h2>{{ $t('dashboard.analytics.loginChart') }}</h2>
              <p
                v-if="trend && trend.xAxis.length && trendTotal !== undefined"
                class="mt-1 text-xs tabular-nums text-muted-foreground"
              >
                {{ trend.xAxis[0] }} – {{ trend.xAxis.at(-1) }} ·
                {{
                  $t('dashboard.analytics.periodTotal', [
                    number.format(trendTotal),
                  ])
                }}
              </p>
            </div>
            <div
              role="group"
              :aria-label="$t('dashboard.analytics.loginChart')"
              class="flex rounded-md bg-muted p-0.5"
            >
              <button
                v-for="d in ranges"
                :key="d"
                type="button"
                :aria-pressed="days === d"
                class="range"
                @click="days = d"
              >
                {{ d }} {{ $t('common.daysUnit') }}
              </button>
            </div>
          </header>
          <AnalyticsTrends v-if="trend && trend.xAxis.length" :data="trend" />
          <div v-else class="trend-state section-state" aria-live="polite">
            <template v-if="trendStatus === 'error'"
              >{{ $t('dashboard.analytics.trendFailed') }}
              <Button size="small" variant="outline" @click="loadTrend">{{
                $t('common.retry')
              }}</Button></template
            >
            <template v-else>{{
              $t(
                trendStatus === 'loading'
                  ? 'common.loading'
                  : 'dashboard.analytics.noTrend',
              )
            }}</template>
          </div>
        </section>

        <aside class="dg-workbench-panel overview-rail">
          <section>
            <header class="flex flex-wrap items-baseline justify-between gap-2">
              <h2>{{ $t('dashboard.analytics.recentNotices') }}</h2>
              <RouterLink class="quiet-link" to="/dashboard/message">{{
                $t('page.dashboard.message')
              }}</RouterLink>
            </header>
            <div
              v-if="noticeStatus === 'error'"
              class="section-state"
              role="alert"
            >
              {{ $t('dashboard.analytics.noticesFailed') }}
              <Button size="small" variant="outline" @click="loadNotices">{{
                $t('common.retry')
              }}</Button>
            </div>
            <p
              v-else-if="!notices?.length"
              class="py-4 text-sm text-muted-foreground"
              role="status"
            >
              {{
                $t(
                  noticeStatus === 'loading'
                    ? 'common.loading'
                    : 'dashboard.workspace.noNotice',
                )
              }}
            </p>
            <details v-for="notice in notices" :key="notice.id" class="notice">
              <summary>{{ notice.title }}</summary>
              <div
                class="notice-content"
                v-html="sanitizeHtml(notice.content)"
              />
            </details>
          </section>
          <section v-if="quickLinks.length" class="mt-6">
            <header class="flex items-baseline justify-between gap-2">
              <h2>{{ $t('dashboard.analytics.quickAccess') }}</h2>
              <RouterLink class="quiet-link" to="/workspace">{{
                $t('dashboard.workspace.more')
              }}</RouterLink>
            </header>
            <div class="mt-2 grid grid-cols-2 gap-x-3">
              <RouterLink
                v-for="link in quickLinks"
                :key="link.path"
                :to="link.path"
                class="quick-link"
                ><VbenIcon
                  :icon="link.icon"
                  class="h-4 w-4 shrink-0 text-muted-foreground"
                />{{ link.title }}</RouterLink
              >
            </div>
          </section>
        </aside>
      </div>
    </article>
  </Page>
</template>

<style scoped>
.overview {
  container-type: inline-size;
}
.overview h2 {
  font-size: 1rem;
  font-weight: 600;
}
.metrics {
  margin-block-start: 12px;
  padding-block-start: 16px;
  border-block-start: 1px solid hsl(var(--border));
}
.metric-list {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
}
.metric + .metric {
  padding-inline-start: clamp(0.85rem, 2vw, 2rem);
  border-inline-start: 1px solid hsl(var(--border));
}
.metric-value {
  font-size: clamp(1.65rem, 3.6cqi, 2.5rem);
  font-weight: 600;
  letter-spacing: -0.035em;
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
}
.overview-body {
  display: grid;
  grid-template-columns: minmax(0, 2fr) minmax(0, 1fr);
  gap: 16px;
}
.overview-rail {
  min-width: 0;

}
.range {
  border-radius: 0.25rem;
  padding: 0.3rem 0.6rem;
  font-size: 0.8125rem;
  color: hsl(var(--muted-foreground));
}
.range[aria-pressed='true'] {
  background: hsl(var(--card));
  color: hsl(var(--primary));
  font-weight: 600;
}
.quiet-link {
  color: hsl(var(--muted-foreground));
  font-size: 0.8125rem;
}
.quick-link {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  padding-block: 0.4rem;
  overflow-wrap: anywhere;
}
.notice {
  border-bottom: 1px solid hsl(var(--border));
}
.notice summary {
  padding-block: 0.75rem;
  cursor: pointer;
  overflow-wrap: anywhere;
}
.notice summary::marker {
  color: hsl(var(--muted-foreground));
}
.notice-content {
  padding-block-end: 1rem;
  overflow: auto;
  overflow-wrap: anywhere;
}
.notice-content :deep(img) {
  max-width: 100%;
  height: auto;
}
.overview :is(a, summary):hover {
  color: hsl(var(--primary));
}
.overview :is(a, button, summary):focus-visible {
  outline: 2px solid hsl(var(--primary));
  outline-offset: 2px;
}
.section-state {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 0.75rem;
  padding-block: 0.75rem;
  color: hsl(var(--muted-foreground));
}
.trend-state {
  min-height: 260px;
  justify-content: center;
}
@container (max-width: 680px) {
  .overview-body {
    grid-template-columns: 1fr;
  }

}
@container (max-width: 520px) {
  .metric-list {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    row-gap: 1rem;
  }
  .metric:nth-child(odd) {
    padding-inline-start: 0;
    border: 0;
  }
}
</style>

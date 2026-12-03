<script lang="ts" setup>
import type { MessageApi } from '#/api/core/message';
import type { NoticeApi } from '#/api/system/notice';

import { computed, onMounted, ref } from 'vue';
import { useRouter } from 'vue-router';

import { Page, VbenIcon } from '@vben/common-ui';
import { $t } from '@vben/locales';
import { preferences } from '@vben/preferences';
import { useAccessStore, useUserStore } from '@vben/stores';

import {
  getQueueMessageReceiveListApi,
  updateQueueMessageReadStatusApi,
} from '#/api/core/message';
import { getNoticeList } from '#/api/system/common';
import { logger } from '#/utils/logger';

import { Button } from 'tdesign-vue-next';

defineOptions({ name: 'DashboardWorkspace' });

const userStore = useUserStore();
const accessStore = useAccessStore();
const router = useRouter();

const loading = ref({
  messages: false,
  notices: false,
});

const unreadMessages = ref<MessageApi.QueueMessageItem[]>([]);
const unreadCount = ref(0);
const noticeList = ref<NoticeApi.ListItem[]>([]);

function stripHtml(raw?: string): string {
  if (!raw) return '';
  return raw
    .replaceAll(/<[^>]*>/g, ' ')
    .replaceAll('&nbsp;', ' ')
    .replaceAll('&amp;', '&')
    .replaceAll('&lt;', '<')
    .replaceAll('&gt;', '>')
    .replaceAll(/\s+/g, ' ')
    .trim();
}

const quickNavCandidates = computed(() => [
  {
    description: $t('dashboard.workspace.navDescUser'),
    icon: 'lucide:users',
    matchPaths: ['/system/user', '/user'],
    matchTitle: '用户管理',
    title: $t('system.user.title'),
  },
  {
    description: $t('dashboard.workspace.navDescRole'),
    icon: 'lucide:shield',
    matchPaths: ['/system/role', '/role'],
    matchTitle: '角色管理',
    title: $t('system.role.title'),
  },
  {
    description: $t('dashboard.workspace.navDescDept'),
    icon: 'lucide:building',
    matchPaths: ['/system/dept', '/dept'],
    matchTitle: '部门管理',
    title: $t('system.dept.title'),
  },
  {
    description: $t('dashboard.workspace.navDescMenu'),
    icon: 'lucide:menu',
    matchPaths: ['/system/menu', '/menu'],
    matchTitle: '菜单管理',
    title: $t('system.menu.manageTitle'),
  },
  {
    description: $t('dashboard.workspace.navDescDict'),
    icon: 'lucide:book-open',
    matchPaths: ['/system/dict', '/dict'],
    matchTitle: '数据字典',
    title: $t('system.dict.title'),
  },
  {
    description: $t('dashboard.workspace.navDescNotice'),
    icon: 'lucide:bell',
    matchPaths: ['/system/notice', '/notice'],
    matchTitle: '系统公告',
    title: $t('system.notice.manageTitle'),
  },
  {
    description: $t('dashboard.workspace.navDescConfig'),
    icon: 'lucide:settings',
    matchPaths: ['/system/config', '/config'],
    matchTitle: '配置',
    title: $t('system.config.title'),
  },
  {
    description: $t('dashboard.workspace.navDescLogs'),
    icon: 'lucide:file-text',
    matchPaths: ['/system/logs/loginLog', '/logs/loginLog', '/loginLog'],
    matchTitle: '登录日志',
    title: $t('system.logs.title'),
  },
]);

function findMenu(
  menus: any[],
  matchPaths: string[],
  matchTitle: string,
): any | undefined {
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

const quickNavItems = computed(() => {
  return quickNavCandidates.value
    .map((candidate) => {
      const menu = findMenu(
        accessStore.accessMenus,
        candidate.matchPaths,
        candidate.matchTitle,
      );
      if (menu) {
        return {
          ...candidate,
          title: menu.name || candidate.title,
          description: candidate.description,
          path: menu.path,
          icon: menu.icon || candidate.icon,
        };
      }
      return null;
    })
    .filter((item): item is NonNullable<typeof item> => item !== null);
});

const noticePath = computed(() => {
  const menu = findMenu(
    accessStore.accessMenus,
    ['/system/notice', '/notice'],
    '系统公告',
  );
  return menu?.path;
});

async function fetchUnreadMessages() {
  loading.value.messages = true;
  try {
    const res = await getQueueMessageReceiveListApi({
      page: 1,
      pageSize: 5,
      read_status: '1',
    });
    unreadMessages.value = res.items || [];
    unreadCount.value = res.total || 0;
  } catch (error) {
    logger.error('Failed to fetch unread messages', error);
  } finally {
    loading.value.messages = false;
  }
}

async function fetchNoticeList() {
  loading.value.notices = true;
  try {
    const res = await getNoticeList({
      page: 1,
      pageSize: 5,
    });
    noticeList.value = res.items || [];
  } catch (error) {
    logger.error('Failed to fetch notice list', error);
  } finally {
    loading.value.notices = false;
  }
}

async function markAsRead(msg: MessageApi.QueueMessageItem) {
  try {
    await updateQueueMessageReadStatusApi({ ids: [msg.id] });
    await fetchUnreadMessages();
  } catch (error) {
    logger.error('Failed to mark message as read', error);
  }
}

function goToMessageCenter() {
  router.push('/dashboard/message');
}

function navigateTo(path: string) {
  router.push(path);
}

function formatTime(time: string) {
  if (!time) return '';
  const date = new Date(time);
  const now = new Date();
  const diff = now.getTime() - date.getTime();
  const minutes = Math.floor(diff / 60000);
  const hours = Math.floor(diff / 3600000);
  const days = Math.floor(diff / 86400000);

  if (minutes < 1) return $t('common.timeJustNow');
  if (minutes < 60) return $t('common.timeMinutesAgo', [minutes]);
  if (hours < 24) return $t('common.timeHoursAgo', [hours]);
  if (days < 30) return $t('common.timeDaysAgo', [days]);
  return date.toLocaleDateString(preferences.app.locale || 'zh-CN');
}

onMounted(() => {
  void fetchUnreadMessages();
  void fetchNoticeList();
});
</script>

<template>
  <Page auto-content-height>
    <div
      class="workspace-sheet dg-workbench flex min-h-full flex-col"
    >
      <header class="workspace-identity dg-workbench-panel">
        <VbenIcon
          icon="lucide:circle-user-round"
          class="h-8 w-8 shrink-0 text-primary"
        />
        <div class="min-w-0 flex-1">
          <h1 class="break-words text-base font-semibold">
            {{ userStore.userInfo?.realName || userStore.userInfo?.username }}
          </h1>
          <div
            class="mt-1 flex flex-wrap gap-x-3 text-xs text-muted-foreground"
          >
            <span>{{ userStore.userInfo?.username }}</span>
            <span v-if="userStore.userInfo?.roles?.length"
              >{{ $t('system.user.role') }} ·
              {{ userStore.userInfo.roles.join(', ') }}</span
            >
            <span v-if="userStore.userInfo?.email" class="break-all">{{
              userStore.userInfo.email
            }}</span>
          </div>
        </div>
        <Button
          theme="default"
          variant="outline"
          @click="navigateTo('/dashboard/profile')"
          >{{ $t('dashboard.workspace.editProfile') }}</Button
        >
      </header>
      <!-- Quick Nav -->
      <section class="dg-workbench-panel">
        <h2 class="mb-4 text-base font-medium tracking-tight text-foreground">
          {{ $t('dashboard.workspace.quickNav') }}
        </h2>
        <div
          v-if="quickNavItems.length === 0"
          class="py-8 text-center text-sm text-muted-foreground"
        >
          {{ $t('dashboard.workspace.noQuickNav') }}
        </div>
        <div v-else class="quick-directory">
          <button
            v-for="item in quickNavItems"
            :key="item.path"
            type="button"
            class="quick-entry group rounded-md border border-border p-4 text-left transition-colors hover:bg-muted focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
            @click="navigateTo(item.path)"
          >
            <div
              class="row-span-2 flex h-9 w-9 items-center justify-center rounded-md bg-primary/10 text-primary transition-colors group-hover:bg-primary/10 group-hover:text-primary"
            >
              <VbenIcon :icon="item.icon" class="h-4 w-4" fallback />
            </div>
            <div class="text-sm font-medium text-foreground">
              {{ item.title }}
            </div>
            <div
              class="col-start-2 text-xs leading-relaxed text-muted-foreground"
            >
              {{ item.description }}
            </div>
          </button>
        </div>
      </section>

      <div class="workspace-feeds">
        <!-- Unread Messages -->
        <section class="dg-workbench-panel">
          <div class="mb-3 flex items-center justify-between">
            <div class="flex items-center gap-2">
              <h2 class="text-base font-medium tracking-tight text-foreground">
                {{ $t('dashboard.workspace.myMessages') }}
              </h2>
              <span
                v-if="unreadCount > 0"
                class="rounded-sm bg-primary/10 px-2 py-0.5 text-xs font-medium tabular-nums text-primary"
              >
                {{ unreadCount }} {{ $t('dashboard.workspace.unreadCount') }}
              </span>
            </div>
            <Button
              size="small"
              theme="default"
              variant="text"
              @click="goToMessageCenter"
            >
              {{ $t('dashboard.workspace.viewAll') }}
            </Button>
          </div>

          <div
            v-if="loading.messages"
            class="flex items-center gap-2 py-5 text-sm text-muted-foreground"
          >
            {{ $t('common.loading') }}
          </div>

          <div
            v-else-if="unreadMessages.length === 0"
            class="flex items-center gap-2 py-5 text-sm text-muted-foreground"
          >
            <VbenIcon icon="lucide:inbox" class="h-4 w-4" />
            {{ $t('dashboard.workspace.noUnreadMessages') }}
          </div>

          <div v-else class="divide-y divide-border">
            <div
              v-for="msg in unreadMessages"
              :key="msg.id"
              class="-mx-2 flex items-start gap-3 rounded-md px-2 py-3 transition-colors hover:bg-muted/50"
            >
              <span
                class="mt-2 h-1.5 w-1.5 shrink-0 rounded-full bg-foreground"
              ></span>
              <div class="min-w-0 flex-1">
                <div class="flex items-center justify-between gap-2">
                  <h3 class="truncate text-sm font-medium text-foreground">
                    {{ msg.title }}
                  </h3>
                  <span
                    class="shrink-0 text-xs tabular-nums text-muted-foreground"
                  >
                    {{ formatTime(msg.created_at) }}
                  </span>
                </div>
                <p class="mt-1 line-clamp-2 text-xs text-muted-foreground">
                  {{ stripHtml(msg.content) }}
                </p>
              </div>
              <Button
                size="small"
                theme="default"
                variant="outline"
                class="shrink-0"
                @click.stop="markAsRead(msg)"
              >
                {{ $t('dashboard.workspace.markAsRead') }}
              </Button>
            </div>
          </div>
        </section>
        <!-- System Notices -->
        <section class="dg-workbench-panel">
          <div class="mb-3 flex items-center justify-between">
            <h2 class="text-base font-medium tracking-tight text-foreground">
              {{ $t('dashboard.workspace.systemNotice') }}
            </h2>
            <Button
              v-if="noticePath"
              size="small"
              theme="default"
              variant="text"
              @click="navigateTo(noticePath)"
            >
              {{ $t('dashboard.workspace.more') }}
            </Button>
          </div>

          <div
            v-if="loading.notices"
            class="flex items-center gap-2 py-5 text-sm text-muted-foreground"
          >
            {{ $t('common.loading') }}
          </div>

          <div
            v-else-if="noticeList.length === 0"
            class="flex items-center gap-2 py-5 text-sm text-muted-foreground"
          >
            {{ $t('dashboard.workspace.noNotice') }}
          </div>

          <div v-else class="divide-y divide-border">
            <button
              v-for="notice in noticeList"
              :key="notice.id"
              type="button"
              :disabled="!noticePath"
              class="-mx-2 flex w-full items-center justify-between gap-3 rounded-md px-2 py-3 text-left transition-colors hover:bg-muted/50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary disabled:cursor-default disabled:hover:bg-transparent"
              @click="noticePath && navigateTo(noticePath)"
            >
              <div class="flex min-w-0 items-center gap-2">
                <span
                  class="shrink-0 rounded-sm bg-primary/10 px-2 py-0.5 text-xs font-medium text-primary"
                >
                  {{ $t('dashboard.workspace.announcement') }}
                </span>
                <span class="truncate text-sm font-medium text-foreground">
                  {{ notice.title }}
                </span>
              </div>
              <span class="shrink-0 text-xs tabular-nums text-muted-foreground">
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
  </Page>
</template>

<style scoped>
.workspace-sheet {
  container-type: inline-size;
}
.workspace-identity {
  display: flex;
  align-items: center;
  gap: 14px;

}
.quick-directory {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 10px;
}
.quick-entry {
  display: grid;
  grid-template-columns: auto minmax(0, 1fr);
  align-content: start;
  gap: 3px 12px;
}
.workspace-feeds {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 16px;
}
@container (max-width: 960px) {
  .quick-directory {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
@container (max-width: 600px) {
  .quick-directory,
  .workspace-feeds {
    grid-template-columns: 1fr;
  }

}
</style>

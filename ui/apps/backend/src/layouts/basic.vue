<script lang="ts" setup>
import type { MessageApi } from '#/api/core/message';
import type { NotificationItem } from '@vben/layouts';

import { computed, onMounted, onUnmounted, ref, watch } from 'vue';
import { useRouter } from 'vue-router';

import { AuthenticationLoginExpiredModal } from '@vben/common-ui';
import { useWatermark } from '@vben/hooks';
import {
  BasicLayout,
  LockScreen,
  Notification,
  UserDropdown,
} from '@vben/layouts';
import { preferences } from '@vben/preferences';
import { useAccessStore, useUserStore } from '@vben/stores';

import { dialog, message } from '#/adapter/tdesign';
import {
  deleteQueueMessageApi,
  getQueueMessageReceiveListApi,
  updateQueueMessageReadStatusApi,
} from '#/api/core/message';
import { clearAllCache } from '#/api/system/monitor';
import { useRealtimeNotifications } from '#/composables/pusher';
import { $t } from '#/locales';
import { useAuthStore } from '#/store';
import { logger } from '#/utils/logger';
import { sanitizeHtml } from '#/utils/sanitize';
import LoginForm from '#/views/_core/authentication/login.vue';

import { Drawer } from 'tdesign-vue-next';

const router = useRouter();

const {
  start: startRealtime,
  stop: stopRealtime,
  latestNotification,
} = useRealtimeNotifications();

const notifications = ref<NotificationItem[]>([]);
const rawMessages = ref<MessageApi.QueueMessageItem[]>([]);

const detailVisible = ref(false);
const detailData = ref<MessageApi.QueueMessageItem | null>(null);

let pollTimer: ReturnType<typeof setInterval> | null = null;
const userStore = useUserStore();
const authStore = useAuthStore();
const accessStore = useAccessStore();
const { destroyWatermark, updateWatermark } = useWatermark();

const showDot = computed(() =>
  notifications.value.some((item) => !item.isRead),
);

function formatRelativeTime(time: string): string {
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

async function fetchMessages() {
  try {
    const res = await getQueueMessageReceiveListApi({
      page: 1,
      pageSize: 10,
      read_status: '1',
    });
    const items = res?.items ?? [];
    rawMessages.value = items;
    notifications.value = items.map((item) => ({
      id: item.id,
      avatar: item.send_user?.avatar || preferences.app.defaultAvatar,
      date: formatRelativeTime(item.created_at),
      isRead: item.read_status === 2,
      message: item.content
        ? item.content.replace(/<[^>]*>/g, '').substring(0, 50)
        : '',
      title: item.title,
    }));
  } catch (error) {
    logger.error('Failed to fetch notifications', error);
  }
}

async function handleViewDetail(item: NotificationItem) {
  const msg = rawMessages.value.find((m) => m.id === item.id);

  if (msg) {
    detailData.value = msg;
    detailVisible.value = true;
    try {
      await updateQueueMessageReadStatusApi({ ids: [item.id as number] });
      await fetchMessages();
    } catch (error) {
      logger.error('Failed to mark message as read', error);
    }
  }
}

async function markRead(id: number | string) {
  try {
    await updateQueueMessageReadStatusApi({ ids: [id as number] });
    await fetchMessages();
  } catch (error) {
    logger.error('Failed to mark message as read', error);
  }
}

async function remove(id: number | string) {
  try {
    await deleteQueueMessageApi({ ids: [id as number] });
    message.success($t('common.deleteSuccess'));
    await fetchMessages();
  } catch (error) {
    logger.error('Failed to delete message', error);
  }
}

async function handleMakeAll() {
  const unreadIds = notifications.value
    .filter((item) => !item.isRead)
    .map((item) => item.id as number);
  if (unreadIds.length === 0) return;
  try {
    await updateQueueMessageReadStatusApi({ ids: unreadIds });
    await fetchMessages();
  } catch (error) {
    logger.error('Failed to mark all as read', error);
  }
}

async function handleNoticeClear() {
  const ids = notifications.value.map((item) => item.id as number);
  if (ids.length === 0) return;
  try {
    await updateQueueMessageReadStatusApi({ ids });
    message.success($t('common.operationSuccess'));
    await fetchMessages();
  } catch (error) {
    logger.error('Failed to mark all as read', error);
  }
}

function handleViewAll() {
  router.push('/dashboard/message');
}

function startPolling() {
  pollTimer = setInterval(() => {
    void fetchMessages();
  }, 60000);
}

function stopPolling() {
  if (pollTimer) {
    clearInterval(pollTimer);
    pollTimer = null;
  }
}

onMounted(() => {
  void fetchMessages();
  startPolling();
  try {
    startRealtime();
  } catch (error) {
    logger.error('Failed to start realtime notifications', error);
  }
});

onUnmounted(() => {
  stopPolling();
  stopRealtime();
});

watch(latestNotification, (notification) => {
  if (notification) {
    void fetchMessages();
  }
});

const menus = computed(() => [
  {
    handler: () => {
      router.push('/dashboard/profile');
    },
    icon: 'lucide:user',
    text: $t('page.auth.profile'),
  },
]);

const avatar = computed(() => {
  return userStore.userInfo?.avatar || preferences.app.defaultAvatar;
});

async function handleLogout() {
  await authStore.logout(false);
}

function handleClearAllCache() {
  const dialogInstance = dialog.confirm({
    body: $t('common.confirmClearAllCache'),
    header: $t('common.prompt'),
    theme: 'danger',
    onClose: () => dialogInstance.hide(),
    onConfirm: async () => {
      try {
        await clearAllCache();
        message.success($t('common.clearCacheSuccess2'));
      } catch {
        message.error($t('common.clearCacheFailed2'));
      } finally {
        dialogInstance.hide();
      }
    },
  });
}

watch(
  () => ({
    enable: preferences.app.watermark,
    content: preferences.app.watermarkContent,
  }),
  async ({ enable, content }) => {
    if (enable) {
      await updateWatermark({
        content:
          content ||
          `${userStore.userInfo?.username} - ${userStore.userInfo?.realName}\n${new Date().toLocaleDateString(preferences.app.locale)}`,
      });
    } else {
      destroyWatermark();
    }
  },
  {
    immediate: true,
  },
);
</script>

<template>
  <BasicLayout @clear-preferences-and-logout="handleLogout">
    <template #user-dropdown>
      <UserDropdown
        :avatar
        :menus
        :text="userStore.userInfo?.realName"
        :description="userStore.userInfo?.email ?? ''"
        @logout="handleLogout"
        @clearAllCache="handleClearAllCache"
      />
    </template>
    <template #notification>
      <Notification
        :dot="showDot"
        :notifications="notifications"
        @clear="handleNoticeClear"
        @read="(item) => item.id && markRead(item.id)"
        @remove="(item) => item.id && remove(item.id)"
        @make-all="handleMakeAll"
        @view-all="handleViewAll"
        @click="handleViewDetail"
      />
    </template>
    <template #extra>
      <AuthenticationLoginExpiredModal
        v-model:open="accessStore.loginExpired"
        :avatar
      >
        <LoginForm />
      </AuthenticationLoginExpiredModal>
    </template>
    <template #lock-screen>
      <LockScreen :avatar @to-login="handleLogout" />
    </template>
  </BasicLayout>

  <!-- 消息详情抽屉 -->
  <Drawer
    v-model:visible="detailVisible"
    :close-btn="true"
    :header="detailData?.title || ''"
    size="640px"
    :footer="false"
    destroy-on-close
  >
    <div class="flex flex-col gap-4 py-2">
      <div class="flex justify-between border-b border-border pb-2 text-sm text-muted-foreground">
        <span>{{ detailData?.send_user?.nickname || '' }}</span>
        <span>{{ detailData?.created_at || '' }}</span>
      </div>
      <div
        class="min-h-[200px] rounded-md border border-border bg-muted/40 p-4 text-sm leading-relaxed text-foreground"
        v-html="sanitizeHtml(detailData?.content || '')"
      ></div>
    </div>
  </Drawer>
</template>

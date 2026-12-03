<script lang="ts" setup>
import { rowSelectionColumn } from '#/components/crud/row-selection';
import CrudTableFrame from '#/components/crud/crud-table-frame.vue';

import CrudFilterActions from '#/components/crud/crud-filter-actions.vue';

import CrudTopScrollbar from '#/components/crud/crud-top-scrollbar.vue';

import type { AppApi } from '#/api/system/app';
import type { MonitorApi } from '#/api/system/monitor';

import { computed, onMounted, ref } from 'vue';

import { Page } from '@vben/common-ui';
import { $t } from '@vben/locales';

import { message } from '#/adapter/tdesign';
import { getAppPageList } from '#/api/system/app';
import { getOnlineUserPageList, kickUser } from '#/api/system/monitor';
import { logger } from '#/utils/logger';
import { formatQueueMonitorTime } from '#/utils/queue-monitor-time';

import {
} from '#/components/icons';
import {
  Button,
  Form,
  FormItem,
  Input,
  Popconfirm,
  Select,
  Table,
} from 'tdesign-vue-next';

defineOptions({ name: 'SystemOnlineUser' });

const loading = ref(false);
const kickingKey = ref<string | null>(null);
const tableData = ref<MonitorApi.OnlineUserItem[]>([]);
const sessionRows = computed(() => tableData.value.map(row => ({
  ...row,
  sessionKey: `${row.id}-${row.app_id ?? ''}`,
})));
const searchForm = ref({
  username: '',
  app_id: undefined as number | undefined,
});

const appOptions = ref<{ label: string; value: number }[]>([]);
const appMap = ref<Record<string | number, string>>({});

const lastUpdated = ref('');

const pagination = ref({
  current: 1,
  pageSize: 20,
  total: 0,
  pageSizeOptions: [],
  showJumper: false,
  showPageSize: false,
});

const columns = computed(() => [
  { colKey: 'username', title: $t('system.user.username'), width: 180 },
  { colKey: 'nickname', title: $t('system.user.nickname'), width: 180 },
  { colKey: 'app_id', title: $t('system.monitor.onlineUser.app'), width: 140 },
  { colKey: 'login_ip', title: $t('system.monitor.onlineUser.loginIp'), width: 180 },
  { colKey: 'login_time', title: $t('system.monitor.onlineUser.loginTime'), width: 180 },
  { colKey: 'action', title: $t('common.action'), width: 120, align: 'center' as const },
]);

async function fetchAppList() {
  try {
    const response = await getAppPageList({ page: 1, pageSize: 1000 });
    const apps = response.items || [];
    appOptions.value = apps.map((app: AppApi.ListItem) => ({
      label: app.app_name || app.app_id || String(app.id),
      value: app.id,
    }));
    appMap.value = apps.reduce(
      (map: Record<string | number, string>, app: AppApi.ListItem) => {
        map[app.id] = app.app_name || app.app_id || String(app.id);
        return map;
      },
      {},
    );
  } catch (error) {
    logger.error(error);
  }
}

async function fetchOnlineUsers() {
  loading.value = true;
  try {
    const params: MonitorApi.OnlineUserQuery = {
      page: pagination.value.current,
      page_size: pagination.value.pageSize,
    };
    if (searchForm.value.username) {
      params.username = searchForm.value.username;
    }
    if (searchForm.value.app_id !== undefined) {
      params.app_id = searchForm.value.app_id;
    }
    const response = await getOnlineUserPageList(params);
    tableData.value = response.items || [];
    pagination.value.total = Number(
      response.pageInfo?.total || response.total || 0,
    );
    lastUpdated.value = new Date().toLocaleTimeString();
  } catch (error) {
    logger.error(error);
    message.error($t('common.onlineUserFetchFailed'));
  } finally {
    loading.value = false;
  }
}

async function handleKick(row: MonitorApi.OnlineUserItem) {
  const rowKey = `${row.id}-${row.app_id ?? ''}`;
  kickingKey.value = rowKey;
  try {
    await kickUser({ id: row.id, app_id: row.app_id });
    message.success($t('common.forceLogoutSuccess'));
    await fetchOnlineUsers();
  } catch (error) {
    logger.error(error);
    message.error($t('common.forceLogoutFailed'));
  } finally {
    kickingKey.value = null;
  }
}

function handleSearch() {
  pagination.value.current = 1;
  void fetchOnlineUsers();
}

function handleReset() {
  searchForm.value = { username: '', app_id: undefined };
  pagination.value.current = 1;
  void fetchOnlineUsers();
}

function handlePageChange(pageInfo: { current: number; pageSize: number }) {
  pagination.value.current = pageInfo.current;
  pagination.value.pageSize = pageInfo.pageSize;
  void fetchOnlineUsers();
}



onMounted(() => {
  void fetchAppList();
  void fetchOnlineUsers();
});


</script>

<template>
  <Page auto-content-height>
    <div class="dg-crud-sheet dg-list-page h-full">
      <div class="dg-crud-filter">
        <Form :colon="false" :data="searchForm" label-width="88px" layout="inline">
          <div class="grid w-full grid-cols-1 gap-x-5 gap-y-3 sm:grid-cols-2 xl:grid-cols-4">
            <FormItem :label="$t('system.user.username')" name="username">
              <Input
                v-model="searchForm.username"
                :placeholder="$t('ui.placeholder.inputField', [$t('system.user.username')])"
                clearable
                @enter="handleSearch"
              />
            </FormItem>
            <FormItem :label="$t('system.monitor.onlineUser.app')" name="app_id">
              <Select
                v-model="searchForm.app_id"
                :options="appOptions"
                :placeholder="$t('ui.placeholder.selectField', [$t('system.monitor.onlineUser.app')])"
                clearable
                class="w-full"
              />
            </FormItem>
            <CrudFilterActions>
              <Button theme="default" @click="handleReset">
                {{ $t('common.reset') }}
              </Button>
              <Button theme="primary" @click="handleSearch">
                {{ $t('common.search') }}
              </Button>
            </CrudFilterActions>
          </div>
        </Form>
      </div>

      <div class="dg-crud-body">
        <div class="mb-3 flex items-center justify-between gap-2">
          <span v-if="lastUpdated" class="text-xs text-muted-foreground">
            {{ $t('common.lastUpdatedAt', [lastUpdated]) }}
          </span>
          <span v-else />
        </div>

        <div class="min-h-0 flex-1 overflow-auto">
          <CrudTableFrame :columns="columns" @refresh="fetchOnlineUsers" v-slot="{ columns: visibleTableColumns }">
            <Table
              :columns="[rowSelectionColumn, ...visibleTableColumns]"
              :data="sessionRows"
              :loading="loading"
              :pagination="pagination"
              row-key="sessionKey"
              hover
              stripe
              @page-change="handlePageChange"
            >
              <template #app_id="{ row }">
                {{ row.app_id ? (appMap[row.app_id] || row.app_id) : '-' }}
              </template>
              <template #login_time="{ row }">
                {{ formatQueueMonitorTime(row.login_time) || '-' }}
              </template>
              <template #action="{ row }">
                <Popconfirm
                  :content="$t('system.monitor.onlineUser.confirmForceLogout', [row.username || row.nickname || row.id])"
                  theme="danger"
                  @confirm="handleKick(row)"
                >
                  <Button
                    :loading="kickingKey === `${row.id}-${row.app_id ?? ''}`"
                    size="small"
                    theme="danger"
                    variant="text"
                  >
                    {{ $t('system.monitor.onlineUser.forceLogout') }}
                  </Button>
                </Popconfirm>
              </template>
              <template #topContent><CrudTopScrollbar /></template>
            </Table>
          </CrudTableFrame>
        </div>
      </div>
    </div>
  </Page>
</template>

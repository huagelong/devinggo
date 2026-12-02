<script setup lang="ts">
import type { MessageApi } from '#/api/core/message';
import type { PrimaryTableCol, RadioValue } from 'tdesign-vue-next';

import { onMounted, onUnmounted, reactive, ref, watch } from 'vue';

import { Page } from '@vben/common-ui';

import { $t } from '#/locales';
import {
  Button,
  DateRangePicker,
  DialogPlugin,
  Drawer,
  Input,
  MessagePlugin,
  RadioButton,
  RadioGroup,
  Table,
  Tooltip,
} from 'tdesign-vue-next';
import { DeleteIcon, RefreshIcon, SearchIcon } from '#/components/icons';

import {
  deleteQueueMessageApi,
  getDataDictListApi,
  getQueueMessageReceiveListApi,
  updateQueueMessageReadStatusApi,
} from '#/api/core/message';
import { useRealtimeNotifications } from '#/composables/pusher';
import { logger } from '#/utils/logger';
import { sanitizeHtml } from '#/utils/sanitize';

const {
  start: startRealtime,
  stop: stopRealtime,
  latestNotification,
} = useRealtimeNotifications();

const currentType = ref('all');
const dictOptions = ref<MessageApi.DataDictItem[]>([]);

const searchForm = reactive({
  title: '',
  created_at: [] as string[],
  read_status: 'all',
});

const pagination = reactive({
  current: 1,
  pageSize: 10,
  total: 0,
});

const tableData = ref<MessageApi.QueueMessageItem[]>([]);
const tableLoading = ref(false);
const selectedRowKeys = ref<number[]>([]);

const columns: PrimaryTableCol[] = [
  { colKey: 'row-select', type: 'multiple' as const, width: 50 },
  { title: $t('dashboard.message.sender'), colKey: 'send_user.nickname', width: 120 },
  {
    title: $t('dashboard.message.msgTitle'),
    colKey: 'title',
    ellipsis: true,
    cell: (h: any, params: any) => {
      const row = params.row as MessageApi.QueueMessageItem;
      const isUnread = row.read_status === 1 || (row as any).read_status_int === 1;
      return h('div', { class: 'flex items-center gap-2' }, [
        isUnread
          ? h('span', { class: 'inline-block w-2 h-2 rounded-full bg-destructive shrink-0' })
          : h('span', { class: 'w-2 h-2 shrink-0' }),
        h('span', { class: isUnread ? 'font-semibold' : '' }, row.title),
      ]);
    },
  },
  { title: $t('dashboard.message.msgType'), colKey: 'content_type', width: 100 },
  { title: $t('dashboard.message.sendTime'), colKey: 'created_at', width: 180 },
  { title: $t('common.action'), colKey: 'action', width: 140, align: 'center' },
];

const loadDict = async () => {
  try {
    const res = await getDataDictListApi({ code: 'queue_msg_type' });
    dictOptions.value = Array.isArray(res) ? res : [];
  } catch (error) {
    logger.error(error);
  }
};

const getTypeName = (val: string) => {
  const item = dictOptions.value.find((i) => i.key === val);
  return item ? item.title || item.key : val;
};

const fetchData = async () => {
  tableLoading.value = true;
  try {
    const params: MessageApi.QueueMessageQuery = {
      page: pagination.current,
      pageSize: pagination.pageSize,
      title: searchForm.title,
      read_status: searchForm.read_status,
      content_type: currentType.value,
    };
    if (
      searchForm.created_at &&
      searchForm.created_at.length === 2 &&
      searchForm.created_at[0]
    ) {
      params.created_at = searchForm.created_at;
    }
    const res = await getQueueMessageReceiveListApi(params);
    tableData.value = res?.items ?? [];
    pagination.total = res?.pageInfo?.total ?? 0;
  } catch (error) {
    logger.error($t('dashboard.message.loadFailed'), error);
  } finally {
    tableLoading.value = false;
  }
};

const onPageChange = (pageInfo: { current: number; pageSize: number }) => {
  pagination.current = pageInfo.current;
  pagination.pageSize = pageInfo.pageSize;
  fetchData();
};

const onSearch = () => {
  pagination.current = 1;
  fetchData();
};

const onReset = () => {
  searchForm.title = '';
  searchForm.created_at = [];
  onSearch();
};

const onSelectChange = (val: (string | number)[]) => {
  selectedRowKeys.value = val.map(Number);
};

const handleChangeType = (val: string) => {
  currentType.value = val;
  onSearch();
};

const handleChangeStatus = (val: string) => {
  searchForm.read_status = val;
  onSearch();
};

const handleBatchDelete = () => {
  if (selectedRowKeys.value.length === 0) {
    MessagePlugin.warning($t('common.selectDataToDeleteFirst'));
    return;
  }
  const dialog = DialogPlugin.confirm({
    header: $t('dashboard.message.confirmDeleteSelected'),
    body: $t('common.batchDeleteCountConfirm', [selectedRowKeys.value.length]),
    theme: 'danger',
    onConfirm: async () => {
      await deleteQueueMessageApi({ ids: selectedRowKeys.value });
      MessagePlugin.success($t('common.deleteSuccess'));
      selectedRowKeys.value = [];
      fetchData();
      dialog.hide();
    },
  });
};

const handleDelete = (row: MessageApi.QueueMessageItem) => {
  const dialog = DialogPlugin.confirm({
    header: $t('dashboard.message.confirmDeleteSelected'),
    body: $t('common.deleteItemConfirm', [row.title]),
    theme: 'danger',
    onConfirm: async () => {
      await deleteQueueMessageApi({ ids: [row.id] });
      MessagePlugin.success($t('common.deleteSuccess'));
      fetchData();
      dialog.hide();
    },
  });
};

const detailVisible = ref(false);
const detailData = ref<MessageApi.QueueMessageItem>({} as MessageApi.QueueMessageItem);
const handleDetail = async (row: MessageApi.QueueMessageItem) => {
  detailData.value = row;
  detailVisible.value = true;
  try {
    await updateQueueMessageReadStatusApi({ ids: [row.id] });
    fetchData();
  } catch (error) {
    logger.error(error);
  }
};

onMounted(() => {
  loadDict()
    .then(() => fetchData())
    .catch((error: unknown) => {
      logger.error($t('dashboard.message.loadDataFailed'), error);
    });
  try {
    startRealtime();
  } catch (error) {
    logger.error($t('dashboard.message.pushFailed'), error);
  }
});

onUnmounted(() => {
  stopRealtime();
});

watch(latestNotification, (notification) => {
  if (notification) {
    MessagePlugin.info($t('dashboard.message.newMessage', [notification.title]));
    fetchData();
  }
});
</script>

<template>
  <Page auto-content-height>
    <div class="flex h-full w-full gap-3.5">
      <!-- Left Menu -->
      <nav
        :aria-label="$t('dashboard.message.title')"
        class="dg-side-panel flex h-full w-48 shrink-0 flex-col py-2"
      >
        <button
          type="button"
          class="menu-item"
          :class="{ active: currentType === 'all' }"
          @click="handleChangeType('all')"
        >
          <span class="icon i-lucide:mail"></span>
          <span>{{ $t('dashboard.message.all') }}</span>
        </button>
        <button
          v-for="item in dictOptions"
          :key="item.key"
          type="button"
          class="menu-item"
          :class="{ active: currentType === item.key }"
          @click="handleChangeType(item.key)"
        >
          <span
            class="icon"
            :class="item.key === 'notice' ? 'i-lucide:bell' : 'i-lucide:file-text'"
          ></span>
          <span>{{ item.title || item.key }}</span>
        </button>
      </nav>

      <!-- Right Content -->
      <div class="dg-crud-sheet h-full">
        <!-- Search Card -->
        <div class="dg-crud-filter">
          <div class="flex flex-wrap items-center justify-between gap-3 text-sm">
            <div class="flex flex-wrap items-center gap-4">
              <div class="flex items-center gap-2">
                <span class="shrink-0 whitespace-nowrap text-muted-foreground">
                  {{ $t('dashboard.message.msgTitle') }}
                </span>
                <Input
                  v-model="searchForm.title"
                  :placeholder="$t('page.profile.placeholder.messageTitle')"
                  class="w-48"
                  clearable
                  @enter="onSearch"
                />
              </div>
              <div class="flex items-center gap-2">
                <span class="shrink-0 whitespace-nowrap text-muted-foreground">
                  {{ $t('dashboard.message.sendTime') }}
                </span>
                <DateRangePicker
                  v-model="searchForm.created_at"
                  allow-input
                  clearable
                  class="w-64"
                />
              </div>
            </div>
            <div class="flex items-center gap-2">
              <Button theme="default" @click="onReset">
                {{ $t('common.reset') }}
              </Button>
              <Button theme="primary" @click="onSearch">
                <template #icon><SearchIcon /></template>
                {{ $t('common.query') }}
              </Button>
            </div>
          </div>
        </div>

        <!-- Table Card -->
        <div class="dg-crud-body">
          <div class="mb-3 flex flex-wrap items-center justify-between gap-2">
            <div class="flex items-center gap-3">
              <Button
                :disabled="selectedRowKeys.length === 0"
                theme="danger"
                variant="outline"
                @click="handleBatchDelete"
              >
                <template #icon><DeleteIcon /></template>
                {{ $t('common.delete') }}<template v-if="selectedRowKeys.length > 0"> ({{ selectedRowKeys.length }})</template>
              </Button>
              <RadioGroup
                v-model:value="searchForm.read_status"
                variant="outline"
                @change="(val: RadioValue) => handleChangeStatus(val as string)"
              >
                <RadioButton value="all">{{ $t('dashboard.message.all') }}</RadioButton>
                <RadioButton value="1">{{ $t('dashboard.message.unread') }}</RadioButton>
                <RadioButton value="2">{{ $t('dashboard.message.read') }}</RadioButton>
              </RadioGroup>
            </div>
            <Tooltip :content="$t('common.refresh')">
              <Button
                :aria-label="$t('common.refresh')"
                theme="default"
                variant="outline"
                shape="square"
                @click="onSearch"
              >
                <template #icon><RefreshIcon /></template>
              </Button>
            </Tooltip>
          </div>

          <div class="min-h-0 flex-1 overflow-auto">
            <Table
              row-key="id"
              :data="tableData"
              :columns="columns"
              :loading="tableLoading"
              :pagination="pagination"
              :selected-row-keys="selectedRowKeys"
              :row-class-name="({ row }: { row: MessageApi.QueueMessageItem }) => (row.read_status === 1 || (row as any).read_status_int === 1) ? 'unread-row' : ''"
              table-layout="fixed"
              hover
              @page-change="onPageChange"
              @select-change="onSelectChange"
            >
              <template #content_type="{ row }">
                {{ getTypeName(row?.content_type) }}
              </template>
              <template #action="{ row }">
                <div class="flex items-center justify-center gap-1">
                  <Button
                    size="small"
                    theme="primary"
                    variant="text"
                    @click="handleDetail(row)"
                  >
                    {{ $t('common.detail') }}
                  </Button>
                  <Button
                    size="small"
                    theme="danger"
                    variant="text"
                    @click="handleDelete(row)"
                  >
                    {{ $t('common.delete') }}
                  </Button>
                </div>
              </template>
            </Table>
          </div>
        </div>
      </div>

      <!-- Detail Drawer -->
      <Drawer
        v-model:visible="detailVisible"
        :close-btn="true"
        :header="$t('dashboard.message.msgDetail')"
        :footer="false"
        size="640px"
        destroy-on-close
      >
        <div class="flex flex-col gap-4 py-2">
          <h2 class="text-xl font-semibold text-foreground">{{ detailData.title }}</h2>
          <div class="flex justify-between border-b border-border pb-2 text-sm text-muted-foreground">
            <span>{{ getTypeName(detailData.content_type) }}</span>
            <span>{{ $t('dashboard.message.createdAt') }}: {{ detailData.created_at }}</span>
          </div>
          <div
            class="min-h-[200px] rounded-md border border-border bg-muted/40 p-4 text-sm leading-relaxed text-foreground"
            v-html="sanitizeHtml(detailData.content)"
          ></div>
        </div>
      </Drawer>
    </div>
  </Page>
</template>

<style scoped>
.menu-item {
  display: flex;
  width: calc(100% - 16px);
  gap: 8px;
  align-items: center;
  padding: 10px 16px;
  margin: 2px 8px;
  font-size: 14px;
  color: hsl(var(--muted-foreground));
  text-align: left;
  cursor: pointer;
  background: transparent;
  border: none;
  border-radius: 6px;
  transition: background-color 0.2s, color 0.2s;
}

.menu-item:hover {
  color: hsl(var(--foreground));
  background-color: hsl(var(--muted) / 0.5);
}

.menu-item:focus-visible {
  outline: 2px solid hsl(var(--primary));
  outline-offset: -2px;
}

.menu-item.active {
  font-weight: 500;
  color: hsl(var(--primary));
  background-color: hsl(var(--primary) / 0.1);
}

:deep(.unread-row) {
  background-color: hsl(var(--primary) / 0.08) !important;
}

:deep(.unread-row:hover) {
  background-color: hsl(var(--primary) / 0.15) !important;
}
</style>

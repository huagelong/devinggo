<script lang="ts" setup>
import CrudTableFrame from '#/components/crud/crud-table-frame.vue';

import CrudTopScrollbar from '#/components/crud/crud-top-scrollbar.vue';

import type { CrontabApi } from '#/api/system/crontab';
import type { PrimaryTableCol, TableRowData } from 'tdesign-vue-next';

import { computed, ref } from 'vue';

import { $t } from '@vben/locales';

import { message } from '#/adapter/tdesign';
import {
  deleteCrontabLog,
  getCrontabLogPageList,
} from '#/api/system/crontab';
import { logger } from '#/utils/logger';

import { DeleteIcon } from '#/components/icons';
import {
  Button,
  DateRangePicker,
  Drawer,
  Popconfirm,
  Space,
  Table,
  Tag,
} from 'tdesign-vue-next';

import type { CrontabLogQuery } from '../model';

const visible = ref(false);
const loading = ref(false);
const tableData = ref<CrontabApi.LogItem[]>([]);
const total = ref<number>();
const appliedRange = ref<string[]>([]);
let queryVersion = 0;
const selectedRowKeys = ref<(number | string)[]>([]);

const searchForm = ref<CrontabLogQuery>({
  crontab_id: undefined,
  created_at: [],
});

const logColumns = computed<PrimaryTableCol<TableRowData>[]>(() => [
  {
    align: 'center' as const,
    colKey: 'row-select',
    type: 'multiple' as const,
    width: 46,
  },
  { colKey: 'id', title: 'ID', width: 72 },
  {
    colKey: 'name',
    ellipsis: true,
    title: $t('system.crontab.name'),
    width: 132,
  },
  { colKey: 'start_time', title: $t('common.startTime'), width: 164 },
  { colKey: 'end_time', title: $t('common.endTime'), width: 164 },
  {
    align: 'center' as const,
    colKey: 'status',
    title: $t('system.crontab.executeResult'),
    width: 92,
  },
  {
    colKey: 'output',
    ellipsis: true,
    title: $t('system.crontab.executeOutput'),
    width: 150,
  },
  {
    colKey: 'error',
    ellipsis: true,
    title: $t('system.crontab.errorInfo'),
    width: 140,
  },
  { colKey: 'created_at', title: $t('common.createTime'), width: 164 },
]);

const crontabId = ref<number>();

async function fetchLogList() {
  if (!crontabId.value) return;

  const version = ++queryVersion;
  loading.value = true;
  total.value = undefined;
  tableData.value = [];
  selectedRowKeys.value = [];
  try {
    const params: CrontabApi.LogQuery = {
      page: 1,
      pageSize: 20,
      crontab_id: crontabId.value,
    };
    if (
      searchForm.value.created_at?.length === 2 &&
      searchForm.value.created_at[0]
    ) {
      params.created_at = [...searchForm.value.created_at];
    }

    const response = await getCrontabLogPageList(params);
    if (version !== queryVersion) return;
    appliedRange.value = params.created_at ?? [];
    tableData.value = response.items || [];
    total.value = Number(response.pageInfo?.total || response.total || 0);
  } catch (error) {
    if (version !== queryVersion) return;
    logger.error(error);
    message.error($t('common.logFetchFailed'));
  } finally {
    if (version === queryVersion) loading.value = false;
  }
}

async function handleDeleteLog() {
  if (selectedRowKeys.value.length === 0) {
    message.warning($t('common.selectLogFirst'));
    return;
  }

  try {
    await deleteCrontabLog(selectedRowKeys.value.map((k) => Number(k)));
    message.success($t('common.deleteSuccess'));
    selectedRowKeys.value = [];
    await fetchLogList();
  } catch (error) {
    logger.error(error);
    message.error($t('common.deleteFailed'));
  }
}

function showErrorDetail(row: CrontabApi.LogItem) {
  message.info(row.error || $t('system.crontab.noErrorInfo'));
}

function handleSearch() {
  void fetchLogList();
}

function handleReset() {
  searchForm.value = {
    crontab_id: crontabId.value,
    created_at: [],
  };
  void fetchLogList();
}

function handleSelectChange(value: (number | string)[]) {
  selectedRowKeys.value = value;
}

function open(id: number) {
  crontabId.value = id;
  selectedRowKeys.value = [];
  searchForm.value = {
    crontab_id: id,
    created_at: [],
  };
  visible.value = true;
  void fetchLogList();
}

defineExpose({
  open,
});
</script>

<template>
  <Drawer
    v-model:visible="visible"
    :close-btn="true"
    :header="$t('system.crontab.logTitle')"
    :footer="false"
    size="920px"
    destroy-on-close
  >
    <div class="dg-crud-sheet w-full">
      <div
        class="dg-crud-filter flex flex-wrap items-center justify-between gap-3"
      >
        <div class="flex min-w-0 flex-1 items-center gap-2.5">
          <span class="shrink-0 text-xs font-medium text-muted-foreground">
            {{ $t('common.createTime') }}
          </span>
          <DateRangePicker
            v-model="searchForm.created_at"
            :placeholder="[$t('common.startTime'), $t('common.endTime')]"
            clearable
            class="max-w-[320px] flex-1"
          />
        </div>
        <div class="flex shrink-0 items-center gap-2">
          <Button theme="default" @click="handleReset">
            {{ $t('common.reset') }}
          </Button>
          <Button theme="primary" @click="handleSearch">
            {{ $t('common.search') }}
          </Button>
        </div>
      </div>

      <div class="dg-crud-body gap-3">
        <div class="flex items-center justify-between">
          <Space>
            <Popconfirm
              :content="
                $t('common.batchDeleteCountConfirm', [selectedRowKeys.length])
              "
              :disabled="selectedRowKeys.length === 0"
              @confirm="handleDeleteLog"
            >
              <Button
                :disabled="selectedRowKeys.length === 0"
                size="small"
                theme="danger"
                variant="outline"
              >
                <template #icon><DeleteIcon /></template>
                {{ $t('system.crontab.deleteLog')
                }}<template v-if="selectedRowKeys.length > 0">
                  ({{ selectedRowKeys.length }})
                </template>
              </Button>
            </Popconfirm>
          </Space>
          <span v-if="total !== undefined" class="text-xs tabular-nums text-muted-foreground">
            {{ appliedRange.length ? appliedRange.join(' – ') : $t('system.crontab.allDates') }} · {{ $t('system.crontab.logCount', [total]) }}
          </span>
        </div>

        <div class="min-w-0 w-full overflow-x-auto">
          <CrudTableFrame :columns="logColumns" @refresh="fetchLogList" v-slot="{ columns: visibleTableColumns }">
            <Table
              :columns="visibleTableColumns"
              :data="tableData"
              :loading="loading"
              :selected-row-keys="selectedRowKeys"
              table-content-width="1124px"
              row-key="id"
              hover
              @select-change="handleSelectChange"
            >
              <template #status="{ row }">
                <Tag
                  size="small"
                  :theme="Number(row.status) === 1 ? 'success' : 'danger'"
                  variant="light-outline"
                >
                  {{
                    Number(row.status) === 1
                      ? $t('common.success')
                      : $t('common.fail')
                  }}
                </Tag>
              </template>

              <template #output="{ row }">
                <span :title="row.output || ''">
                  {{
                    row.output
                      ? row.output.length > 50
                        ? `${row.output.slice(0, 50)}...`
                        : row.output
                      : '-'
                  }}
                </span>
              </template>

              <template #error="{ row }">
                <button
                  v-if="row.error"
                  type="button"
                  class="cursor-pointer border-0 bg-transparent p-0 text-left text-destructive hover:underline"
                  :title="row.error"
                  @click="showErrorDetail(row)"
                >
                  {{
                    row.error.length > 30
                      ? `${row.error.slice(0, 30)}...`
                      : row.error
                  }}
                </button>
                <span v-else class="text-muted-foreground">-</span>
              </template>
              <template #topContent><CrudTopScrollbar /></template>
            </Table>
          </CrudTableFrame>
        </div>
      </div>
    </div>
  </Drawer>
</template>

<script lang="ts" setup>
import CrudFilterActions from '#/components/crud/crud-filter-actions.vue';

import CrudTopScrollbar from '#/components/crud/crud-top-scrollbar.vue';

import type { AppGroupApi } from '#/api/system/app-group';
import type { DictOption } from '#/composables/crud/use-dict-options';

import { computed, onMounted, ref } from 'vue';

import { Page } from '@vben/common-ui';
import { $t } from '@vben/locales';

import {
  AddIcon,
  DeleteIcon,
  EditIcon,
} from '#/components/icons';
import {
  Button,
  DateRangePicker,
  EnhancedTable as Table,
  Form,
  FormItem,
  Input,
  Popconfirm,
  Select,
  Space,
  Switch,
} from 'tdesign-vue-next';

import { message } from '#/adapter/tdesign';
import { logger } from '#/utils/logger';
import {
  changeAppGroupStatus,
  deleteAppGroup,
  realDeleteAppGroup,
  recoveryAppGroup,
} from '#/api/system/app-group';
import CrudRecycleBanner from '#/components/crud/crud-recycle-banner.vue';
import CrudListTitle from '#/components/crud/crud-list-title.vue';
import CrudToolbar from '#/components/crud/crud-toolbar.vue';
import { useDictOptions } from '#/composables/crud/use-dict-options';

import AppGroupModal from './components/app-group-modal.vue';
import type {
  AppGroupListItem,
  AppGroupTableColumn,
} from './model';
import {
  createAppGroupColumnOptions,
  createAppGroupTableColumns,
} from './schemas';
import { useAppGroupCrud } from './use-app-group-crud';

defineOptions({ name: 'SystemAppGroup' });


type AppGroupModalInstance = {
  open: (data?: Partial<AppGroupApi.SubmitPayload>) => void;
};

const appGroupModalRef = ref<AppGroupModalInstance>();
const fallbackStatusOptions: DictOption[] = [
  { label: $t('common.statusEnabled'), value: 1 },
  { label: $t('common.statusDisabled'), value: 2 },
];

const statusOptions = ref<DictOption[]>([]);

const columns: AppGroupTableColumn[] = createAppGroupTableColumns();
const columnOptions = createAppGroupColumnOptions(columns);
const allColumnKeys = columnOptions.map((item) => item.value);
const visibleColumns = ref<string[]>([...allColumnKeys]);

const displayColumns = computed({
  get: () => ['row-select', ...visibleColumns.value],
  set: (value: string[]) => {
    visibleColumns.value = value.filter((item) => item !== 'row-select');
  },
});

const {
  clearSelectedRowKeys,
  fetchTableData,
  handlePageChange,
  handleReset,
  handleSearch,
  handleSelectChange,
  isRecycleBin,
  loading,
  pagination,
  searchForm,
  selectedRowKeys,
  tableData,
  toggleRecycleBin,
} = useAppGroupCrud();

const { getDictOptions } = useDictOptions();



function toIds(keys: Array<number | string>) {
  return keys.map((key) => Number(key)).filter((id) => !Number.isNaN(id));
}

async function fetchStatusOptions() {
  const options = await getDictOptions('data_status');
  statusOptions.value = options.length > 0 ? options : fallbackStatusOptions;
}

function handleAdd() {
  appGroupModalRef.value?.open();
}

function handleEdit(row: AppGroupListItem) {
  appGroupModalRef.value?.open({
    ...row,
    status: Number(row.status ?? 1),
  });
}

async function handleDelete(row: AppGroupListItem) {
  try {
    await (isRecycleBin.value
      ? realDeleteAppGroup([row.id])
      : deleteAppGroup([row.id]));
    message.success($t('common.operationSuccess'));
    await fetchTableData();
  } catch (error) {
    logger.error(error);
    message.error($t('common.deleteFailed'));
  }
}

async function handleBatchDelete() {
  if (selectedRowKeys.value.length === 0) {
    message.warning($t('common.selectDataFirst'));
    return;
  }
  const ids = toIds(selectedRowKeys.value);
  if (ids.length === 0) {
    message.warning($t('common.invalidDataFormat'));
    return;
  }
  try {
    await (isRecycleBin.value
      ? realDeleteAppGroup(ids)
      : deleteAppGroup(ids));
    message.success($t('common.operationSuccess'));
    clearSelectedRowKeys();
    await fetchTableData();
  } catch (error) {
    logger.error(error);
    message.error($t('common.batchDeleteFailed'));
  }
}

async function handleRecovery(row: AppGroupListItem) {
  try {
    await recoveryAppGroup([row.id]);
    message.success($t('common.recoverySuccess'));
    await fetchTableData();
  } catch (error) {
    logger.error(error);
    message.error($t('common.recoveryFailed'));
  }
}

async function handleBatchRecovery() {
  if (selectedRowKeys.value.length === 0) {
    message.warning($t('common.selectDataFirst'));
    return;
  }
  const ids = toIds(selectedRowKeys.value);
  if (ids.length === 0) {
    message.warning($t('common.invalidDataFormat'));
    return;
  }
  try {
    await recoveryAppGroup(ids);
    message.success($t('common.recoverySuccess'));
    clearSelectedRowKeys();
    await fetchTableData();
  } catch (error) {
    logger.error(error);
    message.error($t('common.batchRecoveryFailed'));
  }
}

async function handleStatusChange(row: AppGroupListItem, checked: boolean) {
  try {
    await changeAppGroupStatus({ id: row.id, status: checked ? 1 : 2 });
    message.success($t('common.statusUpdateSuccess'));
    await fetchTableData();
  } catch (error) {
    logger.error(error);
    message.error($t('common.statusUpdateFailed'));
  }
}

function handleStatusSwitchChange(row: AppGroupListItem, value: unknown) {
  void handleStatusChange(row, Boolean(value));
}

function handleSuccess() {
  void fetchTableData();
}

function handleTableSelectChange(keys: Array<number | string>) {
  handleSelectChange(keys);
}

onMounted(() => {
  void fetchStatusOptions();
  void fetchTableData();
});


</script>

<template>
  <Page auto-content-height>
    <div class="dg-crud-sheet dg-list-page h-full">
      <div class="dg-crud-filter">
        <Form :colon="false" :data="searchForm" label-width="80px" layout="inline">
          <div class="grid w-full grid-cols-1 gap-x-5 gap-y-3 sm:grid-cols-2">
            <FormItem :label="$t('system.appGroup.name')" name="name">
              <Input
                v-model="searchForm.name"
                :placeholder="$t('ui.placeholder.inputField', [$t('system.appGroup.name')])"
                clearable
                @enter="handleSearch"
              />
            </FormItem>
            <FormItem :label="$t('common.status')" name="status">
              <Select
                v-model="searchForm.status"
                :options="statusOptions"
                :placeholder="$t('ui.placeholder.selectField', [$t('common.status')])"
                clearable
                class="w-full"
              />
            </FormItem>
            <FormItem :label="$t('common.createTime')" name="created_at">
              <DateRangePicker
                v-model="searchForm.created_at"
                :placeholder="[$t('common.startTime'), $t('common.endTime')]"
                clearable
                class="w-full"
              />
            </FormItem>
            <CrudFilterActions>
              <Button theme="default" @click="handleReset">{{ $t('common.reset') }}</Button>
              <Button theme="primary" @click="handleSearch">
                {{ $t('common.search') }}
              </Button>
            </CrudFilterActions>
          </div>
        </Form>
      </div>

      <div class="dg-crud-body">
        <CrudRecycleBanner :visible="isRecycleBin" @exit="toggleRecycleBin" />
        <div class="dg-grid-toolbar">
          <CrudListTitle />
          <Space>
            <template v-if="!isRecycleBin">
              <Button theme="primary" @click="handleAdd">
                <template #icon><AddIcon /></template>
                {{ $t('common.create') }}
              </Button>
              <Popconfirm
                :content="$t('common.batchDeleteCountConfirm', [selectedRowKeys.length])"
                :disabled="selectedRowKeys.length === 0"
                @confirm="handleBatchDelete"
              >
                <Button
                  :disabled="selectedRowKeys.length === 0"
                  theme="danger"
                  variant="outline"
                >
                  <template #icon><DeleteIcon /></template>
                  {{ $t('common.delete') }}<template v-if="selectedRowKeys.length > 0"> ({{ selectedRowKeys.length }})</template>
                </Button>
              </Popconfirm>
            </template>
            <template v-else>
              <Popconfirm
                :content="$t('common.batchRecoveryCountConfirm', [selectedRowKeys.length])"
                :disabled="selectedRowKeys.length === 0"
                @confirm="handleBatchRecovery"
              >
                <Button :disabled="selectedRowKeys.length === 0" theme="success">
                  {{ $t('common.recovery') }}<template v-if="selectedRowKeys.length > 0"> ({{ selectedRowKeys.length }})</template>
                </Button>
              </Popconfirm>
              <Popconfirm
                :content="$t('common.batchPermanentDeleteCountConfirm', [selectedRowKeys.length])"
                :disabled="selectedRowKeys.length === 0"
                @confirm="handleBatchDelete"
              >
                <Button :disabled="selectedRowKeys.length === 0" theme="danger">
                  {{ $t('common.permanentDelete') }}<template v-if="selectedRowKeys.length > 0"> ({{ selectedRowKeys.length }})</template>
                </Button>
              </Popconfirm>
            </template>
          </Space>

          <div class="flex items-center gap-2">

            <CrudToolbar
            v-model="visibleColumns"
            :column-options="columnOptions"
            :is-recycle-bin="isRecycleBin"
            @refresh="fetchTableData"
            @toggle-recycle="toggleRecycleBin"
           />
        </div>
        </div>

        <div class="min-h-0 flex-1 overflow-auto">
          <Table
            v-model:display-columns="displayColumns"
            :columns="columns"
            :data="tableData"
            :loading="loading"
            :pagination="pagination"
            :selected-row-keys="selectedRowKeys"
            row-key="id"
            hover
            stripe
            @page-change="handlePageChange"
            @select-change="handleTableSelectChange"
          >
          <template #status="{ row }">
            <Switch
              :disabled="isRecycleBin"
              :value="Number(row.status) === 1"
              @change="(value: unknown) => handleStatusSwitchChange(row, value)"
            />
          </template>

          <template #action="{ row }">
            <div class="flex items-center justify-center gap-1">
              <template v-if="!isRecycleBin">
                <Button
                  size="small"
                  theme="primary"
                  variant="text"
                  @click="handleEdit(row)"
                >
                  <template #icon><EditIcon /></template>
                  {{ $t('common.edit') }}
                </Button>
                <Popconfirm
                  :content="$t('system.appGroup.confirmDelete')"
                  @confirm="handleDelete(row)"
                >
                  <Button size="small" theme="danger" variant="text">
                    <template #icon><DeleteIcon /></template>
                    {{ $t('common.delete') }}
                  </Button>
                </Popconfirm>
              </template>
              <template v-else>
                <Popconfirm
                  :content="$t('system.appGroup.confirmRecovery')"
                  @confirm="handleRecovery(row)"
                >
                  <Button size="small" theme="primary" variant="text">
                    {{ $t('common.recovery') }}
                  </Button>
                </Popconfirm>
                <Popconfirm
                  :content="$t('system.appGroup.confirmPermanentDelete')"
                  @confirm="handleDelete(row)"
                >
                  <Button size="small" theme="danger" variant="text">
                    {{ $t('common.permanentDelete') }}
                  </Button>
                </Popconfirm>
              </template>
            </div>
          </template>
          <template #topContent><CrudTopScrollbar /></template>
        </Table>
        </div>
      </div>
    </div>

    <AppGroupModal ref="appGroupModalRef" @success="handleSuccess" />
  </Page>
</template>

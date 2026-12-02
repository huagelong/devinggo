<script lang="ts" setup>
import type { DictOption } from '#/composables/crud/use-dict-options';

import { computed, onMounted, onUnmounted, ref } from 'vue';

import { Page } from '@vben/common-ui';
import { $t } from '@vben/locales';

import { message } from '#/adapter/tdesign';
import { logger } from '#/utils/logger';
import {
  changeDeptStatus,
  deleteDept,
  realDeleteDept,
  recoveryDept,
  updateDeptNumber,
} from '#/api/system/dept';
import CrudRecycleBanner from '#/components/crud/crud-recycle-banner.vue';
import CrudToolbar from '#/components/crud/crud-toolbar.vue';
import { useDictOptions } from '#/composables/crud/use-dict-options';

import {
  AddIcon,
  DeleteIcon,
  EditIcon,
  FullscreenExitIcon,
  FullscreenIcon,
  SearchIcon,
  UserIcon,
} from '#/components/icons';
import {
  Button,
  DateRangePicker,
  EnhancedTable as Table,
  Form,
  FormItem,
  Input,
  InputNumber,
  Popconfirm,
  Select,
  Space,
  Switch,
  Tooltip,
} from 'tdesign-vue-next';

import DeptLeaderModal from './components/dept-leader-modal.vue';
import DeptModal from './components/dept-modal.vue';
import type { DeptTableColumn, DeptTreeItem } from './model';
import {
  createDeptColumnOptions,
  createDeptTableColumns,
} from './schemas';
import { useDeptCrud } from './use-dept-crud';

defineOptions({ name: 'SystemDept' });

const tableContainerRef = ref<HTMLElement>();
const isFullscreen = ref(false);

type DeptModalInstance = {
  open: (data?: Record<string, unknown>) => void;
};

type DeptLeaderModalInstance = {
  open: (data: { id: number; name?: string }) => void;
};

const deptModalRef = ref<DeptModalInstance>();
const deptLeaderModalRef = ref<DeptLeaderModalInstance>();
const statusOptions = ref<DictOption[]>([]);

const columns: DeptTableColumn[] = createDeptTableColumns();
const columnOptions = createDeptColumnOptions(columns);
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
  expandedTreeNodes,
  fetchTableData,
  handleReset,
  handleSearch,
  handleSelectChange,
  isRecycleBin,
  loading,
  searchForm,
  selectedRowKeys,
  tableData,
  toggleRecycleBin,
} = useDeptCrud();

const { getDictOptions } = useDictOptions();

function handleExpandedTreeNodesChange(value: Array<number | string>) {
  expandedTreeNodes.value = value;
}

async function fetchStatusOptions() {
  const options = await getDictOptions('data_status');
    statusOptions.value =
      options.length > 0
        ? options
        : [
            { label: $t('common.statusEnabled'), value: 1 },
            { label: $t('common.statusDisabled'), value: 2 },
          ];
}

function toIds(keys: Array<number | string>) {
  return keys.map((key) => Number(key));
}

function handleAdd(parentId = 0) {
  deptModalRef.value?.open({ parent_id: parentId });
}

function handleEdit(row: DeptTreeItem) {
  deptModalRef.value?.open({
    ...row,
    status: Number(row.status ?? 1),
  });
}

function handleOpenLeaderList(row: DeptTreeItem) {
  deptLeaderModalRef.value?.open({ id: row.id, name: row.name });
}

async function handleDelete(row: DeptTreeItem) {
  try {
    await (isRecycleBin.value ? realDeleteDept([row.id]) : deleteDept([row.id]));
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
  try {
    await (isRecycleBin.value ? realDeleteDept(ids) : deleteDept(ids));
    message.success($t('common.operationSuccess'));
    clearSelectedRowKeys();
    await fetchTableData();
  } catch (error) {
    logger.error(error);
    message.error($t('common.batchDeleteFailed'));
  }
}

async function handleRecovery(row: DeptTreeItem) {
  try {
    await recoveryDept([row.id]);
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
  try {
    await recoveryDept(ids);
    message.success($t('common.recoverySuccess'));
    clearSelectedRowKeys();
    await fetchTableData();
  } catch (error) {
    logger.error(error);
    message.error($t('common.batchRecoveryFailed'));
  }
}

async function handleStatusChange(row: DeptTreeItem, checked: boolean) {
  try {
    await changeDeptStatus({ id: row.id, status: checked ? 1 : 2 });
    message.success($t('common.statusUpdateSuccess'));
    await fetchTableData();
  } catch (error) {
    logger.error(error);
    message.error($t('common.statusUpdateFailed'));
  }
}

async function handleSortChange(value: number | string, row: DeptTreeItem) {
  const numberValue = Number(value);
  if (Number.isNaN(numberValue)) return;

  try {
    await updateDeptNumber({
      id: row.id,
      numberName: 'sort',
      numberValue,
    });
    message.success($t('common.sortUpdateSuccess'));
    await fetchTableData();
  } catch (error) {
    logger.error(error);
    message.error($t('common.sortUpdateFailed'));
  }
}

function handleSuccess() {
  void fetchTableData();
}

function handleStatusSwitchChange(row: DeptTreeItem, value: unknown) {
  void handleStatusChange(row, Boolean(value));
}

function handleFullscreenChange() {
  isFullscreen.value = !!document.fullscreenElement;
}

function toggleFullscreen() {
  if (document.fullscreenElement) {
    document.exitFullscreen();
    return;
  }
  tableContainerRef.value?.requestFullscreen();
}

onMounted(() => {
  document.addEventListener('fullscreenchange', handleFullscreenChange);
  void fetchStatusOptions();
  void fetchTableData();
});

onUnmounted(() => {
  document.removeEventListener('fullscreenchange', handleFullscreenChange);
});
</script>

<template>
  <Page auto-content-height>
    <div ref="tableContainerRef" class="dg-crud-sheet h-full">
      <div class="dg-crud-filter">
        <Form :colon="false" :data="searchForm" label-width="80px" layout="inline">
          <div class="grid w-full grid-cols-1 gap-x-4 gap-y-3 sm:grid-cols-2 xl:grid-cols-4">
            <FormItem :label="$t('system.dept.name')" name="name">
              <Input
                v-model="searchForm.name"
                :placeholder="$t('ui.placeholder.inputField', [$t('system.dept.name')])"
                clearable
                @enter="handleSearch"
              />
            </FormItem>
            <FormItem :label="$t('system.dept.leader')" name="leader">
              <Input
                v-model="searchForm.leader"
                :placeholder="$t('ui.placeholder.inputField', [$t('system.dept.leader')])"
                clearable
                @enter="handleSearch"
              />
            </FormItem>
            <FormItem :label="$t('system.user.phone')" name="phone">
              <Input
                v-model="searchForm.phone"
                :placeholder="$t('ui.placeholder.inputField', [$t('system.user.phone')])"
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
              />
            </FormItem>
            <FormItem :label="$t('common.createTime')" name="created_at" class="sm:col-span-2">
              <DateRangePicker
                v-model="searchForm.created_at"
                :placeholder="[$t('common.startTime'), $t('common.endTime')]"
                clearable
                class="w-full"
              />
            </FormItem>
            <div class="flex items-center justify-end gap-2 sm:col-span-2">
              <Button theme="default" @click="handleReset">{{ $t('common.reset') }}</Button>
              <Button theme="primary" @click="handleSearch">
                <template #icon><SearchIcon /></template>
                {{ $t('common.query') }}
              </Button>
            </div>
          </div>
        </Form>
      </div>

      <div class="dg-crud-body">
        <CrudRecycleBanner :visible="isRecycleBin" @exit="toggleRecycleBin" />
        <div class="mb-3 flex items-center justify-between">
          <Space>
            <template v-if="!isRecycleBin">
              <Button theme="primary" @click="handleAdd()">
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
            <Tooltip :content="isFullscreen ? $t('common.exitFullscreen') : $t('common.fullscreen')">
              <Button
                :aria-label="isFullscreen ? $t('common.exitFullscreen') : $t('common.fullscreen')"
                shape="square"
                variant="outline"
                @click="toggleFullscreen"
              >
                <template #icon>
                  <FullscreenExitIcon v-if="isFullscreen" />
                  <FullscreenIcon v-else />
                </template>
              </Button>
            </Tooltip>

            <CrudToolbar
              v-model="visibleColumns"
              :column-options="columnOptions"
              :is-recycle-bin="isRecycleBin"
              @refresh="fetchTableData"
              @toggle-recycle="toggleRecycleBin"
            />
          </div>
        </div>

        <Table
          v-model:display-columns="displayColumns"
          :columns="columns"
          :data="tableData"
          :expanded-tree-nodes="expandedTreeNodes"
          :loading="loading"
          :selected-row-keys="selectedRowKeys"
          :tree="{
            childrenKey: 'children',
            defaultExpandAll: true,
            treeNodeColumnIndex: 1,
          }"
          row-key="id"
          hover
          stripe
          @expanded-tree-nodes-change="handleExpandedTreeNodesChange"
          @select-change="handleSelectChange"
          >
          <template #sort="{ row }">
            <InputNumber
              :disabled="isRecycleBin"
              :value="row?.sort"
              :min="0"
              :max="1000"
              size="small"
              @change="(value: number | string) => handleSortChange(value, row)"
            />
          </template>

          <template #status="{ row }">
            <Switch
              :disabled="isRecycleBin"
              :value="Number(row?.status) === 1"
              @change="(value: unknown) => handleStatusSwitchChange(row, value)"
            />
          </template>

          <template #action="{ row }">
            <div class="flex items-center justify-center gap-1">
              <template v-if="!isRecycleBin">
                <Button
                  size="small"
                  theme="default"
                  variant="text"
                  @click="handleOpenLeaderList(row)"
                >
                  <template #icon><UserIcon /></template>
                  {{ $t('system.dept.leaderList') }}
                </Button>
                <Button
                  size="small"
                  theme="primary"
                  variant="text"
                  @click="handleAdd(row.id)"
                >
                  <template #icon><AddIcon /></template>
                  {{ $t('common.create') }}
                </Button>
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
                  :content="$t('system.dept.confirmDelete')"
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
                  :content="$t('common.confirmRecoveryDept')"
                  @confirm="handleRecovery(row)"
                >
                  <Button size="small" theme="primary" variant="text">
                    {{ $t('common.recovery') }}
                  </Button>
                </Popconfirm>
                <Popconfirm
                  :content="$t('common.confirmPermanentDeleteDept')"
                  @confirm="handleDelete(row)"
                >
                  <Button size="small" theme="danger" variant="text">
                    {{ $t('common.permanentDelete') }}
                  </Button>
                </Popconfirm>
              </template>
            </div>
          </template>
        </Table>
      </div>
    </div>

    <DeptModal ref="deptModalRef" @success="handleSuccess" />
    <DeptLeaderModal ref="deptLeaderModalRef" />
  </Page>
</template>

<script lang="ts" setup>
import type { MenuApi } from '#/api/system/menu';
import type { DictOption } from '#/composables/crud/use-dict-options';

import { computed, onMounted, onUnmounted, ref } from 'vue';

import { Page, VbenIcon } from '@vben/common-ui';
import { $t } from '@vben/locales';

import { message } from '#/adapter/tdesign';
import { logger } from '#/utils/logger';
import {
  changeMenuStatus,
  deleteMenu,
  realDeleteMenu,
  recoveryMenu,
  updateMenuNumber,
} from '#/api/system/menu';
import CrudRecycleBanner from '#/components/crud/crud-recycle-banner.vue';
import CrudToolbar from '#/components/crud/crud-toolbar.vue';
import { useDictOptions } from '#/composables/crud/use-dict-options';

import {
  AddIcon,
  DeleteIcon,
  EditIcon,
  FullscreenExitIcon,
  FullscreenIcon,
  PlusIcon,
  SearchIcon,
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
  Tag,
  Tooltip,
} from 'tdesign-vue-next';

import MenuModal from './components/menu-modal.vue';
import type { MenuTableColumn } from './model';
import {
  createMenuColumnOptions,
  createMenuTableColumns,
  menuTypeTagMap,
} from './schemas';
import { useMenuCrud } from './use-menu-crud';

defineOptions({ name: 'SystemMenu' });

const tableContainerRef = ref<HTMLElement>();
const isFullscreen = ref(false);

type MenuModalInstance = {
  open: (data?: Partial<MenuApi.SubmitPayload>) => void;
};

const menuModalRef = ref<MenuModalInstance>();
const statusOptions = ref<DictOption[]>([]);
const columns: MenuTableColumn[] = createMenuTableColumns();
const columnOptions = createMenuColumnOptions(columns);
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
  handleReset,
  handleSearch,
  handleSelectChange,
  isRecycleBin,
  loading,
  searchForm,
  selectedRowKeys,
  tableData,
  toggleRecycleBin,
} = useMenuCrud();

const { getDictOptions } = useDictOptions();

function toIds(keys: Array<number | string>) {
  return keys.map((key) => Number(key));
}

async function fetchStatusOptions() {
  statusOptions.value =
    (await getDictOptions('data_status')) || [
      { label: $t('common.statusEnabled'), value: 1 },
      { label: $t('common.statusDisabled'), value: 2 },
    ];
}

function handleAdd(parentId = 0) {
  menuModalRef.value?.open({ parent_id: parentId });
}

function handleEdit(row: MenuApi.TreeItem) {
  menuModalRef.value?.open({
    ...row,
    is_hidden: Number(row.is_hidden ?? 2),
    parent_id: Number(row.parent_id ?? 0),
    restful: row.restful ?? '2',
    sort: Number(row.sort ?? 1),
    status: Number(row.status ?? 1),
  });
}

async function handleDelete(row: MenuApi.TreeItem) {
  try {
    await (isRecycleBin.value ? realDeleteMenu([row.id]) : deleteMenu([row.id]));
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
    await (isRecycleBin.value ? realDeleteMenu(ids) : deleteMenu(ids));
    message.success($t('common.operationSuccess'));
    clearSelectedRowKeys();
    await fetchTableData();
  } catch (error) {
    logger.error(error);
    message.error($t('common.batchDeleteFailed'));
  }
}

async function handleRecovery(row: MenuApi.TreeItem) {
  try {
    await recoveryMenu([row.id]);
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
    await recoveryMenu(ids);
    message.success($t('common.recoverySuccess'));
    clearSelectedRowKeys();
    await fetchTableData();
  } catch (error) {
    logger.error(error);
    message.error($t('common.batchRecoveryFailed'));
  }
}

async function handleStatusChange(row: MenuApi.TreeItem, checked: boolean) {
  try {
    await changeMenuStatus({ id: row.id, status: checked ? 1 : 2 });
    message.success($t('common.statusUpdateSuccess'));
    await fetchTableData();
  } catch (error) {
    logger.error(error);
    message.error($t('common.statusUpdateFailed'));
  }
}

function handleStatusSwitchChange(row: MenuApi.TreeItem, value: unknown) {
  void handleStatusChange(row, Boolean(value));
}

async function handleSortChange(value: number | string, row: MenuApi.TreeItem) {
  const numberValue = Number(value);
  if (Number.isNaN(numberValue)) return;
  try {
    await updateMenuNumber({
      id: Number(row.id),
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
  void fetchStatusOptions();
  void fetchTableData();
  document.addEventListener('fullscreenchange', handleFullscreenChange);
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
          <div class="grid w-full grid-cols-1 gap-x-5 gap-y-3 sm:grid-cols-2 xl:grid-cols-3">
            <FormItem :label="$t('system.menu.title')" name="name">
              <Input
                v-model="searchForm.name"
                :placeholder="$t('ui.placeholder.inputField', [$t('system.menu.title')])"
                clearable
                @enter="handleSearch"
              />
            </FormItem>
            <FormItem :label="$t('system.menu.code')" name="code">
              <Input
                v-model="searchForm.code"
                :placeholder="$t('ui.placeholder.inputField', [$t('system.menu.code')])"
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
            <FormItem :label="$t('common.createTime')" class="xl:col-span-2" name="created_at">
              <DateRangePicker
                v-model="searchForm.created_at"
                :placeholder="[$t('common.startTime'), $t('common.endTime')]"
                clearable
                class="w-full"
              />
            </FormItem>
            <div class="flex items-center justify-end gap-2">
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
          :loading="loading"
          :selected-row-keys="selectedRowKeys"
          :tree="{ childrenKey: 'children', defaultExpandAll: true }"
          row-key="id"
          hover
          table-layout="fixed"
          @select-change="handleSelectChange"
          >
          <template #type="{ row }">
            <Tag
              size="small"
              variant="light"
              :theme="menuTypeTagMap[row?.type]?.theme ?? 'default'"
            >
              {{ menuTypeTagMap[row?.type]?.label ?? row?.type }}
            </Tag>
          </template>

          <template #icon="{ row }">
            <Tooltip v-if="row?.icon" :content="row.icon">
              <span class="inline-flex items-center justify-center rounded bg-muted px-1.5 py-1 text-muted-foreground">
                <VbenIcon :icon="row.icon.includes(':') ? row.icon : `lucide:${row.icon}`" class="size-4" />
              </span>
            </Tooltip>
            <span v-else class="text-muted-foreground">-</span>
          </template>

          <template #sort="{ row }">
            <InputNumber
              :value="row?.sort"
              :min="0"
              :max="1000"
              size="small"
              theme="normal"
              align="center"
              class="mx-auto w-16"
              :disabled="isRecycleBin"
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
                  v-if="row?.type === 'M'"
                  size="small"
                  theme="default"
                  variant="text"
                  @click="handleAdd(Number(row.id))"
                >
                  <template #icon><PlusIcon /></template>
                  {{ $t('system.menu.addChild') }}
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
                  :content="$t('system.menu.confirmDelete')"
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
                  :content="$t('system.menu.confirmRecovery')"
                  @confirm="handleRecovery(row)"
                >
                  <Button size="small" theme="primary" variant="text">
                    {{ $t('common.recovery') }}
                  </Button>
                </Popconfirm>
                <Popconfirm
                  :content="$t('system.menu.confirmPermanentDelete')"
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

    <MenuModal ref="menuModalRef" @success="handleSuccess" />
  </Page>
</template>

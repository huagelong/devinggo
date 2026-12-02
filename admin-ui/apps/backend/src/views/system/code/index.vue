<script lang="ts" setup>
import type { CodeListItem } from './model';

import { computed, onMounted, onUnmounted, ref } from 'vue';

import { Page } from '@vben/common-ui';
import { $t } from '@vben/locales';

import { dialog, message } from '#/adapter/tdesign';
import { logger } from '#/utils/logger';
import { deleteCode, generateCode, syncTable } from '#/api/system/generate';
import CrudToolbar from '#/components/crud/crud-toolbar.vue';
import { downloadResponseBlob } from '#/utils/download';

import {
  BrowseIcon,
  CodeIcon,
  EditIcon,
  ExportIcon,
  FullscreenExitIcon,
  FullscreenIcon,
  MoreIcon,
  SearchIcon,
} from '#/components/icons';
import {
  Button,
  Dropdown,
  Form,
  FormItem,
  Input,
  Select,
  Space,
  Table,
  Tag,
  Tooltip,
} from 'tdesign-vue-next';

import EditInfo from './components/edit-info.vue';
import LoadTable from './components/load-table.vue';
import Preview from './components/preview.vue';
import type { CodeTableColumn } from './model';
import {
  createCodeColumnOptions,
  createCodeTableColumns,
  generateTypeOptions,
} from './schemas';
import { useCodeCrud } from './use-code-crud';

defineOptions({ name: 'SystemCode' });

const tableContainerRef = ref<HTMLElement>();
const isFullscreen = ref(false);

type LoadTableInstance = {
  open: () => void;
};

type PreviewInstance = {
  open: (id: number) => void;
};

type EditInfoInstance = {
  open: (row: CodeListItem) => void;
};

const loadTableRef = ref<LoadTableInstance>();
const previewRef = ref<PreviewInstance>();
const editInfoRef = ref<EditInfoInstance>();

const columns: CodeTableColumn[] = createCodeTableColumns();
const columnOptions = createCodeColumnOptions(columns);
const allColumnKeys = columnOptions.map((item) => item.value);
const visibleColumns = ref<string[]>([...allColumnKeys]);

const displayColumns = computed({
  get: () => ['row-select', ...visibleColumns.value],
  set: (value: string[]) => {
    visibleColumns.value = value.filter((item) => item !== 'row-select');
  },
});

const selectedTables = ref<number[]>([]);

const {
  fetchTableData,
  handlePageChange,
  handleReset,
  handleSearch,
  handleSelectChange,
  loading,
  pagination,
  searchForm,
  selectedRowKeys,
  tableData,
} = useCodeCrud();

function toIds(keys: Array<number | string>) {
  return keys.map((key) => Number(key)).filter((id) => !Number.isNaN(id));
}

function handleCodeRowAction(
  item: { value?: string | number },
  row: CodeListItem,
) {
  if (item.value === 'generate') {
    void handleGenerate(row);
  } else if (item.value === 'sync') {
    const confirmDialog = dialog.confirm({
      body: $t('system.code.confirmSync', [row.table_name]),
      header: $t('common.sync'),
      theme: 'info',
      onClose: () => confirmDialog.hide(),
      onConfirm: async () => {
        confirmDialog.hide();
        await handleSync(row);
      },
    });
  } else if (item.value === 'delete') {
    const confirmDialog = dialog.confirm({
      body: $t('system.code.confirmDelete'),
      header: $t('common.delete'),
      theme: 'danger',
      onClose: () => confirmDialog.hide(),
      onConfirm: async () => {
        confirmDialog.hide();
        await handleDelete(row);
      },
    });
  }
}

function handleOpenLoadTable() {
  loadTableRef.value?.open();
}

function handleOpenPreview(row: CodeListItem) {
  previewRef.value?.open(row.id);
}

function handleOpenEdit(row: CodeListItem) {
  editInfoRef.value?.open(row);
}

async function handleSync(row: CodeListItem) {
  try {
    await syncTable(row.id);
    message.success($t('common.syncSuccess'));
    await fetchTableData();
  } catch (error) {
    logger.error(error);
    message.error($t('common.syncFailed'));
  }
}

async function handleGenerate(row: CodeListItem) {
  try {
    message.info($t('common.generating'));
    const response = await generateCode({ ids: String(row.id) });
    downloadResponseBlob({ data: response as unknown as Blob }, `code_${row.table_name}.zip`);
    message.success($t('common.generateSuccess'));
  } catch (error) {
    logger.error(error);
    message.error($t('common.generateFailed'));
  }
}

async function handleBatchGenerate() {
  if (selectedTables.value.length === 0) {
    message.warning($t('common.selectGenerateData'));
    return;
  }

  try {
    message.info($t('common.generating'));
    const response = await generateCode({
      ids: selectedTables.value.join(','),
    });
    downloadResponseBlob({ data: response as unknown as Blob }, `code_batch_${Date.now()}.zip`);
    message.success($t('common.generateSuccess'));
  } catch (error) {
    logger.error(error);
    message.error($t('common.generateFailed'));
  }
}

async function handleDelete(row: CodeListItem) {
  try {
    await deleteCode([row.id]);
    message.success($t('common.deleteSuccess'));
    await fetchTableData();
  } catch (error) {
    logger.error(error);
    message.error($t('common.deleteFailed'));
  }
}

function handleSelectChangeFn(keys: Array<number | string>) {
  handleSelectChange(keys);
  selectedTables.value = toIds(keys);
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
  document.addEventListener('fullscreenchange', handleFullscreenChange);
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
          <div class="grid w-full grid-cols-1 gap-x-4 gap-y-3 sm:grid-cols-2 xl:grid-cols-3">
            <FormItem :label="$t('system.code.tableName')" name="table_name">
              <Input
                v-model="searchForm.table_name"
                :placeholder="$t('ui.placeholder.inputField', [$t('system.code.tableName')])"
                clearable
                @enter="handleSearch"
              />
            </FormItem>
            <FormItem :label="$t('system.code.genType')" name="type">
              <Select
                v-model="searchForm.type"
                :options="generateTypeOptions"
                :placeholder="$t('ui.placeholder.selectField', [$t('system.code.genType')])"
                clearable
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
        <div class="mb-3 flex items-center justify-between">
          <Space>
            <Button theme="primary" @click="handleOpenLoadTable">
              <template #icon><ExportIcon /></template>
              {{ $t('system.code.loadTable') }}
            </Button>
            <Button
              theme="primary"
              variant="outline"
              :disabled="selectedTables.length === 0"
              @click="handleBatchGenerate"
            >
              <template #icon><CodeIcon /></template>
              {{ $t('system.code.batchGenerate') }}<template v-if="selectedTables.length > 0"> ({{ selectedTables.length }})</template>
            </Button>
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
              :show-recycle-bin="false"
              @refresh="fetchTableData"
            />
          </div>
        </div>

        <Table
          v-model:display-columns="displayColumns"
          :columns="columns"
          :data="tableData"
          :loading="loading"
          :pagination="pagination"
          :selected-row-keys="selectedRowKeys"
          row-key="id"
          hover
          @page-change="handlePageChange"
          @select-change="handleSelectChangeFn"
        >
          <template #type="{ row }">
            <Tag :theme="row?.type === 'single' ? 'primary' : 'warning'" variant="light">
              {{ row?.type === 'single' ? $t('system.code.singleCrud') : $t('system.code.treeCrud') }}
            </Tag>
          </template>

          <template #action="{ row }">
            <div class="flex items-center justify-center gap-1">
              <Button
                size="small"
                theme="default"
                variant="text"
                @click="handleOpenPreview(row)"
              >
                <template #icon><BrowseIcon /></template>
                {{ $t('common.preview') }}
              </Button>
              <Button
                size="small"
                theme="primary"
                variant="text"
                @click="handleOpenEdit(row)"
              >
                <template #icon><EditIcon /></template>
                {{ $t('common.edit') }}
              </Button>
              <Dropdown
                :options="[
                  { content: $t('common.generate'), value: 'generate' },
                  { content: $t('common.sync'), value: 'sync' },
                  { content: $t('common.delete'), value: 'delete', theme: 'error' },
                ]"
                @click="(item) => handleCodeRowAction(item as { value?: string | number }, row)"
              >
                <Button size="small" theme="default" variant="text">
                  <template #icon><MoreIcon /></template>
                  {{ $t('common.more') }}
                </Button>
              </Dropdown>
            </div>
          </template>
        </Table>
      </div>
    </div>

    <LoadTable ref="loadTableRef" @success="handleSuccess" />
    <Preview ref="previewRef" />
    <EditInfo ref="editInfoRef" @success="handleSuccess" />
  </Page>
</template>

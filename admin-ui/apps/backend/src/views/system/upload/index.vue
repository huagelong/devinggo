<script lang="ts" setup>
import CrudFilterActions from '#/components/crud/crud-filter-actions.vue';

import CrudTopScrollbar from '#/components/crud/crud-top-scrollbar.vue';

import type { UploadTreeItem } from './model';

import { computed, onMounted, ref } from 'vue';

import { Page } from '@vben/common-ui';
import { $t } from '@vben/locales';

import { uploadFileFromFileApi } from '#/api/system/upload';
import { logger } from '#/utils/logger';
import CrudListTitle from '#/components/crud/crud-list-title.vue';
import CrudToolbar from '#/components/crud/crud-toolbar.vue';

import {
  DeleteIcon,
  UploadIcon,
} from '#/components/icons';
import {
  Button,
  DateRangePicker,
  Form,
  FormItem,
  Input,
  MessagePlugin,
  Popconfirm,
  Select,
  Space,
  Table,
  Tag,
  Tree,
  Upload,
} from 'tdesign-vue-next';

import type { UploadTableColumn } from './model';
import {
  createUploadColumnOptions,
  createUploadTableColumns,
  defaultUploadTreeData,
} from './schemas';
import { useUploadCrud } from './use-upload-crud';

defineOptions({ name: 'SystemUpload' });

const selectedTreeKey = ref<string[]>(['all']);
const treeData = ref<UploadTreeItem[]>(defaultUploadTreeData);
const uploadingFiles = ref(0);

const storageModeOptions = computed(() => [
  { label: $t('common.local'), value: 1 },
  { label: $t('common.cloudStorage'), value: 2 },
]);

const columns: UploadTableColumn[] = createUploadTableColumns();
const columnOptions = createUploadColumnOptions(columns);
const allColumnKeys = columnOptions.map((item) => item.value);
const visibleColumns = ref<string[]>(
  allColumnKeys.filter((key) => key !== 'storage_path')
);

const displayColumns = computed({
  get: () => ['row-select', ...visibleColumns.value, 'action'],
  set: (value: string[]) => {
    visibleColumns.value = value.filter(
      (item) => item !== 'row-select' && item !== 'action',
    );
  },
});

const {
  fetchTableData,
  handleBatchDelete,
  handleDownload,
  handlePageChange,
  handleReset,
  handleSearch,
  handleSelectChange,
  loading,
  pagination,
  searchForm,
  selectedRowKeys,
  tableData,
} = useUploadCrud();

function handleTreeChange(value: Array<string | number>) {
  const keys = value.map((item) => String(item));
  selectedTreeKey.value = keys.length > 0 ? keys : ['all'];
  const key = selectedTreeKey.value[0];
  if (key === 'all') {
    searchForm.mime_type = '';
  } else {
    searchForm.mime_type = key ?? '';
  }
  handleSearch();
}

async function handleUpload(file: File) {
  uploadingFiles.value++;
  try {
    await uploadFileFromFileApi(file);
    MessagePlugin.success($t('common.uploadSuccess'));
    await fetchTableData();
  } catch (error) {
    if (import.meta.env.DEV) {
      logger.error(error);
    }
    MessagePlugin.error($t('common.uploadFailed'));
  } finally {
    uploadingFiles.value--;
  }
}

function getStorageModeText(mode?: number) {
  return mode === 1 ? $t('common.local') : $t('common.cloudStorage');
}



onMounted(() => {
  void fetchTableData();
});


</script>

<template>
  <Page auto-content-height>
    <div class="dg-crud-split">
      <!-- Left Tree Panel -->
      <div class="dg-side-panel flex w-56 flex-shrink-0 flex-col">
        <div class="border-b border-border px-4 py-3 text-sm font-semibold text-foreground">
          {{ $t('system.upload.fileType') }}
        </div>
        <div class="min-h-0 flex-1 overflow-auto p-3">
          <Tree
            v-model:value="selectedTreeKey"
            :data="treeData"
            hover
            expand-all
            @change="handleTreeChange"
          />
        </div>
      </div>

      <!-- Main Content -->
      <div class="dg-crud-sheet dg-list-page h-full">
        <!-- Upload Area -->
        <div class="dg-crud-filter flex items-center gap-4">
          <Upload
            :auto="false"
            :show-upload-progress="true"
            accept="*"
            multiple
            theme="file-input"
            @select-files="(files: any[]) => {
              files.forEach((f: any) => {
                handleUpload(f.raw ?? f);
              });
            }"
          >
            <template #trigger>
              <Button theme="primary">
                <template #icon>
                  <UploadIcon />
                </template>
                {{ $t('common.uploadFile') }}
              </Button>
            </template>
          </Upload>
          <div v-if="uploadingFiles > 0" class="text-sm text-muted-foreground">
            {{ $t('common.uploadingCount', [uploadingFiles]) }}
          </div>
        </div>

        <!-- Search Form -->
        <div class="dg-crud-filter">
          <Form :colon="false" :data="searchForm" label-width="80px" layout="inline">
            <div class="grid w-full grid-cols-1 gap-x-4 gap-y-3 sm:grid-cols-2 xl:grid-cols-4">
              <FormItem :label="$t('system.upload.fileName')" name="origin_name">
                <Input
                  v-model="searchForm.origin_name"
                  :placeholder="$t('ui.placeholder.inputField', [$t('system.upload.fileName')])"
                  clearable
                  @enter="handleSearch"
                />
              </FormItem>
              <FormItem :label="$t('system.upload.storageMode')" name="storage_mode">
                <Select
                  v-model="searchForm.storage_mode"
                  :options="storageModeOptions"
                  :placeholder="$t('ui.placeholder.selectField', [$t('system.upload.storageMode')])"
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
            </div>
            <CrudFilterActions>
              <Button theme="default" @click="handleReset">{{ $t('common.reset') }}</Button>
              <Button theme="primary" @click="handleSearch">
                {{ $t('common.search') }}
              </Button>
            </CrudFilterActions>
          </Form>
        </div>

        <!-- Table Area -->
        <div class="dg-crud-body">
          <div class="dg-grid-toolbar">
            <CrudListTitle />
            <Space>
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
            </Space>

            <div class="flex items-center gap-2">

              <CrudToolbar
                v-model="visibleColumns"
                :column-options="columnOptions"
                :show-recycle-bin="false"
                @refresh="fetchTableData"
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
              @page-change="handlePageChange"
              @select-change="handleSelectChange"
            >
              <template #storage_mode="{ row }">
                <Tag :theme="row?.storage_mode === 1 ? 'primary' : 'warning'" variant="light">
                  {{ getStorageModeText(row?.storage_mode) }}
                </Tag>
              </template>

              <template #action="{ row }">
                <Button
                  size="small"
                  theme="primary"
                  variant="text"
                  @click="handleDownload(row)"
                >
                  {{ $t('common.download') }}
                </Button>
              </template>
              <template #topContent><CrudTopScrollbar /></template>
            </Table>
          </div>
        </div>
      </div>
    </div>
  </Page>
</template>

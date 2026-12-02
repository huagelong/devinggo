<script lang="ts" setup>
import type { AttachmentListItem, AttachmentTreeItem } from './model';

import { computed, onMounted, onUnmounted, ref } from 'vue';

import { $t } from '@vben/locales';
import { Page } from '@vben/common-ui';

import { message } from '#/adapter/tdesign';
import {
  deleteAttachment,
  realDeleteAttachment,
  recoveryAttachment,
} from '#/api/system/attachment';
import { getDictList } from '#/api/system/dict';
import type { DictApi } from '#/api/system/dict';
import { logger } from '#/utils/logger';
import CrudRecycleBanner from '#/components/crud/crud-recycle-banner.vue';
import CrudToolbar from '#/components/crud/crud-toolbar.vue';

import {
  AppIcon,
  DeleteIcon,
  FolderIcon,
  FolderZipIcon,
  FullscreenExitIcon,
  FullscreenIcon,
  ImageIcon,
  FileIcon,
  MusicIcon,
  SearchIcon,
  VideoIcon,
} from '#/components/icons';
import {
  Button,
  DateRangePicker,
  Form,
  FormItem,
  ImageViewer,
  Input,
  Pagination,
  Popconfirm,
  Select,
  Space,
  Table,
  Tag,
  Tooltip,
  Tree,
} from 'tdesign-vue-next';

import type { AttachmentTableColumn } from './model';
import {
  createAttachmentColumnOptions,
  createAttachmentTableColumns,
} from './schemas';
import { useAttachmentCrud } from './use-attachment-crud';

defineOptions({ name: 'SystemAttachment' });

const tableContainerRef = ref<HTMLElement>();
const isFullscreen = ref(false);

const viewMode = ref<'list' | 'window'>('list');
const selectedTreeKey = ref<string[]>(['all']);

// Dict data
const storageModeDictOptions = ref<DictApi.Item[]>([]);
const resourceTypeDictOptions = ref<DictApi.Item[]>([]);

// Tree data from dict
const treeData = computed<AttachmentTreeItem[]>(() => {
  const items = resourceTypeDictOptions.value.map((item) => ({
    title: item.title,
    key: String(item.key),
    icon: getResourceTypeIcon(String(item.key)),
  }));
  return [
    { title: $t('system.attachment.filterAll'), key: 'all', icon: 'folder' },
    ...items,
  ];
});

function getResourceTypeIcon(key: string): string {
  const iconMap: Record<string, string> = {
    image: 'image',
    document: 'file',
    audio: 'music',
    video: 'video',
    archive: 'folder-zip',
  };
  return iconMap[key] || 'file';
}

// Tree search
const treeSearchKeyword = ref('');
const filteredTreeData = computed(() => {
  if (!treeSearchKeyword.value) return treeData.value;
  const keyword = treeSearchKeyword.value.toLowerCase();
  return treeData.value.filter((item) =>
    item.title.toLowerCase().includes(keyword),
  );
});

const columns: AttachmentTableColumn[] = createAttachmentTableColumns();
const columnOptions = createAttachmentColumnOptions(columns);
const allColumnKeys = columnOptions.map((item) => item.value);
const visibleColumns = ref<string[]>(
  allColumnKeys.filter((key) => key !== 'url')
);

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
} = useAttachmentCrud();

function toIds(keys: Array<number | string>) {
  return keys.map((key) => Number(key));
}

function handleTreeClick(context: { node?: { value?: string | number } }) {
  const key = String(context?.node?.value ?? 'all');
  if (selectedTreeKey.value[0] === key) {
    return;
  }
  selectedTreeKey.value = [key];
  searchForm.mime_type = key === 'all' ? undefined : key;
  handleSearch();
}

function renderTreeIcon(node: AttachmentTreeItem) {
  switch (node.icon) {
    case 'image':
      return ImageIcon;
    case 'video':
      return VideoIcon;
    case 'music':
      return MusicIcon;
    case 'folder-zip':
      return FolderZipIcon;
    case 'file':
      return FileIcon;
    case 'folder':
    default:
      return FolderIcon;
  }
}

function handleDownload(row: AttachmentListItem) {
  const link = document.createElement('a');
  link.href = row.url;
  link.download = row.origin_name;
  link.target = '_blank';
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
  message.success($t('system.attachment.downloadFile', [row.origin_name]));
}

async function handleDelete(row: AttachmentListItem) {
  try {
    await (isRecycleBin.value
      ? realDeleteAttachment([row.id])
      : deleteAttachment([row.id]));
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
    await (isRecycleBin.value
      ? realDeleteAttachment(ids)
      : deleteAttachment(ids));
    message.success($t('common.operationSuccess'));
    clearSelectedRowKeys();
    await fetchTableData();
  } catch (error) {
    logger.error(error);
    message.error($t('common.batchDeleteFailed'));
  }
}

async function handleRecovery(row: AttachmentListItem) {
  try {
    await recoveryAttachment([row.id]);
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
    await recoveryAttachment(ids);
    message.success($t('common.recoverySuccess'));
    clearSelectedRowKeys();
    await fetchTableData();
  } catch (error) {
    logger.error(error);
    message.error($t('common.batchRecoveryFailed'));
  }
}

function switchViewMode() {
  viewMode.value = viewMode.value === 'list' ? 'window' : 'list';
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

function isImageType(mimeType: string, originName?: string): boolean {
  if (mimeType && /^image\//.test(mimeType)) {
    return true;
  }
  // Fallback: check file extension from origin_name
  if (originName) {
    const ext = originName.split('.').pop()?.toLowerCase();
    return ['jpg', 'jpeg', 'png', 'gif', 'bmp', 'webp', 'svg', 'ico'].includes(ext || '');
  }
  return false;
}

// Image preview
const previewVisible = ref(false);
const previewImageUrl = ref('');

function handlePreviewImage(url: string) {
  previewImageUrl.value = url;
  previewVisible.value = true;
}

function handlePreview(row: AttachmentListItem) {
  if (isImageType(row.mime_type, row.origin_name)) {
    handlePreviewImage(row.url);
  } else {
    window.open(row.url, '_blank');
  }
}

function getFileExtension(mimeType: string, originName?: string): string {
  const map: Record<string, string> = {
    'application/pdf': 'PDF',
    'application/zip': 'ZIP',
    'application/x-rar': 'RAR',
    'text/plain': 'TXT',
    'application/vnd.ms-excel': 'XLS',
    'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet': 'XLSX',
  };
  if (mimeType) {
    return map[mimeType] || mimeType.split('/')[1]?.toUpperCase() || 'FILE';
  }
  // Fallback: extract extension from origin_name
  if (originName) {
    const ext = originName.split('.').pop()?.toUpperCase();
    return ext || 'FILE';
  }
  return 'FILE';
}

async function loadDictData() {
  try {
    const [storageModes, resourceTypes] = await Promise.all([
      getDictList('upload_mode'),
      getDictList('attachment_type'),
    ]);
    storageModeDictOptions.value = storageModes;
    resourceTypeDictOptions.value = resourceTypes;
  } catch (error) {
    logger.error(error);
  }
}

function getStorageModeLabel(mode: number): string {
  const item = storageModeDictOptions.value.find(
    (opt) => Number(opt.key) === mode,
  );
  return item?.title || String(mode);
}

onMounted(() => {
  document.addEventListener('fullscreenchange', handleFullscreenChange);
  void loadDictData();
  void fetchTableData();
});

onUnmounted(() => {
  document.removeEventListener('fullscreenchange', handleFullscreenChange);
});
</script>

<template>
  <Page auto-content-height>
    <div class="flex h-full min-w-0 gap-4">
      <!-- Left Tree Panel -->
      <div class="dg-side-panel flex w-56 flex-shrink-0 flex-col">
        <div class="border-b border-border px-4 py-3 text-sm font-semibold text-foreground">
          {{ $t('system.attachment.resourceType') }}
        </div>
        <div class="flex min-h-0 flex-1 flex-col gap-2.5 p-3">
          <Input
            v-model="treeSearchKeyword"
            :placeholder="$t('ui.placeholder.search')"
            clearable
          >
            <template #prefix-icon>
              <SearchIcon />
            </template>
          </Input>
          <div class="min-h-0 flex-1 overflow-auto">
            <Tree
              v-model:value="selectedTreeKey"
              :data="filteredTreeData"
              :keys="{ value: 'key', label: 'title', children: 'children' }"
              activable
              hover
              expand-all
              @click="handleTreeClick"
            >
              <template #icon="{ node }">
                <component :is="renderTreeIcon(node.data)" />
              </template>
            </Tree>
          </div>
        </div>
      </div>

      <!-- Main Content -->
      <div ref="tableContainerRef" class="dg-crud-sheet h-full">
        <div class="dg-crud-filter">
          <Form :colon="false" :data="searchForm" label-width="80px" layout="inline">
            <div class="grid w-full grid-cols-1 gap-x-5 gap-y-3 sm:grid-cols-2">
              <FormItem :label="$t('system.attachment.originName')" name="origin_name">
                <Input
                  v-model="searchForm.origin_name"
                  :placeholder="$t('ui.placeholder.inputField', [$t('system.attachment.originName')])"
                  clearable
                  @enter="handleSearch"
                />
              </FormItem>
              <FormItem :label="$t('system.attachment.storageMode')" name="storage_mode">
                <Select
                  v-model="searchForm.storage_mode"
                  :options="storageModeDictOptions.map((item) => ({ label: item.title, value: Number(item.key) }))"
                  :placeholder="$t('ui.placeholder.selectField', [$t('system.attachment.storageMode')])"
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
              <Button
                theme="default"
                variant="outline"
                @click="switchViewMode"
              >
                <template #icon>
                  <AppIcon />
                </template>
                {{ viewMode === 'list' ? $t('system.attachment.windowMode') : $t('system.attachment.listMode') }}
              </Button>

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

          <!-- List View -->
          <div v-if="viewMode === 'list'" class="min-h-0 min-w-0 flex-1 overflow-auto">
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
            <template #url="{ row }">
              <div class="flex items-center justify-center">
                <img
                  v-if="isImageType(row?.mime_type, row?.origin_name)"
                  :src="row?.url"
                  :alt="row?.origin_name"
                  class="h-10 w-10 cursor-zoom-in rounded object-cover transition hover:opacity-80"
                  @click="handlePreviewImage(row?.url)"
                />
                <Tag v-else theme="default" variant="light">
                  {{ getFileExtension(row?.mime_type, row?.origin_name) }}
                </Tag>
              </div>
            </template>

            <template #storage_mode="{ row }">
              <Tag theme="primary" variant="light">
                {{ getStorageModeLabel(row?.storage_mode) }}
              </Tag>
            </template>

            <template #action="{ row }">
              <div class="flex items-center justify-center gap-1">
                <template v-if="!isRecycleBin">
                  <Button
                    size="small"
                    theme="primary"
                    variant="text"
                    @click="handleDownload(row)"
                  >
                    {{ $t('common.download') }}
                  </Button>
                  <Popconfirm
                    :content="$t('common.deleteItemConfirm', [row?.origin_name])"
                    theme="danger"
                    @confirm="handleDelete(row)"
                  >
                    <Button size="small" theme="danger" variant="text">
                      {{ $t('common.delete') }}
                    </Button>
                  </Popconfirm>
                </template>
                <template v-else>
                  <Popconfirm
                    :content="$t('common.recoveryItemConfirm', [row?.origin_name])"
                    @confirm="handleRecovery(row)"
                  >
                    <Button size="small" theme="primary" variant="text">
                      {{ $t('common.recovery') }}
                    </Button>
                  </Popconfirm>
                  <Popconfirm
                    :content="$t('common.permanentDeleteItemConfirm', [row?.origin_name])"
                    theme="danger"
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

          <!-- Window View (Gallery) -->
          <div v-else class="flex min-h-0 flex-1 flex-col">
            <div class="min-h-0 flex-1 overflow-auto">
              <div
                v-if="tableData.length === 0"
                class="flex h-48 items-center justify-center text-sm text-muted-foreground"
              >
                {{ $t('common.noData') }}
              </div>
              <div v-else class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
                <div
                  v-for="row in tableData"
                  :key="row.id"
                  class="flex flex-col rounded-md border border-border bg-card p-2 transition hover:border-primary/60"
                >
                  <div class="flex h-32 items-center justify-center overflow-hidden rounded bg-muted/50">
                    <img
                      v-if="isImageType(row.mime_type, row.origin_name)"
                      :src="row.url"
                      :alt="row.origin_name"
                      class="max-h-full max-w-full cursor-zoom-in object-contain"
                      @click="handlePreviewImage(row.url)"
                    />
                    <Tag v-else theme="default" size="large">
                      {{ getFileExtension(row.mime_type, row.origin_name) }}
                    </Tag>
                  </div>
                  <div class="mt-2 text-sm">
                    <div class="truncate text-foreground" :title="row.origin_name">
                      {{ row.origin_name }}
                    </div>
                    <div class="text-xs text-muted-foreground">{{ row.size_info }}</div>
                  </div>
                  <div class="mt-2 flex flex-wrap items-center justify-end gap-1 border-t border-border pt-2">
                    <template v-if="!isRecycleBin">
                      <Button
                        size="small"
                        theme="default"
                        variant="text"
                        @click="handlePreview(row)"
                      >
                        {{ $t('common.preview') }}
                      </Button>
                      <Button
                        size="small"
                        theme="primary"
                        variant="text"
                        @click="handleDownload(row)"
                      >
                        {{ $t('common.download') }}
                      </Button>
                      <Popconfirm
                        :content="$t('common.deleteItemConfirm', [row.origin_name])"
                        theme="danger"
                        @confirm="handleDelete(row)"
                      >
                        <Button size="small" theme="danger" variant="text">
                          {{ $t('common.delete') }}
                        </Button>
                      </Popconfirm>
                    </template>
                    <template v-else>
                      <Popconfirm
                        :content="$t('common.recoveryItemConfirm', [row.origin_name])"
                        @confirm="handleRecovery(row)"
                      >
                        <Button size="small" theme="primary" variant="text">
                          {{ $t('common.recovery') }}
                        </Button>
                      </Popconfirm>
                      <Popconfirm
                        :content="$t('common.permanentDeleteItemConfirm', [row.origin_name])"
                        theme="danger"
                        @confirm="handleDelete(row)"
                      >
                        <Button size="small" theme="danger" variant="text">
                          {{ $t('common.permanentDelete') }}
                        </Button>
                      </Popconfirm>
                    </template>
                  </div>
                </div>
              </div>
            </div>
            <div class="mt-3 flex justify-end border-t border-border pt-3">
              <Pagination
                :current="pagination.current"
                :page-size="pagination.pageSize"
                :total="pagination.total"
                @change="handlePageChange"
              />
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Image Preview -->
    <ImageViewer
      v-model:visible="previewVisible"
      :images="[previewImageUrl]"
      :close-on-overlay="true"
    />
  </Page>
</template>

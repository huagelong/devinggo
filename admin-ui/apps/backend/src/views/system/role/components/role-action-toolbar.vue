<script lang="ts" setup>
import { $t } from '@vben/locales';

import {
  AddIcon,
  DeleteIcon,
  FullscreenExitIcon,
  FullscreenIcon,
} from '#/components/icons';
import { Button, Popconfirm, Space, Tooltip } from 'tdesign-vue-next';

import CrudToolbar from '#/components/crud/crud-toolbar.vue';

interface ColumnOption {
  label: string;
  value: string;
}

interface Props {
  isRecycleBin: boolean;
  selectedCount?: number;
  isFullscreen: boolean;
  visibleColumns: string[];
  columnOptions: ColumnOption[];
}

interface Emits {
  (e: 'add'): void;
  (e: 'batch-delete'): void;
  (e: 'batch-recovery'): void;
  (e: 'toggle-fullscreen'): void;
  (e: 'refresh'): void;
  (e: 'toggle-recycle'): void;
  (e: 'update:visibleColumns', value: string[]): void;
}

defineProps<Props>();
const emit = defineEmits<Emits>();

function handleAdd() {
  emit('add');
}

function handleBatchDelete() {
  emit('batch-delete');
}

function handleBatchRecovery() {
  emit('batch-recovery');
}

function handleToggleFullscreen() {
  emit('toggle-fullscreen');
}

function handleRefresh() {
  emit('refresh');
}

function handleToggleRecycle() {
  emit('toggle-recycle');
}

function handleUpdateVisibleColumns(value: string[]) {
  emit('update:visibleColumns', value);
}
</script>

<template>
  <div class="mb-3 flex items-center justify-between">
    <Space>
      <template v-if="!isRecycleBin">
        <Button theme="primary" @click="handleAdd">
          <template #icon><AddIcon /></template>
          {{ $t('common.create') }}
        </Button>
        <Popconfirm
          :content="$t('common.batchDeleteCountConfirm', [selectedCount || 0])"
          :disabled="!selectedCount"
          @confirm="handleBatchDelete"
        >
          <Button
            :disabled="!selectedCount"
            theme="danger"
            variant="outline"
          >
            <template #icon><DeleteIcon /></template>
            {{ $t('common.delete') }}<template v-if="selectedCount"> ({{ selectedCount }})</template>
          </Button>
        </Popconfirm>
      </template>
      <template v-else>
        <Popconfirm
          :content="$t('common.batchRecoveryCountConfirm', [selectedCount || 0])"
          :disabled="!selectedCount"
          @confirm="handleBatchRecovery"
        >
          <Button :disabled="!selectedCount" theme="success">
            {{ $t('common.recovery') }}<template v-if="selectedCount"> ({{ selectedCount }})</template>
          </Button>
        </Popconfirm>
        <Popconfirm
          :content="$t('common.batchPermanentDeleteCountConfirm', [selectedCount || 0])"
          :disabled="!selectedCount"
          @confirm="handleBatchDelete"
        >
          <Button :disabled="!selectedCount" theme="danger">
            {{ $t('common.permanentDelete') }}<template v-if="selectedCount"> ({{ selectedCount }})</template>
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
          @click="handleToggleFullscreen"
        >
          <template #icon>
            <FullscreenExitIcon v-if="isFullscreen" />
            <FullscreenIcon v-else />
          </template>
        </Button>
      </Tooltip>

      <CrudToolbar
        :model-value="visibleColumns"
        :column-options="columnOptions"
        :is-recycle-bin="isRecycleBin"
        @update:model-value="handleUpdateVisibleColumns"
        @refresh="handleRefresh"
        @toggle-recycle="handleToggleRecycle"
      />
    </div>
  </div>
</template>
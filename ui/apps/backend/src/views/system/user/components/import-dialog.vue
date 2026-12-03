<script lang="ts" setup>
import CrudModal from '#/components/crud/crud-modal.vue';
import { $t } from '@vben/locales';

import { DownloadIcon, UploadIcon } from '#/components/icons';
import { Button } from 'tdesign-vue-next';

interface Props {
  visible: boolean;
  importLoading: boolean;
  templateLoading: boolean;
}

interface Emits {
  (e: 'update:visible', value: boolean): void;
  (e: 'download-template'): void;
  (e: 'import'): void;
  (e: 'cancel'): void;
}

defineProps<Props>();
const emit = defineEmits<Emits>();

function handleUpdateVisible(value: boolean) {
  emit('update:visible', value);
}

function handleDownloadTemplate() {
  emit('download-template');
}

function handleImport() {
  emit('import');
}

function handleCancel() {
  emit('cancel');
}
</script>

<template>
  <CrudModal
    :visible="visible"
    class="w-[420px]"
    :title="$t('common.import')"
    @update:visible="handleUpdateVisible"
  >
    <div class="flex flex-col gap-4">
      <p class="text-sm text-text-2">
        {{ $t('common.importDialogDescription') }}
      </p>
      <div class="flex flex-col gap-3">
        <Button
          variant="outline"
          :loading="templateLoading"
          @click="handleDownloadTemplate"
        >
          <template #icon><DownloadIcon /></template>
          {{ $t('common.importTemplate') }}
        </Button>

      </div>
    </div>
    <template #footer>
      <div class="flex justify-end gap-2">
        <Button theme="default" @click="handleCancel">
          {{ $t('common.cancel') }}
        </Button>
        <Button theme="primary" :loading="importLoading" @click="handleImport"><template #icon><UploadIcon /></template>{{ $t('common.import') }}</Button>
      </div>
    </template>
  </CrudModal>
</template>
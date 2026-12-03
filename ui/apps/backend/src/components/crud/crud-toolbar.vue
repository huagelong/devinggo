<script lang="ts" setup>
import type { OptionItem } from '#/types/common';

import { computed, ref } from 'vue';
import { useFullscreen } from '@vueuse/core';

import { $t } from '@vben/locales';

import {
  FullscreenExitIcon,
  FullscreenIcon,
  RecycleBinIcon,
  RefreshIcon,
  RollbackIcon,
  SettingIcon,
} from '#/components/icons';
import { Button, Checkbox, CheckboxGroup, Popup, Tooltip } from 'tdesign-vue-next';

type ColumnOption = OptionItem<string>;

interface Props {
  columnOptions?: ColumnOption[];
  isRecycleBin?: boolean;
  modelValue?: string[];
  showRecycleBin?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  columnOptions: () => [],
  isRecycleBin: false,
  modelValue: () => [],
  showRecycleBin: true,
});

const emit = defineEmits<{
  (e: 'refresh'): void;
  (e: 'toggle-recycle'): void;
  (e: 'update:modelValue', value: string[]): void;
}>();

const tools = ref<HTMLElement>();
const target = computed(() => tools.value?.closest<HTMLElement>('.dg-table-frame, .dg-crud-sheet'));
const { isFullscreen, toggle } = useFullscreen(target);

function popupContainer() {
  return document.fullscreenElement as HTMLElement || document.body;
}

const selectedColumns = computed({
  get: () => props.modelValue || [],
  set: (value: string[]) => {
    emit('update:modelValue', value);
  },
});

const allColumnKeys = computed(() =>
  (props.columnOptions || []).map((item) => item.value),
);

const isAllSelected = computed(
  () =>
    selectedColumns.value.length > 0 &&
    selectedColumns.value.length === allColumnKeys.value.length,
);

const isIndeterminate = computed(
  () =>
    selectedColumns.value.length > 0 &&
    selectedColumns.value.length < allColumnKeys.value.length,
);

function toggleSelectAll(checked: boolean) {
  emit('update:modelValue', checked ? [...allColumnKeys.value] : []);
}

function handleSelectAllChange(value: unknown) {
  toggleSelectAll(Boolean(value));
}
</script>

<template>
  <div ref="tools" class="dg-table-tools flex items-center gap-2">
    <Tooltip :content="isFullscreen ? $t('common.exitFullscreen') : $t('common.fullscreen')">
      <Button shape="square" variant="outline" :aria-label="isFullscreen ? $t('common.exitFullscreen') : $t('common.fullscreen')" @click="toggle()">
        <template #icon><FullscreenExitIcon v-if="isFullscreen" /><FullscreenIcon v-else /></template>
      </Button>
    </Tooltip>
    <Tooltip :content="$t('common.refresh')">
      <Button
        :aria-label="$t('common.refresh')"
        shape="square"
        variant="outline"
        @click="emit('refresh')"
      >
        <template #icon><RefreshIcon /></template>
      </Button>
    </Tooltip>

    <Tooltip
      v-if="showRecycleBin"
      :content="isRecycleBin ? $t('common.backToList') : $t('common.viewRecycleBin')"
    >
      <Button
        :aria-label="isRecycleBin ? $t('common.backToList') : $t('common.viewRecycleBin')"
        :theme="isRecycleBin ? 'warning' : 'default'"
        :variant="isRecycleBin ? 'base' : 'outline'"
        shape="square"
        @click="emit('toggle-recycle')"
      >
        <template #icon>
          <RollbackIcon v-if="isRecycleBin" />
          <RecycleBinIcon v-else />
        </template>
      </Button>
    </Tooltip>

    <Tooltip v-if="columnOptions.length > 0" :content="$t('common.columnConfig')">
      <Popup :attach="popupContainer" placement="bottom-right" trigger="click">
        <Button
          :aria-label="$t('common.columnConfig')"
          shape="square"
          variant="outline"
        >
          <template #icon><SettingIcon /></template>
        </Button>

        <template #content>
          <div class="min-w-[140px] p-3">
            <Checkbox
              :checked="isAllSelected"
              :indeterminate="isIndeterminate"
              @change="handleSelectAllChange"
            >
              {{ $t('common.selectAll') }}
            </Checkbox>
            <div class="my-2 h-px bg-border" />
            <CheckboxGroup
              v-model="selectedColumns"
              :options="columnOptions"
              layout="vertical"
            />
          </div>
        </template>
      </Popup>
    </Tooltip>
  </div>
</template>

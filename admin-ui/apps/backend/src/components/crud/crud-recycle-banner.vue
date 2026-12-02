<script lang="ts" setup>
import { $t } from '@vben/locales';

import { ErrorCircleFilledIcon, RollbackIcon } from '#/components/icons';
import { Button } from 'tdesign-vue-next';

interface Props {
  visible: boolean;
}

defineProps<Props>();

const emit = defineEmits<{
  (e: 'exit'): void;
}>();
</script>

<template>
  <div
    v-if="visible"
    role="status"
    aria-live="polite"
    class="mb-3 flex flex-wrap items-center justify-between gap-2 rounded-md border border-amber-500/40 bg-amber-500/10 px-3 py-2 text-sm text-amber-700 dark:text-amber-300"
  >
    <div class="flex items-center gap-2">
      <ErrorCircleFilledIcon class="shrink-0 text-amber-500" />
      <span class="font-medium">{{ $t('common.recycleBinBanner') }}</span>
    </div>
    <Button
      size="small"
      theme="warning"
      variant="outline"
      @click="emit('exit')"
    >
      <template #icon><RollbackIcon /></template>
      {{ $t('common.backToList') }}
    </Button>
  </div>
</template>

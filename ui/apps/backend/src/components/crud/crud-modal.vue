<script setup lang="ts">
import { watch } from 'vue';
import { useVbenModal } from '@vben/common-ui';

const props = withDefaults(defineProps<{
  visible: boolean;
  title: string;
  confirmText?: string;
  confirmDisabled?: boolean;
  confirmLoading?: boolean;
  showConfirmButton?: boolean;
}>(), { showConfirmButton: true });
const emit = defineEmits<{
  'update:visible': [boolean];
  confirm: [];
}>();
const [Modal, api] = useVbenModal({
  destroyOnClose: true,
  onOpenChange(open) {
    if (open !== props.visible) emit('update:visible', open);
  },
  onConfirm: () => emit('confirm'),
});
watch(() => props.visible, open => {
  if (open) api.open();
  else void api.close();
}, { immediate: true });
</script>

<template>
  <Modal class="max-w-[94vw]" :title="title" :confirm-text="confirmText"
    :confirm-disabled="confirmDisabled" :confirm-loading="confirmLoading" :show-confirm-button="showConfirmButton">
    <slot />
    <template v-if="$slots.footer" #footer><slot name="footer" /></template>
  </Modal>
</template>

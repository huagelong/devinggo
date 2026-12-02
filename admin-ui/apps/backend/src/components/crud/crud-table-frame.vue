<script setup lang="ts" generic="C extends { colKey?: string; title?: unknown }">
import { computed, ref } from 'vue';
import CrudToolbar from './crud-toolbar.vue';

const props = defineProps<{ columns: C[] }>();
const emit = defineEmits<{ refresh: [] }>();
const hidden = ref<string[]>([]);
const options = computed(() => props.columns.flatMap(({ colKey, title }) =>
  colKey && typeof title === 'string' && title ? [{ label: title, value: colKey }] : [],
));
const selected = computed({
  get: () => options.value.map(({ value }) => value).filter(key => !hidden.value.includes(key)),
  set: (keys: string[]) => { hidden.value = options.value.map(({ value }) => value).filter(key => !keys.includes(key)); },
});
const visible = computed(() => props.columns.filter(column => !column.colKey || !hidden.value.includes(column.colKey)));
</script>

<template>
  <div class="dg-table-frame min-w-0 bg-card">
    <div class="mb-2 flex justify-end">
      <CrudToolbar v-model="selected" :column-options="options" :show-recycle-bin="false" @refresh="emit('refresh')" />
    </div>
    <slot :columns="visible" />
  </div>
</template>

<style scoped>
.dg-table-frame:fullscreen { overflow: auto; padding: 16px; }
</style>

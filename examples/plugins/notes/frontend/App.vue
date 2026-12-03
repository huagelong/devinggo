<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { callPlugin } from './api';

const rows = ref<{id:number; text:string}[]>();
const failure = ref('');
const characters = computed(() => rows.value?.reduce((sum, row) => sum + Array.from(row.text).length, 0));
onMounted(async () => {
  try { rows.value = await callPlugin('read'); }
  catch (error) { failure.value = String(error); }
});
</script>
<template>
  <p v-if="failure" role="alert">{{ failure }}</p>
  <dl v-else-if="rows"><div><dt>记录数</dt><dd>{{ rows.length }}</dd></div><div><dt>内容总字数</dt><dd>{{ characters }}</dd></div></dl>
  <p v-else role="status">正在读取统计…</p>
</template>
<style scoped>
dl { display:flex; gap:3rem; margin:1rem; font:14px/1.5 system-ui,sans-serif } dt { color:#4e5969 } dd { font-size:24px; margin:4px 0; font-variant-numeric:tabular-nums }
</style>

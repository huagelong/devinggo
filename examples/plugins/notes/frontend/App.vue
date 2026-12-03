<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import Button from 'tdesign-vue-next/es/button';
import 'tdesign-vue-next/es/button/style/index.css';
import { callPlugin } from './api';

interface Note { id: number; text: string }
const rows = ref<Note[]>([]);
const filter = ref('');
const filtered = computed(() => rows.value.filter(note => note.text.includes(filter.value.trim())));
const editing = ref<number | null>(null);
const text = ref('');
const deleting = ref<number | null>(null);
const busy = ref(false);
const error = ref('');
async function load(action: 'read' | 'write' = 'read', input: unknown = null) {
  if (busy.value) return;
  busy.value = true;
  error.value = '';
  try {
    rows.value = await callPlugin<Note[]>(action, input);
    editing.value = null;
    deleting.value = null;
  } catch (cause) {
    error.value = String(cause);
  } finally { busy.value = false; }
}
function edit(note?: Note) {
  editing.value = note?.id ?? 0;
  text.value = note?.text ?? '';
  deleting.value = null;
}
function save() {
  if (text.value.trim()) void load('write', {op: editing.value ? 'update' : 'create', id: editing.value, text: text.value});
}
onMounted(() => load());
</script>
<template>
  <main>
    <header><label>笔记内容 <input v-model="filter" type="search" placeholder="搜索笔记" /></label></header>
    <section aria-label="个人笔记">
      <nav><Button theme="primary" :disabled="busy" @click="edit()">新增笔记</Button><Button variant="outline" :disabled="busy" @click="load()">刷新</Button></nav>
      <div v-if="editing !== null" class="editor" role="group" aria-label="编辑笔记">
        <label>内容 <input v-model="text" maxlength="1024" @keydown.enter.prevent="!$event.isComposing && save()" /></label>
        <Button theme="primary" @click="save" :disabled="busy || !text.trim()">保存</Button>
        <Button :disabled="busy" @click="editing = null">取消</Button>
      </div>
      <p v-if="error" role="alert">{{ error }}</p>
      <table><thead><tr><th>ID</th><th>笔记内容</th><th>操作</th></tr></thead>
        <tbody><tr v-for="note in filtered" :key="note.id"><td>{{ note.id }}</td><td>{{ note.text }}</td><td>
          <template v-if="deleting === note.id"><Button theme="danger" :disabled="busy" @click="load('write', {op:'delete', id:note.id})">确认删除</Button><Button :disabled="busy" @click="deleting = null">取消</Button></template>
          <template v-else><Button variant="text" :disabled="busy" @click="edit(note)">编辑</Button><Button theme="danger" variant="text" :disabled="busy" @click="deleting = note.id">删除</Button></template>
        </td></tr></tbody>
      </table>
      <p v-if="!filtered.length" role="status">{{ busy ? '加载中…' : filter ? '没有匹配的笔记' : '暂无笔记' }}</p>
    </section>
  </main>
</template>
<style>
:root {font: 14px/1.5 Inter,system-ui,sans-serif;color:#1d2129;--td-brand-color:#165dff;--td-brand-color-hover:#4080ff;--td-text-color-primary:#1d2129;--td-text-color-anti:#fff;--td-error-color:#d43030;--td-component-size-m:32px;--td-radius-default:4px;--td-font-body-medium:14px/22px system-ui;--td-comp-paddingLR-m:12px;--td-component-border:#c9cdd4}
body {margin:0} header, section {padding:16px} header {border-bottom:1px solid #e5e7eb} nav,.editor {display:flex;flex-wrap:wrap;gap:8px;align-items:center;margin-bottom:12px} nav {justify-content:space-between} input {font:inherit;padding:5px 8px;border:1px solid #c9cdd4;border-radius:4px} table {width:100%;border-collapse:collapse} th,td {padding:8px;text-align:left;border-bottom:1px solid #e5e7eb;overflow-wrap:anywhere} th {background:#f5f6f8} td:last-child {width:155px} [role=alert] {color:#b42318}
</style>

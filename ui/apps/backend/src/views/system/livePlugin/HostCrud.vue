<script setup lang="ts">
import CrudModal from '#/components/crud/crud-modal.vue';
import { rowSelectionColumn } from '#/components/crud/row-selection';
import { computed, onMounted, ref } from 'vue';
import { $t } from '@vben/locales';
import { Button, EnhancedTable as Table, Form, FormItem, Input, Popconfirm, Space } from 'tdesign-vue-next';
import { AddIcon, DeleteIcon, EditIcon } from '#/components/icons';
import CrudFilterActions from '#/components/crud/crud-filter-actions.vue';
import CrudToolbar from '#/components/crud/crud-toolbar.vue';
import CrudTopScrollbar from '#/components/crud/crud-top-scrollbar.vue';
import { callLiveModule } from '#/api/system/live-plugin';
import CustomContent from './CustomContent.vue';
import type { CrudSchema } from './schema';

type Row = {id:number} & Record<string,unknown>;
const props = defineProps<{id:string; version:number; title:string; html:string; schema:CrudSchema}>();
const columns = computed(() => [
  {colKey:'id',title:'ID',width:90},
  ...props.schema.fields.map(f=>({colKey:f.key,title:f.label})),
  {colKey:'action',title:$t('system.livePlugin.actions'),width:180},
]);
const columnOptions = computed(()=>columns.value.map(c=>({value:c.colKey,label:c.title})));
const visible = ref(columns.value.map(c=>c.colKey));
const filters = ref<Record<string,string>>({});
const applied = ref<Record<string,string>>({});
const rows = ref<Row[]>([]);
const page = ref(1);
const pageSize = ref(10);
const filtered = computed(()=>rows.value.filter(row=>Object.entries(applied.value).every(([key,value])=>String(row[key]??'').includes(value.trim()))));
const editor = ref(false);
const custom = ref(false);
const editing = ref<number>();
const draft = ref<Record<string,string>>({});
const valid = computed(()=>props.schema.fields.every(f=>!f.required || draft.value[f.key]?.trim()));
const busy = ref(false);
const error = ref('');
function call(action:'read'|'write',input:unknown) { return callLiveModule(props.id,props.version,action,input); }
async function request(action:'read'|'write'='read',input:unknown=null) {
  if (busy.value) return false;
  busy.value=true;
  error.value='';
  try {
    const {result}=await call(action,input);
    if (!Array.isArray(result) || result.some(row=>!Number.isSafeInteger(row?.id) || props.schema.fields.some(f=>row[f.key]!=null && typeof row[f.key]!=='string'))) throw new Error('插件返回的记录格式无效');
    rows.value=result;
    page.value=Math.min(page.value,Math.max(1,Math.ceil(filtered.value.length/pageSize.value)));
    return true;
  } catch(e) {error.value=String(e);return false;}
  finally {busy.value=false;}
}
function search(reset=false) {
  if (reset) filters.value={};
  applied.value={...filters.value};page.value=1;
}
function edit(row?:Row) {
  error.value='';editing.value=row?.id;
  draft.value=Object.fromEntries(props.schema.fields.map(f=>[f.key,String(row?.[f.key]??'')]));
  editor.value=true;
}
async function save() {
  if (valid.value && await request('write',{...draft.value,op:editing.value===undefined?'create':'update',id:editing.value})) editor.value=false;
}
function closeCustom() {custom.value=false;void request();}
onMounted(()=>request());
</script>
<template>
  <div class="dg-crud-sheet dg-list-page h-full">
    <div v-if="schema.fields.some(f=>f.searchable)" class="dg-crud-filter">
      <Form :data="filters" label-width="80px" layout="inline" :colon="false" @submit="search()">
        <div class="grid grid-cols-1 gap-x-4 gap-y-3 sm:grid-cols-2 xl:grid-cols-4">
          <FormItem v-for="f in schema.fields.filter(f=>f.searchable)" :key="f.key" :label="f.label"><Input v-model="filters[f.key]" clearable @enter="search()" /></FormItem>
        </div>
        <CrudFilterActions><Button theme="default" @click="search(true)">{{ $t('common.reset') }}</Button><Button theme="primary" @click="search()">{{ $t('common.search') }}</Button></CrudFilterActions>
      </Form>
    </div>
    <div class="dg-crud-body">
      <div class="dg-grid-toolbar"><h2>{{ title }}</h2><Space>
        <Button theme="primary" @click="edit()"><template #icon><AddIcon /></template>{{ $t('common.create') }}</Button>
        <Button v-if="schema.customAction" variant="outline" @click="custom=true">{{ schema.customAction }}</Button>
      </Space><CrudToolbar v-model="visible" :column-options="columnOptions" :show-recycle-bin="false" @refresh="request()" /></div>
      <p v-if="error && !editor" role="alert">{{ error }}</p>
      <Table :display-columns="['row-select', ...visible]" :columns="[rowSelectionColumn, ...columns]" :data="filtered" :loading="busy" row-key="id" stripe hover :pagination="{current:page,pageSize,total:filtered.length}" @page-change="p=>{page=p.current;pageSize=p.pageSize}">
        <template #action="{row}"><Space size="small"><Button size="small" theme="primary" variant="outline" @click="edit(row as Row)"><template #icon><EditIcon /></template>{{ $t('common.edit') }}</Button>
          <Popconfirm :content="$t('system.livePlugin.confirmDeleteRow')" @confirm="request('write',{op:'delete',id:row.id})"><Button size="small" theme="danger" variant="outline"><template #icon><DeleteIcon /></template>{{ $t('common.delete') }}</Button></Popconfirm>
        </Space></template><template #topContent><CrudTopScrollbar /></template>
      </Table>
    </div>
    <CrudModal v-model:visible="editor" :title="editing===undefined?$t('common.create'):$t('common.edit')" :confirm-loading="busy" :confirm-disabled="!valid" @confirm="save">
      <Form :data="draft" :colon="false"><FormItem v-for="f in schema.fields" :key="f.key" :label="f.label" :required-mark="f.required"><Input v-model="draft[f.key]" @enter="save" /></FormItem></Form>
      <p v-if="error" role="alert">{{ error }}</p>
    </CrudModal>
    <CrudModal :visible="custom" :title="schema.customAction || title" :show-confirm-button="false" @update:visible="closeCustom">
      <CustomContent v-if="custom" :html="html" :title="schema.customAction || title" :call="call" />
    </CrudModal>
  </div>
</template>

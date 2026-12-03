<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { $t } from '@vben/locales';
import { Button, Dialog, EnhancedTable as Table, Form, FormItem, Input, Popconfirm, Space, Switch } from 'tdesign-vue-next';
import { deleteLiveModule, installLiveModule, listLiveModules, setLiveModuleStatus, type LiveModule } from '#/api/system/live-plugin';
import { Page } from '@vben/common-ui';
import CrudToolbar from '#/components/crud/crud-toolbar.vue';
import { message } from '#/adapter/tdesign';

const keyword = ref('');
const query = ref('');
const page = ref(1);
const pageSize = ref(10);
const labels = {title:'name', id:'identifier', version:'version', description:'description', enabled:'state', actions:'actions'};
const columns = computed(() => Object.entries(labels).map(([colKey, key]) => ({ colKey, title: $t(`system.livePlugin.${key}`) })));
const displayed = ref(Object.keys(labels));
const options = computed(() => columns.value.map(col => ({value: col.colKey, label: col.title})));
const filtered = computed(() => rows.value.filter(item => [item.title, item.id].some(value => value.toLowerCase().includes(query.value))));
function search() {
  query.value = keyword.value.trim().toLowerCase();
  page.value = 1;
}
const visible = ref(false);
const busy = ref(false);
const rows = ref<LiveModule[]>([]);
const failure = ref('');
const selected = ref<File>();
async function perform(work: () => Promise<unknown>) {
  busy.value = true;
  failure.value = '';
  try {
    await work();
    rows.value = (await listLiveModules()).items ?? [];
    page.value = Math.min(page.value, Math.max(1, Math.ceil(filtered.value.length / pageSize.value)));
  } catch (e) { failure.value = String(e); }
  finally { busy.value = false; }
}
onMounted(() => perform(async () => {}));
function open() { selected.value = undefined; visible.value = true; }
function selectFile(event: Event) { const files = (event.target as HTMLInputElement).files; selected.value = files ? files[0] : undefined; }
async function install() { const file = selected.value; if (file) await perform(async () => {
    await installLiveModule(file);
    message.success($t('common.operationSuccess'));
    visible.value = false;
    selected.value = undefined;
  }); }
</script>
<template>
  <Page auto-content-height>
    <div class="dg-crud-sheet h-full">
      <div class="dg-crud-filter">
        <Form layout="inline" :colon="false" @submit="search">
          <FormItem :label="$t('system.livePlugin.search')"><Input v-model="keyword" clearable /></FormItem>
          <Space><Button @click="keyword = ''; search()">{{ $t('common.reset') }}</Button><Button theme="primary" type="submit">{{ $t('common.query') }}</Button></Space>
        </Form>
      </div>
      <div class="dg-crud-body">
        <div class="mb-3 flex items-center justify-between gap-3">
          <Button theme="primary" @click="open">{{ $t('system.livePlugin.installPackage') }}</Button>
          <CrudToolbar v-model="displayed" :column-options="options" :show-recycle-bin="false" @refresh="perform(async () => {})" />
        </div>
        <p v-if="failure && !visible" role="alert">{{ failure }}</p>
        <Table v-model:display-columns="displayed" :columns="columns" :data="filtered" :loading="busy" row-key="id" hover stripe
          :pagination="{current:page,pageSize,total:filtered.length}" @page-change="p => { page = p.current; pageSize = p.pageSize }">
          <template #version="{row}">v{{ row.version }} <small v-if="row.upgrade_required">{{ $t('system.livePlugin.upgradeRequired') }}</small></template>
          <template #description="{row}">{{ row.description || $t('system.livePlugin.noDescription') }}</template>
          <template #enabled="{row}"><Switch :aria-label="row.title" :value="row.enabled" :disabled="busy || (row.upgrade_required && !row.enabled)" @change="perform(() => setLiveModuleStatus(row.id, !row.enabled))" /></template>
          <template #actions="{row}">
            <Popconfirm :content="$t('system.livePlugin.confirmDelete', { title: row.title })" @confirm="perform(() => deleteLiveModule(row))">
              <Button size="small" theme="danger" variant="text" :disabled="busy">{{ $t('common.delete') }}</Button>
            </Popconfirm>
          </template>
        </Table>
      </div>
    </div>
    <Dialog v-model:visible="visible" destroy-on-close :header="$t('system.livePlugin.installPackage')" :footer="false">
      <Space direction="vertical" class="w-full">
        <input type="file" accept=".zip" :aria-label="$t('system.livePlugin.package')" :disabled="busy" @change="selectFile" />
        <Button :loading="busy" :disabled="!selected" @click="install">{{ $t('system.livePlugin.install') }}</Button>
        <p v-if="failure" role="alert">{{ failure }}</p>
      </Space>
    </Dialog>
  </Page>
</template>

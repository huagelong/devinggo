<script setup lang="ts">
import CrudModal from '#/components/crud/crud-modal.vue';
import { rowSelectionColumn } from '#/components/crud/row-selection';
import { computed, onMounted, ref } from 'vue';
import { $t } from '@vben/locales';
import { Button, EnhancedTable as Table, Form, FormItem, Input, Popconfirm, Space, Switch } from 'tdesign-vue-next';
import { deleteLiveModule, installLiveModule, listLiveModules, setLiveModuleStatus, type LiveModule } from '#/api/system/live-plugin';
import { Page } from '@vben/common-ui';
import CrudFilterActions from '#/components/crud/crud-filter-actions.vue';
import CrudListTitle from '#/components/crud/crud-list-title.vue';
import CrudTopScrollbar from '#/components/crud/crud-top-scrollbar.vue';
import { AddIcon, DeleteIcon } from '#/components/icons';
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
const fileInput = ref<HTMLInputElement>();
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
function open() { selected.value = undefined; failure.value = ''; visible.value = true; }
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
    <div class="dg-crud-sheet dg-list-page h-full">
      <div class="dg-crud-filter">
        <Form :data="{ keyword }" label-width="80px" layout="inline" :colon="false" @submit="search">
          <div class="grid grid-cols-1 gap-x-4 gap-y-3 sm:grid-cols-2 xl:grid-cols-4">
            <FormItem name="keyword" :label="$t('system.livePlugin.search')">
              <Input v-model="keyword" clearable />
            </FormItem>
          </div>
          <CrudFilterActions>
            <Button theme="default" @click="keyword = ''; search()">{{ $t('common.reset') }}</Button>
            <Button theme="primary" type="submit">{{ $t('common.search') }}</Button>
          </CrudFilterActions>
        </Form>
      </div>
      <div class="dg-crud-body">
        <div class="dg-grid-toolbar">
          <CrudListTitle />
          <Space>
            <Button theme="primary" @click="open">
              <template #icon><AddIcon /></template>
              {{ $t('system.livePlugin.installPackage') }}
            </Button>
          </Space>
          <div class="flex items-center gap-2">
            <CrudToolbar v-model="displayed" :column-options="options" :show-recycle-bin="false" @refresh="perform(async () => {})" />
          </div>
        </div>
        <p v-if="failure && !visible" role="alert">{{ failure }}</p>
        <Table :display-columns="['row-select', ...displayed]" :columns="[rowSelectionColumn, ...columns]" :data="filtered" :loading="busy" row-key="id" hover stripe
          :pagination="{current:page,pageSize,total:filtered.length}" @page-change="p => { page = p.current; pageSize = p.pageSize }">
          <template #version="{row}">v{{ row.version }} <small v-if="row.upgrade_required">{{ $t('system.livePlugin.upgradeRequired') }}</small></template>
          <template #description="{row}">{{ row.description || $t('system.livePlugin.noDescription') }}</template>
          <template #enabled="{row}"><Switch :aria-label="row.title" :value="row.enabled" :disabled="busy || (row.upgrade_required && !row.enabled)" @change="perform(() => setLiveModuleStatus(row.id, !row.enabled))" /></template>
          <template #actions="{row}">
            <Popconfirm :content="$t('system.livePlugin.confirmDelete', { title: row.title })" @confirm="perform(() => deleteLiveModule(row))">
              <Button size="small" theme="danger" variant="outline" :disabled="busy">
                <template #icon><DeleteIcon /></template>
                {{ $t('common.delete') }}
              </Button>
            </Popconfirm>
          </template>
          <template #topContent><CrudTopScrollbar /></template>
        </Table>
      </div>
    </div>
    <CrudModal v-model:visible="visible" :confirm-text="$t('system.livePlugin.install')" :confirm-loading="busy" :confirm-disabled="!selected || busy" @confirm="install" :title="$t('system.livePlugin.installPackage')">
      <Space direction="vertical" class="w-full">
        <div class="flex flex-wrap items-center gap-3">
          <input ref="fileInput" type="file" accept=".zip" hidden @change="selectFile" />
          <Button theme="primary" variant="outline" :disabled="busy" @click="fileInput?.click()">
            {{ $t('system.livePlugin.chooseZip') }}
          </Button>
          <span role="status" class="min-w-0 break-all">{{ selected?.name || $t('system.livePlugin.noFile') }}</span>
        </div>
        <p v-if="failure" role="alert">{{ failure }}</p>
      </Space>
    </CrudModal>
  </Page>
</template>

<script lang="ts" setup>
import CrudTableFrame from '#/components/crud/crud-table-frame.vue';

import type { GenerateApi } from '#/api/system/generate';
import type { CodeListItem, FieldConfigRow } from '../model';

import { computed, ref } from 'vue';

import { useVbenModal } from '@vben/common-ui';
import { $t } from '@vben/locales';

import { message } from '#/adapter/tdesign';
import { readTable, updateCode } from '#/api/system/generate';
import { logger } from '#/utils/logger';

import {
  Checkbox,
  CheckboxGroup,
  Form,
  FormItem,
  Input,
  Select,
  Switch,
  TabPanel,
  Table,
  Tabs,
} from 'tdesign-vue-next';

import {
  componentTypeOptions,
  generateTypeOptions,
  menuButtonOptions,
  queryTypeOptions,
  tplTypeOptions,
  viewTypeOptions,
} from '../schemas';

const emit = defineEmits<{
  success: [];
}>();

const loading = ref(false);
const submitLoading = ref(false);
const activeTab = ref('base_config');
const currentId = ref<number>(0);
const tableName = ref('');
const tableComment = ref('');
const remark = ref('');
const moduleName = ref('');
const type = ref<'single' | 'tree'>('single');
const menuName = ref('');
const componentType = ref<GenerateApi.ComponentType>(1);
const tplType = ref('default');
const treeId = ref('');
const treeParentId = ref('');
const treeName = ref('');
const tagId = ref('');
const tagName = ref('');
const tagViewName = ref('');

const fieldColumns = computed(() => [
  { colKey: 'sort', title: $t('system.code.field.sort'), width: 70 },
  { colKey: 'column_name', title: $t('system.code.field.name'), width: 150 },
  { colKey: 'column_comment', title: $t('system.code.field.comment'), width: 160 },
  { colKey: 'column_type', title: $t('system.code.field.type'), width: 120 },
  { colKey: 'is_required', title: $t('system.code.field.required'), width: 72 },
  { colKey: 'is_insert', title: $t('system.code.field.insert'), width: 72 },
  { colKey: 'is_edit', title: $t('system.code.field.edit'), width: 72 },
  { colKey: 'is_list', title: $t('system.code.field.list'), width: 72 },
  { colKey: 'is_query', title: $t('system.code.field.query'), width: 72 },
  { colKey: 'is_sort', title: $t('system.code.field.sort'), width: 72 },
  { colKey: 'query_type', title: $t('system.code.field.queryType'), width: 110 },
  { colKey: 'view_type', title: $t('system.code.field.viewType'), width: 130 },
]);

const fieldList = ref<FieldConfigRow[]>([]);
const menuButtons = ref<string[]>(['save', 'update', 'read', 'delete']);

function toFields(cols: NonNullable<NonNullable<Awaited<ReturnType<typeof readTable>>>['columns']>): FieldConfigRow[] {
  return cols.map((col, idx) => ({
    column_name: col.column_name,
    column_comment: col.column_comment || col.column_name,
    column_type: col.column_type,
    sort: (idx + 1) * 10,
    is_required: col.is_nullable === 'NO' ? 1 : 2,
    is_insert: 1,
    is_edit: 1,
    is_list: 1,
    is_query: 2,
    is_sort: 2,
    query_type: 'eq',
    view_type: 'text',
  }));
}

async function refreshFields() {
  loading.value = true;
  try {
    const res = await readTable(currentId.value);
    const drafts = new Map(fieldList.value.map(field => [field.column_name, field]));
    fieldList.value = toFields(res?.columns ?? []).map(field => drafts.get(field.column_name) ?? field);
  } catch (error) {
    logger.error(error);
    message.error($t('common.tableInfoFailed'));
  } finally {
    loading.value = false;
  }
}

async function open(row: CodeListItem) {
  loading.value = true;
  currentId.value = row.id;
  tableName.value = row.table_name || '';
  tableComment.value = row.table_comment || '';
  moduleName.value = row.module_name || '';
  menuName.value = row.menu_name || '';
  type.value = row.type || 'single';
  remark.value = '';
  componentType.value = 1;
  tplType.value = 'default';
  treeId.value = '';
  treeParentId.value = '';
  treeName.value = '';
  tagId.value = '';
  tagName.value = '';
  tagViewName.value = '';
  menuButtons.value = ['save', 'update', 'read', 'delete'];
  activeTab.value = 'base_config';

  try {
    const res = await readTable(row.id);
    if (res) {
      tableName.value = res.table_name || row.table_name || '';
      tableComment.value = res.table_comment || row.table_comment || '';
      fieldList.value = toFields(res.columns ?? []);
    } else {
      fieldList.value = [];
    }
    modalApi.setState({
      title: `${$t('system.code.editTitle')} - ${tableName.value}`,
    });
    modalApi.open();
  } catch (error) {
    logger.error(error);
    message.error($t('common.tableInfoFailed'));
  } finally {
    loading.value = false;
  }
}

function handleAllChecked(checked: boolean, key: keyof FieldConfigRow) {
  const nextVal = checked ? 1 : 2;
  fieldList.value.forEach((f) => {
    (f as unknown as Record<string, unknown>)[key] = nextVal;
  });
}

async function handleSubmit() {
  if (!currentId.value) {
    message.error($t('common.invalidDataFormat'));
    return;
  }
  submitLoading.value = true;
  modalApi.setState({ confirmLoading: true });
  try {
    const payload: GenerateApi.UpdatePayload = {
      id: currentId.value,
      table_name: tableName.value,
      table_comment: tableComment.value,
      remark: remark.value,
      module_name: moduleName.value,
      type: type.value,
      menu_name: menuName.value,
      component_type: componentType.value,
      tpl_type: tplType.value,
      tree_id: treeId.value,
      tree_parent_id: treeParentId.value,
      tree_name: treeName.value,
      tag_id: tagId.value,
      tag_name: tagName.value,
      tag_view_name: tagViewName.value,
      menu_buttons: menuButtons.value,
      fields: fieldList.value,
    };
    await updateCode(payload);
    message.success($t('common.saveSuccess'));
    emit('success');
    modalApi.close();
  } catch (error) {
    logger.error(error);
    message.error($t('common.saveFailed'));
  } finally {
    submitLoading.value = false;
    modalApi.setState({ confirmLoading: false });
  }
}

const [Modal, modalApi] = useVbenModal({
  onConfirm: handleSubmit,
  class: 'w-[1100px] max-w-[94vw]',
});

defineExpose({ open });
</script>

<template>
  <Modal>
    <div class="flex flex-col gap-4">
      <Tabs v-model:value="activeTab">
        <TabPanel value="base_config" :label="$t('system.code.baseConfig')">
          <Form :label-width="120" layout="inline" colon class="pt-2">
            <div class="grid w-full grid-cols-1 gap-x-4 gap-y-3 md:grid-cols-2">
              <FormItem :label="$t('system.code.tableName')">
                <Input v-model="tableName" disabled />
              </FormItem>
              <FormItem :label="$t('system.code.tableComment')" name="table_comment">
                <Input v-model="tableComment" :placeholder="$t('ui.placeholder.input')" />
              </FormItem>
              <FormItem :label="$t('common.remark')">
                <Input v-model="remark" :placeholder="$t('ui.placeholder.input')" />
              </FormItem>
              <FormItem :label="$t('system.code.moduleName')" name="module_name">
                <Input v-model="moduleName" :placeholder="$t('ui.placeholder.input')" />
              </FormItem>
              <FormItem :label="$t('system.code.genType')" name="type">
                <Select v-model="type" :options="generateTypeOptions" />
              </FormItem>
              <FormItem :label="$t('system.code.menuName')" name="menu_name">
                <Input v-model="menuName" :placeholder="$t('ui.placeholder.input')" />
              </FormItem>
              <FormItem :label="$t('system.code.componentStyle')" name="component_type">
                <Select v-model="componentType" :options="componentTypeOptions" />
              </FormItem>
              <FormItem :label="$t('system.code.tplType')" name="tpl_type">
                <Select v-model="tplType" :options="tplTypeOptions" />
              </FormItem>
            </div>
            <template v-if="type === 'tree'">
              <div class="mt-4 w-full border-t border-border pt-4">
                <div class="mb-2 text-sm font-medium text-muted-foreground">
                  {{ $t('system.code.treeConfig') }}
                </div>
                <div class="grid grid-cols-1 gap-x-4 gap-y-3 md:grid-cols-3">
                  <FormItem :label="$t('system.code.treeId')" name="tree_id">
                    <Input v-model="treeId" :placeholder="$t('ui.placeholder.input')" />
                  </FormItem>
                  <FormItem :label="$t('system.code.treeParentId')" name="tree_parent_id">
                    <Input v-model="treeParentId" :placeholder="$t('ui.placeholder.input')" />
                  </FormItem>
                  <FormItem :label="$t('system.code.treeName')" name="tree_name">
                    <Input v-model="treeName" :placeholder="$t('ui.placeholder.input')" />
                  </FormItem>
                </div>
              </div>
            </template>
            <template v-if="componentType === 3">
              <div class="mt-4 w-full border-t border-border pt-4">
                <div class="mb-2 text-sm font-medium text-muted-foreground">
                  {{ $t('system.code.tagConfig') }}
                </div>
                <div class="grid grid-cols-1 gap-x-4 gap-y-3 md:grid-cols-3">
                  <FormItem :label="$t('system.code.tagId')" name="tag_id">
                    <Input v-model="tagId" :placeholder="$t('ui.placeholder.input')" />
                  </FormItem>
                  <FormItem :label="$t('system.code.tagName')" name="tag_name">
                    <Input v-model="tagName" :placeholder="$t('ui.placeholder.input')" />
                  </FormItem>
                  <FormItem :label="$t('system.code.tagViewName')" name="tag_view_name">
                    <Input v-model="tagViewName" :placeholder="$t('ui.placeholder.input')" />
                  </FormItem>
                </div>
              </div>
            </template>
          </Form>
        </TabPanel>

        <TabPanel value="field_config" :label="$t('system.code.fieldConfig')">
          <div class="mb-3 flex flex-wrap items-center gap-3 pt-2">
            <Checkbox
              :checked="fieldList.length > 0 && fieldList.every((f) => f.is_required === 1)"
              @change="(checked: boolean) => handleAllChecked(checked, 'is_required')"
            >
              {{ $t('system.code.field.selectAllRequired') }}
            </Checkbox>
            <Checkbox
              :checked="fieldList.length > 0 && fieldList.every((f) => f.is_insert === 1)"
              @change="(checked: boolean) => handleAllChecked(checked, 'is_insert')"
            >
              {{ $t('system.code.field.selectAllInsert') }}
            </Checkbox>
            <Checkbox
              :checked="fieldList.length > 0 && fieldList.every((f) => f.is_edit === 1)"
              @change="(checked: boolean) => handleAllChecked(checked, 'is_edit')"
            >
              {{ $t('system.code.field.selectAllEdit') }}
            </Checkbox>
            <Checkbox
              :checked="fieldList.length > 0 && fieldList.every((f) => f.is_list === 1)"
              @change="(checked: boolean) => handleAllChecked(checked, 'is_list')"
            >
              {{ $t('system.code.field.selectAllList') }}
            </Checkbox>
            <Checkbox
              :checked="fieldList.length > 0 && fieldList.every((f) => f.is_query === 1)"
              @change="(checked: boolean) => handleAllChecked(checked, 'is_query')"
            >
              {{ $t('system.code.field.selectAllQuery') }}
            </Checkbox>
          </div>

          <div class="overflow-x-auto">
            <CrudTableFrame :columns="fieldColumns" @refresh="refreshFields" v-slot="{ columns: visibleTableColumns }">
              <Table
                :columns="visibleTableColumns"
                :data="fieldList"
                :loading="loading"
                :max-height="420"
                row-key="column_name"
                hover
                stripe
              >
                <template #column_comment="{ row }">
                  <Input v-model="row.column_comment" size="small" />
                </template>
                <template #is_required="{ row }">
                  <Switch v-model="row.is_required" :custom-value="[1, 2]" size="small" />
                </template>
                <template #is_insert="{ row }">
                  <Switch v-model="row.is_insert" :custom-value="[1, 2]" size="small" />
                </template>
                <template #is_edit="{ row }">
                  <Switch v-model="row.is_edit" :custom-value="[1, 2]" size="small" />
                </template>
                <template #is_list="{ row }">
                  <Switch v-model="row.is_list" :custom-value="[1, 2]" size="small" />
                </template>
                <template #is_query="{ row }">
                  <Switch v-model="row.is_query" :custom-value="[1, 2]" size="small" />
                </template>
                <template #is_sort="{ row }">
                  <Switch v-model="row.is_sort" :custom-value="[1, 2]" size="small" />
                </template>
                <template #query_type="{ row }">
                  <Select
                    v-model="row.query_type"
                    :options="queryTypeOptions"
                    size="small"
                  />
                </template>
                <template #view_type="{ row }">
                  <Select
                    v-model="row.view_type"
                    :options="viewTypeOptions"
                    size="small"
                  />
                </template>
              </Table>
            </CrudTableFrame>
          </div>
        </TabPanel>

        <TabPanel value="menu_config" :label="$t('system.code.menuConfig')">
          <div class="py-4">
            <CheckboxGroup v-model="menuButtons" :options="menuButtonOptions" />
          </div>
        </TabPanel>
      </Tabs>
    </div>
  </Modal>
</template>

<script lang="ts" setup>
import { $t } from '@vben/locales';

import { InfoCircleIcon } from '#/components/icons';
import { Button, Form, FormItem, TabPanel, Tabs, Tag } from 'tdesign-vue-next';

import type { ConfigFieldMeta, ConfigFormModel, ConfigGroup } from '../model';
import ConfigFieldRenderer from './config-field-renderer.vue';

interface Props {
  groupList: ConfigGroup[];
  activeGroupKey: number | undefined;
  groupLoading: boolean;
  savingGroupId?: number | null;
  configFieldsMap: Record<number, ConfigFieldMeta[]>;
  configFormMap: Record<number, ConfigFormModel>;
  hasGroups: boolean;
  isDirty?: boolean;
}

interface Emits {
  (e: 'tab-change', value: string | number): void;
  (e: 'submit', groupId: number): void;
  (e: 'update:configFormMap', value: Record<number, ConfigFormModel>): void;
}

const props = defineProps<Props>();
const emit = defineEmits<Emits>();

function handleTabChange(value: string | number) {
  emit('tab-change', value);
}

function handleSubmit(groupId: number) {
  emit('submit', groupId);
}

function updateFormValue(groupId: number, key: string, value: unknown) {
  const newFormMap = { ...props.configFormMap };
  if (!newFormMap[groupId]) {
    newFormMap[groupId] = {};
  }
  newFormMap[groupId] = { ...newFormMap[groupId]!, [key]: value } as ConfigFormModel;
  emit('update:configFormMap', newFormMap);
}
</script>

<template>
  <div v-if="hasGroups" class="config-content">
    <Tabs
      :value="activeGroupKey"
      :loading="groupLoading"
      class="config-tabs"
      @change="handleTabChange"
    >
      <TabPanel
        v-for="group in groupList"
        :key="group.id"
        :value="group.id"
        :label="group.name"
      >
        <Form
          v-if="configFormMap[group.id]"
          :data="configFormMap[group.id]!"
          :colon="false"
          class="config-edit-form"
          label-align="left"
          label-width="180px"
        >
          <div class="config-form-list">
            <FormItem
              v-for="field in configFieldsMap[group.id] ?? []"
              :key="field.id"
              :name="field.key"
              class="config-field-item"
            >
              <template #label>
                <div class="config-label-stack">
                  <span class="config-label-title">{{ field.label }}</span>
                  <span class="config-label-key font-mono">{{ field.key }}</span>
                </div>
              </template>
              <div class="field-content">
                <div class="w-full">
                  <ConfigFieldRenderer
                    :model-value="configFormMap[group.id]![field.key]"
                    :field="field"
                    @update:model-value="(val: unknown) => updateFormValue(group.id, field.key, val)"
                  />
                </div>
                <div v-if="field.remark" class="config-field-remark">
                  {{ field.remark }}
                </div>
              </div>
            </FormItem>
          </div>
          <div class="config-save-bar">
            <div class="flex items-center gap-3">
              <Tag v-if="isDirty && activeGroupKey === group.id" theme="warning" variant="light" size="small">
                {{ $t('system.config.unsavedBadge') || '有未保存的更改' }}
              </Tag>
              <Button
                :loading="savingGroupId === group.id"
                theme="primary"
                @click="handleSubmit(group.id)"
              >
                {{ $t('system.config.saveConfig') }}
              </Button>
            </div>
          </div>
        </Form>
        <div
          v-else
          class="flex min-h-[200px] items-center justify-center text-muted-foreground"
        >
          <InfoCircleIcon class="mr-2" /> {{ $t('system.config.configLoading') }}
        </div>
      </TabPanel>
    </Tabs>
  </div>
  <div
    v-else
    class="flex min-h-[200px] items-center justify-center text-muted-foreground"
  >
    {{ $t('system.config.noConfigGroup') }}
  </div>
</template>

<style scoped>
.config-content {
  min-height: 420px;
}

.config-form-list {
  display: flex;
  flex-direction: column;
  width: 100%;
}

.config-edit-form {
  display: block;
}

.config-field-item {
  margin-bottom: 0;
  padding: 16px 8px;
  border-bottom: 1px solid hsl(var(--border));
  transition: background-color 150ms ease;
}

.config-field-item:hover {
  background-color: hsl(var(--muted) / 0.4);
}

.config-field-remark {
  margin-top: 6px;
  font-size: 13px;
  color: var(--td-text-color-placeholder);
  line-height: 1.5;
}

.config-field-item:last-child {
  border-bottom: none;
}

.config-edit-form :deep(.t-form__item) {
  width: 100%;
  margin-right: 0;
  display: flex;
  flex-direction: row;
  align-items: flex-start;
  justify-content: flex-start;
}

.config-edit-form :deep(.t-form__label) {
  width: 180px;
  flex-shrink: 0;
  padding-right: 16px;
  color: var(--td-text-color-secondary);
  font-weight: 500;
  line-height: 1.4;
  font-size: 13px;
}

.config-label-stack {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding-top: 4px;
}

.config-label-title {
  color: var(--td-text-color-primary);
  font-size: 13px;
  font-weight: 500;
  line-height: 1.4;
}

.config-label-key {
  color: var(--td-text-color-placeholder);
  font-size: 12px;
  font-weight: 400;
  line-height: 1.3;
  word-break: break-all;
}

.config-edit-form :deep(.t-form__controls) {
  flex: 1;
  min-width: 0;
  max-width: 560px;
  margin-left: 0 !important;
}

.config-edit-form :deep(.t-form__controls-content) {
  display: block;
  width: 100%;
}

.field-content {
  display: block;
  width: 100%;
}

.config-edit-form :deep(.t-radio-group),
.config-edit-form :deep(.t-checkbox-group) {
  width: 100%;
}

.config-save-bar {
  margin-top: 0;
  padding: 16px 8px 4px 188px;
  display: flex;
  justify-content: flex-start;
  border-top: 1px solid hsl(var(--border));
  background: hsl(var(--card));
  border-radius: 0 0 6px 6px;
}

.config-tabs :deep(.t-tabs__content) {
  margin-top: 4px;
}

@media (max-width: 1023px) {
  .config-content {
    min-height: auto;
  }

  .config-field-item {
    padding: 14px 8px;
  }

  .config-save-bar {
    padding: 12px 16px;
  }
}
</style>

<script setup lang="ts">
import { $t } from '@vben/locales';
import { Button } from 'tdesign-vue-next';
import { confirmations } from '#/adapter/confirm-dialog';
import CrudModal from './crud-modal.vue';
</script>

<template>
  <CrudModal v-for="item in confirmations" :key="item.state.id" visible
    :title="item.state.header" :submitting="item.state.pending" @update:visible="item.cancel()">
    <p>{{ item.state.body }}</p>
    <template #footer>
      <Button theme="default" :disabled="item.state.pending" @click="item.cancel()">{{ $t('common.cancel') }}</Button>
      <Button :theme="item.state.theme === 'danger' ? 'danger' : 'primary'"
        :loading="item.state.pending || item.state.confirmBtn?.loading" @click="item.confirm()">
        {{ item.state.confirmBtn?.content || $t('common.confirm') }}
      </Button>
    </template>
  </CrudModal>
</template>

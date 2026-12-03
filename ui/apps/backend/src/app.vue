<script lang="ts" setup>
import ConfirmDialogHost from '#/components/crud/confirm-dialog-host.vue';
import type { GlobalConfigProvider } from 'tdesign-vue-next';

import { computed, onErrorCaptured, ref, watch } from 'vue';

import { $t } from '@vben/locales';
import { preferences, usePreferences } from '@vben/preferences';

import { merge } from 'es-toolkit/compat';
import { Button, ConfigProvider, MessagePlugin } from 'tdesign-vue-next';
import enConfig from 'tdesign-vue-next/es/locale/en_US';
import zhConfig from 'tdesign-vue-next/es/locale/zh_CN';

defineOptions({ name: 'App' });
const { isDark } = usePreferences();

const runtimeError = ref<string | null>(null);
let lastErrorToastAt = 0;

// 全局错误捕获：防止未处理的组件错误导致白屏，同时向用户展示可恢复提示
onErrorCaptured((error, instance, info) => {
  if (import.meta.env.DEV) {
    console.error('[GlobalErrorBoundary]', error, {
      component: instance?.$options?.name,
      info,
    });
  }
  const now = Date.now();
  const errorText =
    error instanceof Error && error.message
      ? error.message
      : $t('common.renderErrorFallback');
  runtimeError.value = errorText;
  if (now - lastErrorToastAt > 3000) {
    lastErrorToastAt = now;
    MessagePlugin.error($t('common.renderErrorFallback'));
  }
  return false;
});

function handleReloadPage() {
  window.location.reload();
}

function handleDismissError() {
  runtimeError.value = null;
}

watch(
  () => isDark.value,
  (dark) => {
    document.documentElement.setAttribute('theme-mode', dark ? 'dark' : '');
  },
  { immediate: true },
);

const customConfig: GlobalConfigProvider = {
  calendar: {},
  table: {},
  pagination: {},
};

const globalConfig = computed(() => {
  const baseLocale = preferences.app.locale === 'en-US' ? enConfig : zhConfig;
  return merge({}, baseLocale, customConfig);
});
</script>

<template>
  <ConfigProvider :global-config="globalConfig">
    <div
      v-if="runtimeError"
      role="alert"
      class="fixed bottom-4 right-4 z-[9999] flex max-w-md items-start gap-3 rounded-lg border border-destructive/40 bg-card p-4 shadow-lg"
    >
      <div class="min-w-0 flex-1">
        <div class="text-sm font-semibold text-destructive">
          {{ $t('common.renderErrorTitle') }}
        </div>
        <div class="mt-1 break-words text-xs text-muted-foreground">
          {{ runtimeError }}
        </div>
      </div>
      <div class="flex shrink-0 items-center gap-1">
        <Button size="small" theme="primary" variant="outline" @click="handleReloadPage">
          {{ $t('common.refresh') }}
        </Button>
        <Button size="small" theme="default" variant="text" @click="handleDismissError">
          {{ $t('common.close') }}
        </Button>
      </div>
    </div>
    <RouterView />
    <ConfirmDialogHost />
  </ConfigProvider>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue';
import { useRoute } from 'vue-router';
import { Page } from '@vben/common-ui';
import { $t } from '@vben/locales';
import { callLiveModule, loadLivePage } from '#/api/system/live-plugin';

import { createBridge } from './bridge';

const route = useRoute();
const frame = ref<HTMLIFrameElement>();
const active = ref<{ html: string; title: string; loaded: () => void }>();
const failure = ref('');
watch(() => route.path, async (path, _, onCleanup) => {
  let current = true;
  let bridge: ReturnType<typeof createBridge> | undefined;
  onCleanup(() => { current = false; bridge?.dispose(); });
  active.value = undefined;
  failure.value = '';
  const match = /\/plugin-([a-z][a-z0-9-]*)$/.exec(path);
  const id = match && match[1];
  if (!id) return;
  try {
    const page = await loadLivePage(id);
    if (!current) return;
    bridge = createBridge(page.html, (action, input) => callLiveModule(id, page.version, action, input), () => frame.value?.contentWindow);
    active.value = { title: page.title, html: bridge.html, loaded: bridge.loaded };
  } catch (err) {
    if (current) failure.value = String(err);
  }
}, { immediate: true });
</script>
<template>
  <Page auto-content-height>
    <iframe v-if="active" ref="frame" class="h-full min-h-96 w-full border-0" sandbox="allow-scripts" referrerpolicy="no-referrer" :srcdoc="active.html" @load="active.loaded()" :title="active.title" />
    <p v-else role="status">{{ failure || $t('common.loadingMenu') }}</p>
  </Page>
</template>

<script setup lang="ts">
import { computed, onDeactivated, ref, watch } from 'vue';
import { useElementBounding } from '@vueuse/core';
import { useRoute } from 'vue-router';
import { Page } from '@vben/common-ui';
import { $t } from '@vben/locales';
import { callLiveModule, loadLivePage } from '#/api/system/live-plugin';

import HostCrud from './HostCrud.vue';
import { splitPluginPage, type CrudSchema } from './schema';
import { createBridge } from './bridge';

const route = useRoute();
const frame = ref<HTMLIFrameElement>();
const modalOpen = ref(false);
onDeactivated(() => { modalOpen.value = false; });
const {left, right, top, bottom} = useElementBounding(frame);
const maskClip = computed(() => {
  const x = left.value, y = top.value, r = right.value, b = bottom.value;
  return `polygon(evenodd, 0 0, 100% 0, 100% 100%, 0 100%, 0 0, ${x}px ${y}px, ${r}px ${y}px, ${r}px ${b}px, ${x}px ${b}px, ${x}px ${y}px)`;
});
const active = ref<{ html: string; title: string; loaded: () => void; backdropClick: () => void }>();
const native = ref<{id:string; version:number; title:string; html:string; schema:CrudSchema}>();
const failure = ref('');
watch(() => route.path, async (path, _, onCleanup) => {
  let current = true;
  let bridge: ReturnType<typeof createBridge> | undefined;
  onCleanup(() => { current = false; bridge?.dispose(); });
  native.value = undefined;
  active.value = undefined;
  failure.value = '';
  const match = /\/plugin-([a-z][a-z0-9-]*)$/.exec(path);
  const id = match && match[1];
  if (!id) return;
  try {
    const page = await loadLivePage(id);
    if (!current) return;
    const {html, schema} = splitPluginPage(page.html);
    if (schema) {
      native.value = {id, title:page.title, version:page.version, html, schema};
      return;
    }
    bridge = createBridge(html, (action, input) => callLiveModule(id, page.version, action, input), () => frame.value?.contentWindow, open => { modalOpen.value = open; });
    active.value = { title: page.title, html: bridge.html, loaded: bridge.loaded, backdropClick: bridge.backdropClick };
  } catch (err) {
    if (current) failure.value = String(err);
  }
}, { immediate: true });
</script>
<template>
  <Page auto-content-height>
    <HostCrud v-if="native" :key="`${native.id}:${native.version}`" v-bind="native" />
    <iframe v-else-if="active" ref="frame" class="h-full min-h-96 w-full border-0" sandbox="allow-scripts" referrerpolicy="no-referrer" :srcdoc="active.html" @load="active.loaded()" :title="active.title" />
    <p v-else role="status">{{ failure || $t('common.loadingMenu') }}</p>
    <Teleport to="body">
      <div v-if="active && modalOpen" class="plugin-shell-mask" aria-hidden="true" :style="{ clipPath: maskClip }" @mousedown.prevent @click="active.backdropClick()" />
    </Teleport>
  </Page>
</template>

<style scoped>
.plugin-shell-mask {
  position: fixed;
  inset: 0;
  z-index: var(--td-z-index-dialog, 2500);
  background: var(--td-mask-active, rgb(0 0 0 / 60%));
}
</style>

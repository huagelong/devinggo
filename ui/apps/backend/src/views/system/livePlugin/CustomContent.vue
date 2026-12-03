<script setup lang="ts">
import { onBeforeUnmount, ref } from 'vue';
import { createBridge } from './bridge';
const props = defineProps<{html:string; title:string; call:(action:'read'|'write',input:unknown)=>Promise<{result:unknown}>}>();
const frame = ref<HTMLIFrameElement>();
const bridge = createBridge(props.html, props.call, () => frame.value?.contentWindow);
onBeforeUnmount(bridge.dispose);
</script>
<template>
  <iframe ref="frame" sandbox="allow-scripts" referrerpolicy="no-referrer" :title="title" :srcdoc="bridge.html" class="block w-full border-0" @load="bridge.loaded()" />
</template>

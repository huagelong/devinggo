<script setup lang="ts">
import { onBeforeUnmount, onMounted, useTemplateRef } from 'vue';

const track = useTemplateRef<HTMLDivElement>('track');
const spacer = useTemplateRef<HTMLDivElement>('spacer');
let viewport: HTMLElement | null = null;
let observer: ResizeObserver | undefined;

function syncFromTable() {
  if (track.value && viewport && track.value.scrollLeft !== viewport.scrollLeft) {
    track.value.scrollLeft = viewport.scrollLeft;
  }
}

function scrollTable() {
  if (track.value && viewport && viewport.scrollLeft !== track.value.scrollLeft) {
    viewport.scrollLeft = track.value.scrollLeft;
  }
}

onMounted(() => {
  const bar = track.value;
  const space = spacer.value;
  viewport = bar?.closest('.t-table')?.querySelector<HTMLElement>(':scope > .t-table__content') ?? null;
  if (!bar || !space || !viewport) return;
  const content = viewport;
  function measure() {
    if (!bar || !space) return;
    bar.style.width = `${content.clientWidth}px`;
    space.style.width = `${content.scrollWidth}px`;
    bar.hidden = content.scrollWidth <= content.clientWidth;
    syncFromTable();
  }
  observer = new ResizeObserver(measure);
  observer.observe(content);
  const table = content.querySelector('table');
  if (table) observer.observe(table);
  content.addEventListener('scroll', syncFromTable, { passive: true });
  measure();
});

onBeforeUnmount(() => {
  observer?.disconnect();
  viewport?.removeEventListener('scroll', syncFromTable);
});
</script>

<template>
  <div ref="track" class="dg-top-scrollbar" hidden @scroll.passive="scrollTable">
    <div ref="spacer" class="h-px"></div>
  </div>
</template>

<style scoped>
.dg-top-scrollbar {
  height: 10px;
  max-width: 100%;
  overflow: auto hidden;
}
.dg-top-scrollbar::-webkit-scrollbar { height: 10px; }
.dg-top-scrollbar::-webkit-scrollbar-thumb {
  background: hsl(var(--border));
  border-radius: 5px;
}
</style>

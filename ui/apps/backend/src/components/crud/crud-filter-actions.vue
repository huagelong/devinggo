<template>
  <div class="dg-filter-actions">
    <slot />
  </div>
</template>

<style scoped>
.dg-filter-actions {
  display: flex;
  grid-column: 1 / -1;
  flex-wrap: wrap;
  justify-content: flex-end;
  align-items: center;
  gap: 8px 12px;
}
.dg-filter-actions :deep(.t-button) { min-width: 64px; }
</style>

<script lang="ts" setup>
import { useRoute } from 'vue-router';

const route = useRoute();
</script>

<template>
  <h2>{{ route.meta.title }}</h2>
</template>

<script setup>
import { watch } from 'vue';
import { useRoute } from 'vue-router';

import { useSiteStore } from '@/store/site';

const route = useRoute();
const site = useSiteStore();

watch(
  () => [route.meta?.title, site.title, site.subtitle],
  () => {
    const title = route.meta?.title;
    document.title = title ? `${title} · ${site.title}` : `${site.title} ${site.subtitle}`.trim();
  },
  { immediate: true },
);
</script>

<template>
  <router-view />
</template>

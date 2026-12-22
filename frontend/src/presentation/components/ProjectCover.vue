<script setup lang="ts">
import { useServices } from '@/application/services'

defineProps<{ imageId: string; alt?: string }>()
const { imageUrl } = useServices()
</script>

<template>
  <div class="cover"><img v-if="imageId" :src="imageUrl(imageId)" :alt="alt ?? ''" /></div>
</template>

<style scoped>
.cover { background: var(--blue-soft); overflow: hidden; }
img { width: 100%; height: 100%; object-fit: cover; }
</style>

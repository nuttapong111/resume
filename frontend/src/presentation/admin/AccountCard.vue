<script setup lang="ts">
defineProps<{ title: string; submit: string; busy: boolean; error: string }>()
defineEmits<{ submit: [] }>()
</script>

<template>
  <main class="wrap">
    <form class="card" @submit.prevent="$emit('submit')">
      <h1>{{ title }}</h1>
      <slot name="intro" />
      <p v-if="error" class="notice bad" role="alert">{{ error }}</p>
      <slot />
      <button class="btn primary" type="submit" :disabled="busy">{{ submit }}</button>
      <slot name="links" />
    </form>
  </main>
</template>

<style scoped>
.wrap { min-height: 100vh; display: grid; place-items: center; padding: 24px 20px; background: var(--tint); }
form { width: min(100%, 440px); padding: 36px; display: grid; gap: 20px; }
h1 { font-size: 28px; }
</style>

<script setup lang="ts">
import type { Project } from '@/domain/project'
import ProjectCover from './ProjectCover.vue'

defineProps<{ project: Project; preview?: boolean }>()
</script>

<template>
  <article class="card" :class="{ live: !preview }">
    <ProjectCover class="image" :image-id="project.coverImageId" />
    <div class="body">
      <p class="small">{{ [project.organization, project.period].filter(Boolean).join(' · ') }}</p>
      <h3>{{ project.title || 'ชื่อโปรเจกต์' }}</h3>
      <p class="muted">{{ project.summary || (preview ? 'คำอธิบายสั้นจะแสดงตรงนี้' : '') }}</p>
      <div v-if="project.tags.length" class="row" style="--gap: 8px"><span v-for="t in project.tags" :key="t" class="chip">{{ t }}</span></div>
      <RouterLink v-if="!preview" class="link more" :to="`/projects/${project.slug}`" :aria-label="`ดูรายละเอียด ${project.title}`">ดูรายละเอียด</RouterLink>
    </div>
  </article>
</template>

<style scoped>
.card { position: relative; display: flex; flex-direction: column; overflow: hidden; transition: box-shadow .2s, border-color .2s; }
.live:hover { border-color: #b9c6e6; box-shadow: 0 16px 40px rgb(20 33 61 / 12%); }
.image { aspect-ratio: 2; border-bottom: 1px solid var(--line); }
.body { flex: 1; display: flex; flex-direction: column; gap: 10px; padding: 22px 24px 18px; }
.muted { overflow-wrap: anywhere; }
.more { align-self: flex-start; margin-top: auto; }
.more::after { content: ''; position: absolute; inset: 0; }
</style>

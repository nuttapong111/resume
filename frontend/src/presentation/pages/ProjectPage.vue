<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { AppError, messageOf } from '@/application/ports'
import { useServices } from '@/application/services'
import { profile } from '@/content/profile'
import { nextProject, type Project } from '@/domain/project'
import ProjectCover from '../components/ProjectCover.vue'

const props = defineProps<{ slug: string }>()
const { catalog } = useServices()
const project = ref<Project>()
const next = ref<Project>()
const error = ref('')

onMounted(async () => {
  try {
    project.value = await catalog.bySlug(props.slug)
    document.title = `${project.value.title} | ${profile.name}`
  } catch (e) {
    error.value = e instanceof AppError && e.status === 404 ? 'ไม่พบโปรเจกต์นี้' : messageOf(e)
    return
  }
  // The page is complete without the link to the next project.
  next.value = nextProject(await catalog.list().catch(() => []), props.slug)
})

const company = computed(() => project.value?.section === 'company')
const facts = computed(() => {
  const p = project.value
  if (!p) return []
  return [
    ['บทบาท', p.role], [company.value ? 'บริษัท' : 'ประเภท', p.organization], ['ลูกค้า', p.clientName], ['ช่วงเวลา', p.period],
  ].filter(([, value]) => value)
})
</script>

<template>
  <header class="topbar"><div class="page"><RouterLink class="brand" to="/">{{ profile.name }}</RouterLink><RouterLink class="link" to="/">กลับหน้าแรก</RouterLink></div></header>
  <main class="page">
    <p v-if="error" role="alert">{{ error }}</p>
    <p v-else-if="!project" class="muted" role="status">กำลังโหลด</p>
    <template v-else>
      <div class="head"><h1>{{ project.title }}</h1><p>{{ project.summary }}</p></div>
      <ProjectCover v-if="project.coverImageId" class="image" :image-id="project.coverImageId" :alt="`ภาพประกอบ ${project.title}`" />
      <div class="columns">
        <div class="content">
          <section v-if="project.overview"><h2>ภาพรวม</h2><p class="overview">{{ project.overview }}</p></section>
          <section v-if="project.highlights.length">
            <h2>{{ company ? 'สิ่งที่ผมทำ' : 'ระบบทำอะไรได้บ้าง' }}</h2>
            <div class="grid" :style="{ '--min': project.highlights.length % 3 ? '300px' : '220px' }">
              <article v-for="(h, i) in project.highlights" :key="i" class="card highlight"><h3 v-if="h.title">{{ h.title }}</h3><p v-if="h.detail" class="muted">{{ h.detail }}</p></article>
            </div>
          </section>
        </div>
        <aside v-if="facts.length || project.tags.length || project.websiteUrl || project.githubUrl" class="card side">
          <dl v-if="facts.length"><div v-for="[name, value] in facts" :key="name"><dt class="small">{{ name }}</dt><dd>{{ value }}</dd></div></dl>
          <div v-if="project.tags.length" class="stack" style="--gap: 8px"><p class="small">{{ company ? 'เทคโนโลยีและวิธีการ' : 'เทคโนโลยี' }}</p><div class="row" style="--gap: 8px"><span v-for="t in project.tags" :key="t" class="chip">{{ t }}</span></div></div>
          <a v-if="project.websiteUrl" class="btn primary" :href="project.websiteUrl" target="_blank" rel="noopener">ดูเว็บไซต์</a>
          <a v-if="project.githubUrl" class="btn" :href="project.githubUrl" target="_blank" rel="noopener">ดูโค้ดบน GitHub</a>
        </aside>
      </div>
      <RouterLink v-if="next" class="card next" :to="`/projects/${next.slug}`"><span class="muted">{{ company ? 'ผลงานถัดไป' : 'เว็บถัดไป' }}</span><strong>{{ next.title }}</strong></RouterLink>
    </template>
  </main>
</template>

<style scoped>
main { display: grid; grid-template-columns: minmax(0, 1fr); gap: 28px; padding-block: clamp(28px, 4vw, 52px) clamp(40px, 6vw, 80px); }
.head { display: grid; gap: 12px; max-width: 800px; }
.head h1 { font-size: clamp(32px, 4.2vw, 50px); text-wrap: balance; overflow-wrap: anywhere; }
.head p { font-size: 20px; color: var(--muted); }
.image { aspect-ratio: 20 / 9; border: 1px solid var(--line); border-radius: 26px; }
.columns { display: flex; flex-wrap: wrap; align-items: flex-start; gap: 20px; }
.content { flex: 999 1 min(520px, 100%); min-width: 0; display: grid; gap: 32px; }
h2 { font-size: 26px; margin-bottom: 12px; }
.overview { max-width: 40em; font-size: 18px; white-space: pre-line; overflow-wrap: anywhere; }
.highlight { padding: 22px 24px; }
.highlight h3 { font-size: 19px; }
.side { flex: 1 1 300px; padding: 26px; display: grid; gap: 16px; }
dl { display: grid; gap: 14px; }
dd { font-weight: 600; overflow-wrap: anywhere; }
.next { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 4px 24px; padding: 24px 28px; color: var(--ink); text-decoration: none; }
.next:hover { border-color: #b9c6e6; color: var(--ink); }
.next strong { font-size: 20px; font-weight: 600; }
</style>

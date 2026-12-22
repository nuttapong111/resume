<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { messageOf } from '@/application/ports'
import { useServices } from '@/application/services'
import { certificates, education, facts, jobs, profile, skills } from '@/content/profile'
import { inSection, type Project } from '@/domain/project'
import ProjectCard from '../components/ProjectCard.vue'

const { catalog } = useServices()
const projects = ref<Project[]>([])
const loading = ref(true)
const error = ref('')

async function load() {
  loading.value = true
  error.value = ''
  try {
    projects.value = await catalog.list()
  } catch (e) {
    error.value = messageOf(e)
  } finally {
    loading.value = false
  }
}
onMounted(load)

const groups = [
  { id: 'work', section: 'company', title: 'ผลงานในบริษัท', text: 'โปรเจกต์ที่ดูแลในฐานะ Project Manager และ Business Analyst', tint: false },
  { id: 'web', section: 'personal', title: 'เว็บที่ผมสร้างเอง', text: 'โปรเจกต์ส่วนตัวและงานเรียนที่ออกแบบและเขียนเอง', tint: true },
] as const
const menu = [
  ['#work', 'ผลงานในบริษัท'], ['#web', 'เว็บที่สร้างเอง'], ['#experience', 'ประสบการณ์'], ['#skills', 'ทักษะ'],
  ['#education', 'การศึกษา'], ['#certificates', 'ใบประกาศนียบัตร'], ['#contact', 'ติดต่อ'],
]
const year = new Date().getFullYear()
</script>

<template>
  <header class="topbar">
    <div class="page">
      <RouterLink class="brand" to="/">{{ profile.name }}</RouterLink>
      <nav aria-label="เมนูหลัก"><a v-for="[href, name] in menu" :key="href" :href="href">{{ name }}</a></nav>
    </div>
  </header>

  <main>
    <div class="page hero stack">
      <div class="intro">
        <div class="card hello">
          <h1>สวัสดีครับ<br />ผมนัทธพงศ์ <span>ศิลป์วุฒิ</span></h1>
          <p class="role">{{ profile.role }}</p>
          <p class="muted">{{ profile.intro }}</p>
          <div class="row"><a class="btn primary" href="#work">ดูผลงาน</a><a class="btn" href="#contact">ติดต่อผม</a></div>
        </div>
        <div class="photo"><img :src="profile.photo" :alt="profile.name" width="1060" height="1100" /></div>
      </div>
      <div class="grid" style="--min: 320px">
        <div v-for="f in facts" :key="f.title" class="fact" :class="f.tone"><p>{{ f.label }}</p><p class="fact-title">{{ f.title }}</p><p>{{ f.text }}</p></div>
      </div>
    </div>

    <section v-for="g in groups" :id="g.id" :key="g.id" class="section" :class="{ tint: g.tint }">
      <div class="page">
        <div class="section-head"><h2>{{ g.title }}</h2><p class="muted">{{ g.text }}</p></div>
        <p v-if="loading" class="muted" role="status">กำลังโหลดผลงาน</p>
        <div v-else-if="error" class="row"><p>{{ error }}</p><button class="btn" type="button" @click="load">ลองใหม่</button></div>
        <p v-else-if="!inSection(projects, g.section).length" class="muted">ยังไม่มีผลงานในส่วนนี้</p>
        <div v-else class="projects"><ProjectCard v-for="p in inSection(projects, g.section)" :key="p.slug" :project="p" /></div>
      </div>
    </section>

    <section id="experience" class="section">
      <div class="page">
        <h2 class="section-head">ประสบการณ์ทำงาน</h2>
        <div class="grid jobs" style="--min: 440px">
          <article v-for="j in jobs" :key="j.company" class="card job">
            <div class="row between" style="--gap: 4px 16px"><h3>{{ j.role }}</h3><p class="small">{{ j.period }}</p></div>
            <p class="company">{{ j.company }}</p>
            <p class="muted">{{ j.about }}</p>
            <ul><li v-for="w in j.work" :key="w">{{ w }}</li></ul>
          </article>
        </div>
      </div>
    </section>

    <section id="skills" class="section tint">
      <div class="page">
        <h2 class="section-head">ทักษะ</h2>
        <div class="grid" style="--min: 250px">
          <article v-for="s in skills" :key="s.title" class="card skill">
            <svg aria-hidden="true" width="26" height="26" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path :d="s.icon" /></svg>
            <h3>{{ s.title }}</h3>
            <p class="muted">{{ s.text }}</p>
            <div class="row" style="--gap: 8px"><span v-for="t in s.tags" :key="t" class="chip">{{ t }}</span></div>
          </article>
        </div>
      </div>
    </section>

    <section id="education" class="section">
      <div class="page">
        <h2 class="section-head">การศึกษา</h2>
        <div class="grid">
          <article v-for="d in education" :key="d.title" class="card school"><p class="small">{{ d.year }}</p><h3>{{ d.title }}</h3><p class="muted">{{ d.school }}</p></article>
        </div>
      </div>
    </section>

    <section id="certificates" class="section tint">
      <div class="page">
        <h2 class="section-head">ใบประกาศนียบัตร</h2>
        <div class="grid" style="--min: 150px">
          <a v-for="c in certificates" :key="c.title" class="card certificate" :href="c.image" target="_blank" rel="noopener">
            <img :src="c.image" :alt="`ใบประกาศนียบัตร ${c.title}`" loading="lazy" width="700" height="500" />
            <span><strong>{{ c.title }}</strong><span class="small">{{ c.from }}</span></span>
          </a>
        </div>
      </div>
    </section>

    <section id="contact" class="section">
      <div class="page contact">
        <div><h2>มีโปรเจกต์อยากคุยกันไหมครับ</h2><p v-if="profile.email" class="email">{{ profile.email }}</p></div>
        <div class="row"><a v-if="profile.email" class="btn primary" :href="`mailto:${profile.email}`">ส่งอีเมล</a><a class="btn" :href="profile.github" target="_blank" rel="noopener">ดู GitHub</a></div>
      </div>
    </section>
  </main>
  <footer class="page small">© {{ year }} {{ profile.name }}</footer>
</template>

<style scoped>
.hero { padding-top: clamp(20px, 3vw, 36px); }
.intro { display: flex; flex-wrap: wrap; gap: 20px; }
.hello { flex: 3 1 min(480px, 100%); display: flex; flex-direction: column; justify-content: center; gap: 20px; padding: clamp(28px, 4.6vw, 60px); }
.hello h1 { font-size: clamp(36px, 4.6vw, 58px); line-height: 1.28; }
.hello h1 span { white-space: nowrap; }
.role { font-size: clamp(19px, 1.7vw, 22px); font-weight: 600; }
.hello .muted { max-width: 32em; font-size: 17px; }
.photo { flex: 2 1 min(320px, 100%); position: relative; min-height: 400px; overflow: hidden; border-radius: 22px; background: var(--amber); }
.photo img { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; object-position: 50% 45%; }
.fact { padding: 24px 28px; border-radius: 22px; font-size: 16px; }
.fact-title { font-size: 21px; font-weight: 600; }
.amber { background: var(--amber-soft); }
.blue { background: var(--blue-soft); }
.projects { display: grid; gap: 20px; grid-template-columns: repeat(auto-fill, minmax(min(440px, 100%), 1fr)); }
.job { padding: 26px 28px; display: grid; gap: 10px; align-content: start; }
.jobs > :first-child { grid-column: 1 / -1; }
.company { font-weight: 600; color: var(--blue); }
.skill { padding: 26px; display: grid; gap: 12px; align-content: start; }
.skill svg { color: var(--blue); }
.school { padding: 24px 26px; }
.certificate { overflow: hidden; color: var(--ink); text-decoration: none; }
.certificate:hover { border-color: #b9c6e6; color: var(--ink); }
.certificate img { width: 100%; height: auto; aspect-ratio: 7 / 5; object-fit: cover; }
.certificate > span { display: grid; padding: 16px 18px 18px; }
.certificate strong { font-weight: 600; line-height: 1.4; }
.contact { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 24px 48px; padding: clamp(28px, 5vw, 60px); border-radius: 26px; background: var(--amber-soft); }
.email { overflow-wrap: anywhere; }
footer { padding-bottom: 32px; }
</style>

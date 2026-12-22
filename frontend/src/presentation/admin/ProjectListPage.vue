<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { messageOf } from '@/application/ports'
import { useServices } from '@/application/services'
import { inSection, movedIds, SECTIONS, type ManagedProject } from '@/domain/project'
import ProjectCover from '../components/ProjectCover.vue'
import AdminLayout from './AdminLayout.vue'

const { manager } = useServices()
const route = useRoute()
const projects = ref<ManagedProject[]>([])
const loading = ref(true)
const busy = ref(false)
const error = ref('')
const search = ref('')
const status = ref<'all' | 'published' | 'draft'>('all')
const done: Record<string, string> = { published: 'เผยแพร่แล้ว', draft: 'บันทึกร่างแล้ว', deleted: 'ลบโปรเจกต์แล้ว' }
const note = ref(done[String(route.query.done ?? '')] ?? '')

onMounted(async () => {
  await run(async () => {})
  loading.value = false
})

/** Does one change, then shows what the server really holds. */
async function run(change: () => Promise<unknown>) {
  busy.value = true
  error.value = ''
  try {
    await change()
    projects.value = await manager.list()
  } catch (e) {
    error.value = messageOf(e)
  } finally {
    busy.value = false
  }
}

const filtered = computed(() => search.value.trim() !== '' || status.value !== 'all')
const groups = computed(() => {
  const q = search.value.trim().toLowerCase()
  const shown = projects.value.filter((p) => p.title.toLowerCase().includes(q) && (status.value === 'all' || p.status === status.value))
  return SECTIONS.map((s) => ({ ...s, rows: inSection(shown, s.id) })).filter((g) => g.rows.length)
})
const published = computed(() => projects.value.filter((p) => p.status === 'published').length)

const canMove = (p: ManagedProject, step: -1 | 1) => !busy.value && !filtered.value && !!movedIds(projects.value, p.id, step)
function move(p: ManagedProject, step: -1 | 1) {
  const ids = movedIds(projects.value, p.id, step)
  note.value = ''
  if (ids) run(() => manager.reorder(p.section, ids))
}
function toggle(p: ManagedProject) {
  note.value = ''
  run(() => manager.setStatus(p.id, p.status === 'published' ? 'draft' : 'published'))
}
</script>

<template>
  <AdminLayout>
    <div class="stack">
      <div class="row between"><div><h1>โปรเจกต์</h1><p v-if="!loading" class="muted">เผยแพร่แล้ว {{ published }} รายการ ฉบับร่าง {{ projects.length - published }} รายการ</p></div><RouterLink class="btn primary" to="/admin/projects/new">เพิ่มโปรเจกต์</RouterLink></div>
      <p v-if="note" class="notice" role="status">{{ note }}</p>
      <p v-if="error" class="notice bad" role="alert">{{ error }}</p>
      <div class="row"><input v-model="search" class="input search" type="search" aria-label="ค้นหาโปรเจกต์" placeholder="ค้นหาชื่อโปรเจกต์" /><select v-model="status" class="input filter" aria-label="กรองสถานะ"><option value="all">ทุกสถานะ</option><option value="published">เผยแพร่แล้ว</option><option value="draft">ฉบับร่าง</option></select></div>
      <p v-if="loading" class="muted" role="status">กำลังโหลด</p>
      <p v-else-if="!groups.length && !error" class="muted empty">{{ projects.length ? 'ไม่พบโปรเจกต์ที่ค้นหา' : 'ยังไม่มีโปรเจกต์ กดเพิ่มโปรเจกต์เพื่อเริ่ม' }}</p>
      <section v-for="g in groups" :key="g.id" class="stack" style="--gap: 12px">
        <h2>{{ g.name }}</h2>
        <article v-for="p in g.rows" :key="p.id" class="card item">
          <div class="what"><ProjectCover class="thumb" :image-id="p.coverImageId" /><div><h3>{{ p.title }}</h3><p class="small">{{ p.organization }}</p></div></div>
          <div class="row" style="--gap: 8px">
            <button class="status" :class="p.status" type="button" :disabled="busy" :aria-label="`${p.status === 'published' ? 'เปลี่ยนเป็นฉบับร่าง' : 'เผยแพร่'}: ${p.title}`" :title="p.status === 'published' ? 'กดเพื่อเปลี่ยนเป็นฉบับร่าง' : 'กดเพื่อเผยแพร่'" @click="toggle(p)">{{ p.status === 'published' ? 'เผยแพร่แล้ว' : 'ฉบับร่าง' }}</button>
            <button class="btn square" type="button" :disabled="!canMove(p, -1)" :aria-label="`เลื่อนขึ้น: ${p.title}`" @click="move(p, -1)"><svg aria-hidden="true" viewBox="0 0 18 18"><path d="M4 11l5-5 5 5" /></svg></button>
            <button class="btn square" type="button" :disabled="!canMove(p, 1)" :aria-label="`เลื่อนลง: ${p.title}`" @click="move(p, 1)"><svg aria-hidden="true" viewBox="0 0 18 18"><path d="M4 7l5 5 5-5" /></svg></button>
            <RouterLink class="btn edit" :to="`/admin/projects/${p.id}`" :aria-label="`แก้ไข ${p.title}`">แก้ไข</RouterLink>
          </div>
        </article>
      </section>
    </div>
  </AdminLayout>
</template>

<style scoped>
h1 { font-size: 34px; }
h2 { font-size: 22px; margin-top: 8px; }
h3 { font-size: 18px; }
.search { flex: 1 1 260px; width: auto; min-width: 0; }
.filter { flex: 0 1 200px; width: auto; }
.empty { padding: 32px; text-align: center; }
.item { display: flex; flex-wrap: wrap; align-items: center; gap: 14px 20px; padding: 14px 18px; border-radius: 18px; }
.what { flex: 999 1 min(420px, 100%); min-width: 0; display: flex; align-items: center; gap: 18px; }
.what > :last-child { min-width: 0; }
.thumb { flex: none; width: 96px; height: 60px; border: 1px solid var(--line); border-radius: 12px; }
.status { min-width: 112px; min-height: 44px; padding: 0 8px; border: 0; border-radius: 12px; font-size: 15px; font-weight: 600; cursor: pointer; background: #e9ecf2; color: #48536b; }
.status.published { background: var(--green-soft); color: var(--green); }
.square { width: 44px; min-height: 44px; padding: 0; border-radius: 12px; }
.square svg { width: 18px; fill: none; stroke: currentColor; stroke-width: 2; stroke-linecap: round; stroke-linejoin: round; }
.edit { min-height: 44px; padding: 0 18px; border-radius: 12px; }
</style>

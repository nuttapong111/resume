<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { onBeforeRouteLeave, useRouter } from 'vue-router'
import { AppError, messageOf } from '@/application/ports'
import { useServices } from '@/application/services'
import { blankProject, parseTags, SECTIONS, type ManagedProject, type Status } from '@/domain/project'
import ProjectCard from '../components/ProjectCard.vue'
import AdminLayout from './AdminLayout.vue'

const props = defineProps<{ id?: string }>()
const { manager } = useServices()
const router = useRouter()
const form = ref<ManagedProject>()
const tags = ref('')
const saved = ref('')
const busy = ref(false)
const uploading = ref(false)
const confirming = ref(false)
const error = ref('')
const fields = ref<Record<string, string>>({})

const current = computed<ManagedProject | undefined>(() => form.value && { ...form.value, tags: parseTags(tags.value) })
const changed = computed(() => !!current.value && JSON.stringify(current.value) !== saved.value)

onMounted(async () => {
  window.addEventListener('beforeunload', warn)
  try {
    const project = props.id ? await manager.get(props.id) : blankProject()
    tags.value = project.tags.join(', ')
    form.value = project
    saved.value = JSON.stringify(current.value)
  } catch (e) {
    error.value = messageOf(e)
  }
})
onBeforeUnmount(() => window.removeEventListener('beforeunload', warn))
function warn(e: BeforeUnloadEvent) {
  if (changed.value) e.preventDefault()
}
onBeforeRouteLeave(() => !changed.value || window.confirm('ยังไม่ได้บันทึกสิ่งที่แก้ไข ต้องการออกจากหน้านี้หรือไม่'))

async function leave(done: string) {
  saved.value = JSON.stringify(current.value)
  await router.push({ path: '/admin', query: { done } })
}

function show(e: unknown) {
  error.value = messageOf(e)
  if (e instanceof AppError) fields.value = e.fields
  window.scrollTo({ top: 0 })
}

async function save(status: Status) {
  if (!current.value) return
  busy.value = true
  error.value = ''
  fields.value = {}
  try {
    await manager.save({ ...current.value, status })
    await leave(status)
  } catch (e) {
    show(e)
  } finally {
    busy.value = false
  }
}

async function remove() {
  if (!form.value) return
  busy.value = true
  try {
    await manager.remove(form.value.id)
    await leave('deleted')
  } catch (e) {
    show(e)
  } finally {
    busy.value = false
  }
}

async function upload(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file || !form.value) return
  uploading.value = true
  delete fields.value.coverImageId
  try {
    form.value.coverImageId = await manager.uploadCover(file)
  } catch (err) {
    fields.value.coverImageId = err instanceof AppError ? (err.fields.image ?? err.message) : messageOf(err)
  } finally {
    uploading.value = false
    input.value = ''
  }
}
</script>

<template>
  <AdminLayout>
    <form v-if="form && current" class="stack" @submit.prevent="save(form.status)">
      <div class="row between">
        <div class="row"><RouterLink class="btn" to="/admin">กลับ</RouterLink><h1>{{ id ? 'แก้ไขโปรเจกต์' : 'เพิ่มโปรเจกต์' }}</h1></div>
        <div class="row"><button class="btn" type="button" :disabled="busy || uploading" @click="save('draft')">บันทึกร่าง</button><button class="btn primary" type="button" :disabled="busy || uploading" @click="save('published')">เผยแพร่</button></div>
      </div>
      <p v-if="error" class="notice bad" role="alert">{{ error }}</p>
      <div class="columns">
        <div class="stack main">
          <section class="card box">
            <h2>ข้อมูลบนการ์ด</h2>
            <label class="field"><span>ชื่อโปรเจกต์</span><input v-model="form.title" class="input" maxlength="150" :aria-invalid="!!fields.title" /><span v-if="fields.title" class="error">{{ fields.title }}</span></label>
            <label class="field"><span>คำอธิบายสั้น</span><textarea v-model="form.summary" class="input" rows="2" maxlength="300" /><span class="small">แสดงใต้ชื่อบนการ์ด แนะนำไม่เกิน 2 บรรทัด</span></label>
            <div class="grid" style="--min: 220px">
              <label class="field"><span>แสดงในส่วน</span><select v-model="form.section" class="input"><option v-for="s in SECTIONS" :key="s.id" :value="s.id">{{ s.name }}</option></select></label>
              <label class="field"><span>{{ form.section === 'company' ? 'บริษัท' : 'ประเภท' }}</span><input v-model="form.organization" class="input" maxlength="120" :placeholder="form.section === 'company' ? 'เช่น Promes' : 'เช่น โปรเจกต์ส่วนตัว'" /></label>
              <label class="field"><span>ช่วงเวลา</span><input v-model="form.period" class="input" maxlength="60" placeholder="เช่น 2026" /></label>
            </div>
            <label class="field"><span>เทคโนโลยี</span><input v-model="tags" class="input" :aria-invalid="!!fields.tags" /><span v-if="fields.tags" class="error">{{ fields.tags }}</span><span v-else class="small">คั่นแต่ละรายการด้วยเครื่องหมายจุลภาค</span></label>
            <div class="field">
              <span>รูปหน้าปก</span>
              <div class="row drop">
                <label class="btn file">{{ uploading ? 'กำลังอัปโหลด' : form.coverImageId ? 'เปลี่ยนรูป' : 'เลือกรูป' }}<input type="file" accept="image/jpeg,image/png,image/webp" :disabled="uploading" @change="upload" /></label>
                <button v-if="form.coverImageId" class="btn" type="button" @click="form.coverImageId = ''">เอารูปออก</button>
                <span class="small">JPG, PNG หรือ WebP แนวนอน</span>
              </div>
              <span v-if="fields.coverImageId" class="error" role="alert">{{ fields.coverImageId }}</span>
            </div>
          </section>
          <section class="card box">
            <h2>หน้ารายละเอียด</h2>
            <label class="field"><span>บทบาทของคุณ</span><input v-model="form.role" class="input" maxlength="120" /></label>
            <label class="field"><span>ภาพรวม</span><textarea v-model="form.overview" class="input" rows="5" maxlength="5000" /></label>
            <fieldset>
              <legend class="label">{{ form.section === 'company' ? 'สิ่งที่ทำ' : 'ระบบทำอะไรได้บ้าง' }}</legend>
              <div v-for="(h, i) in form.highlights" :key="i" class="highlight">
                <input v-model="h.title" class="input" maxlength="120" :aria-label="`หัวข้อที่ ${i + 1}`" placeholder="หัวข้อ" />
                <textarea v-model="h.detail" class="input" rows="1" maxlength="600" :aria-label="`รายละเอียดข้อที่ ${i + 1}`" placeholder="รายละเอียด" />
                <button class="btn" type="button" :aria-label="`ลบข้อที่ ${i + 1}`" @click="form.highlights.splice(i, 1)">ลบ</button>
              </div>
              <div><button class="btn" type="button" :disabled="form.highlights.length >= 20" @click="form.highlights.push({ title: '', detail: '' })">เพิ่มข้อ</button></div>
            </fieldset>
          </section>
          <section class="card box">
            <h2>ลูกค้าและลิงก์</h2>
            <label class="field"><span>ชื่อลูกค้า</span><input v-model="form.clientName" class="input" maxlength="150" /></label>
            <label class="check"><input v-model="form.hideClient" type="checkbox" /><span>ซ่อนชื่อลูกค้าบนหน้าเว็บ</span></label>
            <div class="grid" style="--min: 220px">
              <label class="field"><span>ลิงก์เว็บไซต์</span><input v-model="form.websiteUrl" class="input" type="url" placeholder="https://" :aria-invalid="!!fields.websiteUrl" /><span v-if="fields.websiteUrl" class="error">{{ fields.websiteUrl }}</span></label>
              <label class="field"><span>ลิงก์ GitHub</span><input v-model="form.githubUrl" class="input" type="url" placeholder="https://github.com/" :aria-invalid="!!fields.githubUrl" /><span v-if="fields.githubUrl" class="error">{{ fields.githubUrl }}</span></label>
            </div>
          </section>
          <div v-if="id" class="row">
            <button v-if="!confirming" class="btn danger" type="button" @click="confirming = true">ลบโปรเจกต์</button>
            <template v-else><p>ลบแล้วกู้คืนไม่ได้ ยืนยันหรือไม่</p><button class="btn danger" type="button" :disabled="busy" @click="remove">ยืนยันลบ</button><button class="btn" type="button" @click="confirming = false">ไม่ลบ</button></template>
          </div>
        </div>
        <aside class="stack side" style="--gap: 12px"><h2>ตัวอย่างการ์ด</h2><ProjectCard :project="current" preview /></aside>
      </div>
    </form>
    <p v-else-if="error" class="notice bad" role="alert">{{ error }}</p>
    <p v-else class="muted" role="status">กำลังโหลด</p>
  </AdminLayout>
</template>

<style scoped>
h1 { font-size: 30px; }
h2 { font-size: 21px; }
.columns { display: flex; flex-wrap: wrap; align-items: flex-start; gap: 20px; }
.main { flex: 999 1 min(520px, 100%); min-width: 0; }
.side { flex: 1 1 320px; position: sticky; top: 20px; }
.side h2 { font-size: 18px; }
.box { padding: clamp(20px, 2.6vw, 30px); display: grid; grid-template-columns: minmax(0, 1fr); gap: 20px; }
.drop { padding: 18px; border: 2px dashed var(--field); border-radius: 14px; }
.file { position: relative; overflow: hidden; }
.file:focus-within { outline: 3px solid var(--amber); outline-offset: 2px; }
.file input { position: absolute; inset: 0; opacity: 0; cursor: pointer; font-size: 0; }
fieldset { margin: 0; padding: 0; border: 0; min-width: 0; display: grid; gap: 12px; }
legend { padding: 0; margin-bottom: 6px; }
.highlight { display: grid; grid-template-columns: minmax(0, 2fr) minmax(0, 3fr) auto; gap: 10px; align-items: start; }
@media (max-width: 700px) { .highlight { grid-template-columns: minmax(0, 1fr) auto; } .highlight textarea { grid-column: 1 / -1; grid-row: 2; } }
.check { display: flex; align-items: center; gap: 12px; min-height: 44px; cursor: pointer; }
.check input { width: 22px; height: 22px; margin: 0; accent-color: var(--blue); }
</style>

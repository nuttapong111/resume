<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { AppError, messageOf } from '@/application/ports'
import { useServices } from '@/application/services'
import AccountCard from './AccountCard.vue'

const { account } = useServices()
const router = useRouter()
const code = ref('')
const email = ref('')
const password = ref('')
const busy = ref(false)
const error = ref('')
const fields = ref<Record<string, string>>({})

async function save() {
  busy.value = true
  error.value = ''
  fields.value = {}
  try {
    await account.setPassword(code.value.trim(), email.value, password.value)
    await router.replace({ path: '/admin/login', query: { ready: '1' } })
  } catch (e) {
    error.value = messageOf(e)
    if (e instanceof AppError) fields.value = e.fields
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <AccountCard title="ตั้งรหัสผ่านหลังบ้าน" submit="บันทึกรหัสผ่าน" :busy="busy" :error="error" @submit="save">
    <template #intro><p class="muted">ใช้ตอนเริ่มใช้งานครั้งแรก หรือเมื่อลืมรหัสผ่าน รหัสตั้งค่าอยู่ใน Railway ที่ service backend แท็บ Variables ชื่อ SETUP_CODE</p></template>
    <label class="field"><span>รหัสตั้งค่า</span><input v-model="code" class="input" type="password" autocomplete="off" required /></label>
    <label class="field"><span>อีเมลที่จะใช้เข้าสู่ระบบ</span><input v-model="email" class="input" type="email" autocomplete="username" required :aria-invalid="!!fields.email" /><span v-if="fields.email" class="error">{{ fields.email }}</span></label>
    <label class="field"><span>รหัสผ่านใหม่</span><input v-model="password" class="input" type="password" autocomplete="new-password" minlength="10" required :aria-invalid="!!fields.password" /><span v-if="fields.password" class="error">{{ fields.password }}</span><span v-else class="small">อย่างน้อย 10 ตัวอักษร</span></label>
    <template #links><RouterLink class="link" to="/admin/login">กลับไปหน้าเข้าสู่ระบบ</RouterLink></template>
  </AccountCard>
</template>

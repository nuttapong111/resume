<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { messageOf } from '@/application/ports'
import { useServices } from '@/application/services'
import AccountCard from './AccountCard.vue'

const { account } = useServices()
const router = useRouter()
const route = useRoute()
const email = ref('')
const password = ref('')
const busy = ref(false)
const error = ref('')

async function signIn() {
  busy.value = true
  error.value = ''
  try {
    await account.signIn(email.value, password.value)
    const next = String(route.query.next ?? '')
    await router.replace(next.startsWith('/admin') ? next : '/admin')
  } catch (e) {
    error.value = messageOf(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <AccountCard title="เข้าสู่ระบบหลังบ้าน" submit="เข้าสู่ระบบ" :busy="busy" :error="error" @submit="signIn">
    <p v-if="route.query.ready" class="notice" role="status">ตั้งรหัสผ่านแล้ว เข้าสู่ระบบได้เลย</p>
    <label class="field"><span>อีเมล</span><input v-model="email" class="input" type="email" autocomplete="username" required /></label>
    <label class="field"><span>รหัสผ่าน</span><input v-model="password" class="input" type="password" autocomplete="current-password" required /></label>
    <template #links><div class="row between"><RouterLink class="link" to="/admin/setup">ตั้งหรือลืมรหัสผ่าน</RouterLink><RouterLink class="link" to="/">กลับหน้าเว็บ</RouterLink></div></template>
  </AccountCard>
</template>

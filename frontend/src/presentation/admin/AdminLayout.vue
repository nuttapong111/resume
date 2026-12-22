<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useServices } from '@/application/services'

const { account } = useServices()
const router = useRouter()

async function signOut() {
  await account.signOut()
  await router.replace('/admin/login')
}
</script>

<template>
  <div class="admin">
    <header class="topbar">
      <div class="page"><RouterLink class="brand" to="/admin">หลังบ้าน</RouterLink><div class="row" style="--gap: 0 20px"><RouterLink class="link" to="/">ดูหน้าเว็บ</RouterLink><button class="link text" type="button" @click="signOut">ออกจากระบบ</button></div></div>
    </header>
    <main class="page"><slot /></main>
  </div>
</template>

<style scoped>
.admin { min-height: 100vh; background: var(--tint); }
main { padding-block: 32px 64px; }
.text { padding: 0; border: 0; background: none; color: var(--blue); text-decoration: underline; cursor: pointer; }
</style>

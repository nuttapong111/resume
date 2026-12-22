import { createRouter, createWebHistory } from 'vue-router'
import type { Account } from '@/application/ports'
import { profile } from '@/content/profile'
import HomePage from './pages/HomePage.vue'

declare module 'vue-router' {
  interface RouteMeta { title?: string; ownerOnly?: boolean }
}

export function makeRouter(account: Account) {
  const router = createRouter({
    history: createWebHistory(),
    scrollBehavior: (to, _from, saved) => saved ?? (to.hash ? { el: to.hash } : { top: 0 }),
    routes: [
      { path: '/', component: HomePage },
      { path: '/projects/:slug', component: () => import('./pages/ProjectPage.vue'), props: true },
      { path: '/admin/login', component: () => import('./admin/LoginPage.vue'), meta: { title: 'เข้าสู่ระบบ' } },
      { path: '/admin/setup', component: () => import('./admin/SetupPage.vue'), meta: { title: 'ตั้งรหัสผ่าน' } },
      { path: '/admin', component: () => import('./admin/ProjectListPage.vue'), meta: { title: 'หลังบ้าน', ownerOnly: true } },
      { path: '/admin/projects/new', component: () => import('./admin/ProjectFormPage.vue'), meta: { title: 'เพิ่มโปรเจกต์', ownerOnly: true } },
      { path: '/admin/projects/:id', component: () => import('./admin/ProjectFormPage.vue'), props: true, meta: { title: 'แก้ไขโปรเจกต์', ownerOnly: true } },
      { path: '/:rest(.*)*', component: () => import('./pages/NotFoundPage.vue'), meta: { title: 'ไม่พบหน้านี้' } },
    ],
  })
  // The server checks every request as well: this only picks the right page.
  router.beforeEach(async (to) => {
    if (to.meta.ownerOnly && !(await account.signedIn().catch(() => false))) return { path: '/admin/login', query: { next: to.fullPath } }
  })
  router.afterEach((to) => {
    document.title = to.meta.title ? `${to.meta.title} | ${profile.name}` : `${profile.name} | ${profile.role}`
  })
  return router
}

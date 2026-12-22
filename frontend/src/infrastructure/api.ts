import { AppError, type Services } from '@/application/ports'
import { request } from './http'
import { prepareCover } from './image'

const enc = encodeURIComponent

export const apiServices: Services = {
  imageUrl: (id) => `/api/images/${enc(id)}`,
  catalog: {
    list: () => request('GET', '/projects'),
    bySlug: (slug) => request('GET', `/projects/${enc(slug)}`),
  },
  manager: {
    list: () => request('GET', '/admin/projects'),
    get: (id) => request('GET', `/admin/projects/${enc(id)}`),
    save: (p) => (p.id ? request('PUT', `/admin/projects/${enc(p.id)}`, p) : request('POST', '/admin/projects', p)),
    setStatus: (id, status) => request('PATCH', `/admin/projects/${enc(id)}/status`, { status }),
    reorder: (section, ids) => request('PUT', '/admin/projects/order', { section, ids }),
    remove: (id) => request('DELETE', `/admin/projects/${enc(id)}`),
    uploadCover: async (file) => (await request<{ id: string }>('POST', '/admin/images', await prepareCover(file))).id,
  },
  account: {
    async signedIn() {
      try {
        await request('GET', '/auth/session')
        return true
      } catch (e) {
        if (e instanceof AppError && e.status === 401) return false
        throw e
      }
    },
    signIn: (email, password) => request('POST', '/auth/login', { email, password }),
    signOut: () => request('POST', '/auth/logout'),
    setPassword: (code, email, password) => request('POST', '/auth/setup', { code, email, password }),
  },
}

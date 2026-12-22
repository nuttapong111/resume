import { inject, type InjectionKey } from 'vue'
import type { Services } from './ports'

export const servicesKey: InjectionKey<Services> = Symbol('services')

export function useServices(): Services {
  const services = inject(servicesKey)
  if (!services) throw new Error('services are not provided')
  return services
}

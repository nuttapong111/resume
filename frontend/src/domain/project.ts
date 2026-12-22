export type Section = 'company' | 'personal'
export type Status = 'draft' | 'published'

export interface Highlight {
  title: string
  detail: string
}

export interface Project {
  slug: string
  section: Section
  title: string
  summary: string
  organization: string
  period: string
  role: string
  overview: string
  highlights: Highlight[]
  tags: string[]
  clientName: string
  websiteUrl: string
  githubUrl: string
  coverImageId: string
}

export interface ManagedProject extends Project {
  id: string
  status: Status
  hideClient: boolean
}

export const SECTIONS: { id: Section; name: string }[] = [
  { id: 'company', name: 'ผลงานในบริษัท' },
  { id: 'personal', name: 'เว็บที่ผมสร้างเอง' },
]

export function blankProject(): ManagedProject {
  return {
    id: '', slug: '', status: 'draft', section: 'company', title: '', summary: '', organization: '', period: '', role: '',
    overview: '', highlights: [{ title: '', detail: '' }], tags: [], clientName: '', hideClient: true, websiteUrl: '', githubUrl: '', coverImageId: '',
  }
}

export const inSection = <T extends Project>(projects: T[], section: Section): T[] => projects.filter((p) => p.section === section)

/** The project after this one in its own section, going round at the end. */
export function nextProject(projects: Project[], slug: string): Project | undefined {
  const current = projects.find((p) => p.slug === slug)
  if (!current) return undefined
  const same = inSection(projects, current.section)
  const next = same[(same.indexOf(current) + 1) % same.length]
  return next === current ? undefined : next
}

/** The ids of a section after moving one project a step up (-1) or down (1). */
export function movedIds(projects: ManagedProject[], id: string, step: -1 | 1): string[] | undefined {
  const project = projects.find((p) => p.id === id)
  if (!project) return undefined
  const ids = inSection(projects, project.section).map((p) => p.id)
  const from = ids.indexOf(id)
  const to = from + step
  if (to < 0 || to >= ids.length) return undefined
  ids.splice(to, 0, ...ids.splice(from, 1))
  return ids
}

export const parseTags = (text: string): string[] => text.split(',').map((t) => t.trim()).filter(Boolean)

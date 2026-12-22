import type { ManagedProject, Project, Section, Status } from '@/domain/project'

/** What the pages need from the outside. The infrastructure layer implements it. */
export interface ProjectCatalog {
  list(): Promise<Project[]>
  bySlug(slug: string): Promise<Project>
}

export interface ProjectManager {
  list(): Promise<ManagedProject[]>
  get(id: string): Promise<ManagedProject>
  /** Creates the project when it has no id yet. */
  save(project: ManagedProject): Promise<ManagedProject>
  setStatus(id: string, status: Status): Promise<void>
  reorder(section: Section, ids: string[]): Promise<void>
  remove(id: string): Promise<void>
  uploadCover(file: File): Promise<string>
}

export interface Account {
  signedIn(): Promise<boolean>
  signIn(email: string, password: string): Promise<void>
  signOut(): Promise<void>
  setPassword(code: string, email: string, password: string): Promise<void>
}

export interface Services {
  catalog: ProjectCatalog
  manager: ProjectManager
  account: Account
  imageUrl(id: string): string
}

/** A failure with a message that can be shown as it is. */
export class AppError extends Error {
  constructor(
    message: string,
    readonly status = 0,
    readonly fields: Record<string, string> = {},
  ) {
    super(message)
  }
}

export const messageOf = (e: unknown): string => (e instanceof AppError ? e.message : 'เกิดข้อผิดพลาด กรุณาลองใหม่อีกครั้ง')

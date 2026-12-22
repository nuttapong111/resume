import { AppError } from '@/application/ports'

export async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const raw = body instanceof Blob
  let res: Response
  try {
    res = await fetch('/api' + path, {
      method,
      headers: body === undefined || raw ? undefined : { 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : raw ? body : JSON.stringify(body),
    })
  } catch {
    throw new AppError('เชื่อมต่อไม่ได้ กรุณาตรวจอินเทอร์เน็ตแล้วลองใหม่')
  }
  if (res.status === 204) return undefined as T
  const answer = await res.json().catch(() => undefined)
  if (!res.ok || answer === undefined) {
    throw new AppError(answer?.message ?? 'ระบบขัดข้อง กรุณาลองใหม่อีกครั้ง', res.status, answer?.fields)
  }
  return answer as T
}

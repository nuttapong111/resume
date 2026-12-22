import { AppError } from '@/application/ports'

const MAX_WIDTH = 1600

/**
 * Shrinks a photo before it is sent. Drawing it again also turns it the right
 * way up and leaves out hidden data such as where it was taken.
 */
export async function prepareCover(file: File): Promise<Blob> {
  let bitmap: ImageBitmap
  try {
    bitmap = await createImageBitmap(file)
  } catch {
    throw new AppError('เปิดไฟล์นี้ไม่ได้ กรุณาใช้รูป JPG, PNG หรือ WebP')
  }
  const scale = Math.min(1, MAX_WIDTH / bitmap.width)
  const canvas = document.createElement('canvas')
  canvas.width = Math.max(1, Math.round(bitmap.width * scale))
  canvas.height = Math.max(1, Math.round(bitmap.height * scale))
  const ctx = canvas.getContext('2d')
  if (!ctx) throw new AppError('เบราว์เซอร์นี้ย่อรูปไม่ได้')
  ctx.fillStyle = '#ffffff'
  ctx.fillRect(0, 0, canvas.width, canvas.height)
  ctx.drawImage(bitmap, 0, 0, canvas.width, canvas.height)
  bitmap.close()
  const blob = await new Promise<Blob | null>((done) => canvas.toBlob(done, 'image/jpeg', 0.88))
  if (!blob) throw new AppError('ย่อรูปไม่สำเร็จ กรุณาลองรูปอื่น')
  return blob
}

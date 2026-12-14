const MB = 1024 * 1024

export async function prepareImageUpload(file: File, avatar: boolean): Promise<File> {
  const limit = (avatar ? 1 : 3) * MB
  const maxEdge = avatar ? 640 : 2048
  if (file.type.startsWith('image/') && !['image/jpeg', 'image/png', 'image/webp'].includes(file.type)) {
    throw new Error('请选择 JPEG、PNG 或 WebP 图片')
  }
  if (file.size <= (avatar ? 96 : 256) * 1024) return file

  const url = URL.createObjectURL(file)
  try {
    const image = new Image()
    image.src = url
    await image.decode()
    const canvas = document.createElement('canvas')
    const context = canvas.getContext('2d')
    if (context) {
      const scale = Math.min(1, maxEdge / Math.max(image.naturalWidth, image.naturalHeight))
      canvas.width = Math.max(1, Math.round(image.naturalWidth * scale))
      canvas.height = Math.max(1, Math.round(image.naturalHeight * scale))
      context.drawImage(image, 0, 0, canvas.width, canvas.height)
      // WebP preserves transparency in PNG and WebP assets. Browsers that
      // cannot encode WebP return PNG, which also preserves transparency.
      const type = file.type === 'image/jpeg' ? 'image/jpeg' : 'image/webp'
      const blob = await new Promise<Blob | null>(resolve => canvas.toBlob(resolve, type, 0.84))
      if (blob && blob.size > 0 && blob.size < file.size && blob.size <= limit) {
        const extension = blob.type === 'image/jpeg' ? 'jpg' : blob.type === 'image/webp' ? 'webp' : 'png'
        const name = file.name.replace(/\.[^.]+$/, '')
        return new File([blob], `${name}.${extension}`, { type: blob.type, lastModified: file.lastModified })
      }
    }
  } catch { /* A file already within the limit can be validated by the API. */ }
  finally { URL.revokeObjectURL(url) }

  if (file.size <= limit) return file
  throw new Error(avatar ? '头像不能超过 1 MB，请换一张较小的图片' : '图片单张不能超过 3 MB，请换一张较小的图片')
}

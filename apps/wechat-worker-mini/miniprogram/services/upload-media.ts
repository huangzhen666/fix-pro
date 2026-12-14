const MB = 1024 * 1024
const MAX_VIDEO_BYTES = 20 * MB

function fileSize(path: string): number {
  const stats = wx.getFileSystemManager().statSync(path)
  if (Array.isArray(stats) || stats.size <= 0) throw new Error('文件无法读取，请重新选择')
  return stats.size
}

export async function prepareMediaUpload(path: string, kind: 'image' | 'video', selectedSize?: number): Promise<string> {
  const size = selectedSize && selectedSize > 0 ? selectedSize : fileSize(path)
  if (kind === 'video') {
    if (size <= MAX_VIDEO_BYTES) return path
    if (size <= 100 * MB) {
      try {
        // With a quality preset, WeChat does not need manual encoding settings.
        const compressed = await wx.compressVideo({ src: path, quality: 'medium' } as WechatMiniprogram.CompressVideoOption)
        if (fileSize(compressed.tempFilePath) <= MAX_VIDEO_BYTES) return compressed.tempFilePath
      } catch { /* The video must still meet the limit if compression is unavailable. */ }
    }
    throw new Error('视频单个不能超过 20 MB，请剪短后重试')
  }

  const limit = 3 * MB
  const maxEdge = 2048
  if (size <= 256 * 1024) return path
  try {
    const { width, height } = await wx.getImageInfo({ src: path })
    const dimensions = Math.max(width, height) <= maxEdge ? {} :
      width >= height ? { compressedWidth: maxEdge } : { compressedHeight: maxEdge }
    const compressed = await wx.compressImage({ src: path, quality: 82, ...dimensions })
    const compressedSize = fileSize(compressed.tempFilePath)
    if (compressedSize <= limit && compressedSize < size) return compressed.tempFilePath
  } catch { /* Use the selected image if it already meets the upload limit. */ }
  if (size <= limit) return path
  throw new Error('图片单张不能超过 3 MB，请换一张较小的图片')
}

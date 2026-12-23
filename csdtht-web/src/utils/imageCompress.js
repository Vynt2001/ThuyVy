/**
 * Resize and compress an image File in the browser using Canvas.
 * Targets maxWidth = 1280px and WebP (with JPEG fallback) for fast loading.
 */
export async function compressImageFile(file, maxWidth = 1280, quality = 0.82) {
  const dataUrl = await readFileAsDataURL(file)
  const img = await loadImage(dataUrl)

  let width = img.naturalWidth || img.width
  let height = img.naturalHeight || img.height

  if (width > maxWidth) {
    height = Math.round((height * maxWidth) / width)
    width = maxWidth
  }

  const canvas = document.createElement('canvas')
  canvas.width = width
  canvas.height = height

  const ctx = canvas.getContext('2d')
  ctx.fillStyle = '#ffffff'
  ctx.fillRect(0, 0, width, height)
  ctx.drawImage(img, 0, 0, width, height)

  // Prefer WebP; fall back to JPEG if browser cannot encode WebP.
  let blob = await canvasToBlob(canvas, 'image/webp', quality)
  let ext = 'webp'

  if (!blob || blob.type !== 'image/webp') {
    blob = await canvasToBlob(canvas, 'image/jpeg', quality)
    ext = 'jpg'
  }

  if (!blob) {
    throw new Error('Không thể nén hình ảnh trên trình duyệt này.')
  }

  const baseName = (file.name || 'photo').replace(/\.[^.]+$/, '')
  return {
    blob,
    filename: `${baseName}.${ext}`
  }
}

function readFileAsDataURL(file) {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(reader.result)
    reader.onerror = () => reject(new Error('Không thể đọc tệp ảnh.'))
    reader.readAsDataURL(file)
  })
}

function loadImage(src) {
  return new Promise((resolve, reject) => {
    const img = new Image()
    img.onload = () => resolve(img)
    img.onerror = () => reject(new Error('Tệp không phải hình ảnh hợp lệ.'))
    img.src = src
  })
}

function canvasToBlob(canvas, mimeType, quality) {
  return new Promise((resolve) => {
    canvas.toBlob((blob) => resolve(blob), mimeType, quality)
  })
}

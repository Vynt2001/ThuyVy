async function parseResponse(res) {
  const text = await res.text()
  let data = null
  if (text) {
    try {
      data = JSON.parse(text)
    } catch {
      data = { error: text }
    }
  }
  if (!res.ok) {
    const err = new Error(data?.error || 'Có lỗi xảy ra, vui lòng thử lại.')
    err.status = res.status
    throw err
  }
  return data
}

export async function fetchContent() {
  const res = await fetch('/api/content', { cache: 'no-store' })
  return parseResponse(res)
}

export async function checkAuth() {
  const res = await fetch('/api/auth/me', {
    credentials: 'same-origin',
    cache: 'no-store'
  })
  return parseResponse(res)
}

export async function loginAdmin(password) {
  const res = await fetch('/api/auth/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    credentials: 'same-origin',
    body: JSON.stringify({ password })
  })
  return parseResponse(res)
}

export async function logoutAdmin() {
  const res = await fetch('/api/auth/logout', {
    method: 'POST',
    credentials: 'same-origin'
  })
  return parseResponse(res)
}

export async function saveContent(payload) {
  const res = await fetch('/api/admin/content', {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    credentials: 'same-origin',
    body: JSON.stringify(payload)
  })
  return parseResponse(res)
}

export async function uploadBanner(blob, filename) {
  const formData = new FormData()
  formData.append('file', blob, filename)

  const res = await fetch('/api/admin/banner', {
    method: 'POST',
    credentials: 'same-origin',
    body: formData
  })
  return parseResponse(res)
}

export async function deleteBanner() {
  const res = await fetch('/api/admin/banner', {
    method: 'DELETE',
    credentials: 'same-origin'
  })
  return parseResponse(res)
}

export async function uploadImage(blob, filename, caption = '') {
  const formData = new FormData()
  formData.append('file', blob, filename)
  formData.append('caption', caption)

  const res = await fetch('/api/admin/images', {
    method: 'POST',
    credentials: 'same-origin',
    body: formData
  })
  return parseResponse(res)
}

export async function deleteImage(id) {
  const res = await fetch(`/api/admin/images/${encodeURIComponent(id)}`, {
    method: 'DELETE',
    credentials: 'same-origin'
  })
  return parseResponse(res)
}

export function formatTelHref(phone) {
  if (!phone) return '#'
  const digits = String(phone).replace(/[^\d+]/g, '')
  return digits ? `tel:${digits}` : '#'
}

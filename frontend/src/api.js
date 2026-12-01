// Klien API sederhana.
const BASE = import.meta.env.VITE_API_URL || ''

// "Ingat saya" menyimpan sesi di localStorage (tetap ada setelah browser ditutup, sampai token kedaluwarsa);
// tanpa itu sesi disimpan di sessionStorage (hilang saat tab ditutup).
export const session = {
  get: () => JSON.parse(sessionStorage.getItem('sesi') || localStorage.getItem('sesi') || 'null'),
  set: (s, ingat = false) => {
    session.clear()
    ;(ingat ? localStorage : sessionStorage).setItem('sesi', JSON.stringify(s))
  },
  clear: () => { sessionStorage.removeItem('sesi'); localStorage.removeItem('sesi') },
}

export const peran = () => session.get()?.peran
export const bisaTulis = () => ['admin', 'reviewer', 'editor'].includes(peran())
export const bisaReview = () => ['admin', 'reviewer'].includes(peran())

async function request(path, opts = {}) {
  const s = session.get()
  const headers = { ...(opts.headers || {}) }
  if (s?.token) headers.Authorization = `Bearer ${s.token}`
  const res = await fetch(BASE + path, { ...opts, headers })
  if (res.status === 401 && path !== '/api/auth/login') {
    session.clear()
    window.location.href = '/login'
    throw new Error('Sesi berakhir, silakan login kembali')
  }
  if (res.status === 204) return { ok: true, status: 204, body: null }
  const ctype = res.headers.get('content-type') || ''
  const body = ctype.includes('application/json') ? await res.json() : await res.blob()
  return { ok: res.ok, status: res.status, body }
}

function json(method, path, data) {
  return request(path, {
    method,
    headers: { 'Content-Type': 'application/json' },
    body: data ? JSON.stringify(data) : undefined,
  })
}

async function must(p) {
  const r = await p
  if (!r.ok) throw new Error(r.body?.error || `Gagal (${r.status})`)
  return r.body
}

function multipart(path, data, file) {
  const fd = new FormData()
  fd.append('data', JSON.stringify(data)) // harus sebelum file
  fd.append('file', file, file.name)
  return must(request(path, { method: 'POST', body: fd }))
}

const qs = (p) => new URLSearchParams(Object.entries(p).filter(([, v]) => v !== '' && v != null))

export const api = {
  login: (username, password) => must(json('POST', '/api/auth/login', { username, password })),
  logout: () => json('POST', '/api/auth/logout').catch(() => {}),
  ringkasan: () => must(request('/api/ringkasan')),
  statistik: () => must(request('/api/statistik')),
  notifikasi: () => must(request('/api/notifikasi')),
  bacaNotifikasi: (id) => must(json('POST', `/api/notifikasi/${id || 'semua'}/baca`)),
  alur: (semua) => must(request('/api/alur' + (semua ? '?semua=1' : ''))),
  simpanAlur: (a) => must(json(a.id ? 'PUT' : 'POST', a.id ? `/api/alur/${a.id}` : '/api/alur', a)),
  verifikasi: (kode) => fetch(`${BASE}/api/verifikasi/${encodeURIComponent(kode)}`).then(async (r) => {
    const b = await r.json().catch(() => ({}))
    if (!r.ok) throw new Error(b.error || `Gagal (${r.status})`)
    return b
  }),
  kategori: () => must(request('/api/kategori')),
  tag: () => must(request('/api/tag')),
  // ---- folder ----
  folder: (parentId) => must(request('/api/folder?' + qs({ parent_id: parentId }))),
  buatFolder: (nama, parentId) => must(json('POST', '/api/folder', { nama, parent_id: parentId || null })),
  ubahFolder: (id, d) => must(json('PUT', `/api/folder/${id}`, d)),
  hapusFolder: (id) => must(json('DELETE', `/api/folder/${id}`)),
  // ---- dokumen ----
  dokumen: (params) => must(request('/api/dokumen?' + qs(params))),
  detail: (id) => must(request(`/api/dokumen/${id}`)),
  unggah: (meta, file) => multipart('/api/dokumen', meta, file),
  ubahDokumen: (id, meta) => must(json('PUT', `/api/dokumen/${id}`, meta)),
  hapusDokumen: (id) => must(json('DELETE', `/api/dokumen/${id}`)),
  unggahVersi: (id, catatan, file) => multipart(`/api/dokumen/${id}/versi`, { catatan }, file),
  file: (id, versi, inline, asli) => must(request(`/api/dokumen/${id}/versi/${versi}/file?` + qs({ inline: inline ? 1 : '', asli: asli ? 1 : '' }))),
  ajukan: (id, catatan, alurId) => must(json('POST', `/api/dokumen/${id}/ajukan`, { catatan, alur_id: alurId ? Number(alurId) : 0 })),
  // ---- persetujuan ----
  persetujuan: (params) => must(request('/api/persetujuan?' + qs(params))),
  putuskan: (id, keputusan, catatan) => must(json('POST', `/api/persetujuan/${id}/putuskan`, { keputusan, catatan })),
  batalReview: (id) => must(json('POST', `/api/persetujuan/${id}/batal`)),
  // ---- admin ----
  pengguna: () => must(request('/api/pengguna')),
  tambahPengguna: (d) => must(json('POST', '/api/pengguna', d)),
  ubahPengguna: (id, d) => must(json('PUT', `/api/pengguna/${id}`, d)),
  resetPassword: (id, password) => must(json('POST', `/api/pengguna/${id}/password`, { password })),
  audit: (params) => must(request('/api/audit?' + qs(params))),
  aksiAudit: () => must(request('/api/audit/aksi')),
}

// unduh menyimpan blob sebagai file di komputer pengguna.
export function simpanBlob(blob, nama) {
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = nama
  a.click()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}

export const ukuran = (b) => {
  if (b < 1024) return `${b} B`
  if (b < 1048576) return `${(b / 1024).toFixed(1)} KB`
  if (b < 1073741824) return `${(b / 1048576).toFixed(1)} MB`
  return `${(b / 1073741824).toFixed(2)} GB`
}

export const formatKode = (k) => (k || '').replace(/-/g, '').toUpperCase().match(/.{1,4}/g)?.join('-') || ''

export const tgl = (s) => s ? new Date(s).toLocaleString('id-ID', { dateStyle: 'medium', timeStyle: 'short' }) : '-'

export const LABEL_STATUS = { draf: 'Draf', review: 'Direview', disetujui: 'Disetujui', ditolak: 'Ditolak', menunggu: 'Menunggu', dibatalkan: 'Dibatalkan' }
export const LABEL_PERAN = { admin: 'Admin', reviewer: 'Reviewer', editor: 'Editor', viewer: 'Viewer' }

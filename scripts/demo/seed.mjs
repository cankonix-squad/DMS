// Mengisi data demo realistis (Aerofood ACS / katering penerbangan) lewat API, lalu memundurkan tanggal
// agar dashboard menampilkan riwayat ±11 bulan.
//
//   cd scripts/demo && npm install
//   set -a; . ../../.env; set +a
//   node seed.mjs --reset          # HAPUS semua data kecuali akun admin, lalu isi ulang
//
// Variabel: API (default http://localhost:8090), DATABASE_URL, ADMIN_USERNAME, ADMIN_PASSWORD,
// DEMO_PASSWORD (password semua akun demo; default acak, dicetak di akhir), STORAGE_DIR.
// Setelah selesai, restart backend agar PDF yang disetujui dicap ulang dengan tanggal yang sudah dimundurkan.
import pg from 'pg'
import { randomBytes } from 'node:crypto'
import { rm } from 'node:fs/promises'

const API = process.env.API || 'http://localhost:8090'
const ADMIN = process.env.ADMIN_USERNAME || 'admin'
const PASS = process.env.DEMO_PASSWORD || 'Demo-' + randomBytes(4).toString('hex')
const reset = process.argv.includes('--reset')
if (!process.env.DATABASE_URL || !process.env.ADMIN_PASSWORD) { console.error('DATABASE_URL dan ADMIN_PASSWORD wajib diisi'); process.exit(1) }

const db = new pg.Client({ connectionString: process.env.DATABASE_URL })
await db.connect()

// ---------- reset ----------
const { rows: [{ n }] } = await db.query('SELECT count(*)::int n FROM dokumen')
if (n > 0 && !reset) { console.error(`Sudah ada ${n} dokumen. Jalankan dengan --reset untuk menghapus dan mengisi ulang.`); process.exit(1) }
if (reset) {
  await db.query(`TRUNCATE notifikasi, persetujuan_tahap, persetujuan, dokumen_versi, dokumen, folder, alur_tahap, alur, audit_log RESTART IDENTITY CASCADE`)
  await db.query(`DELETE FROM pengguna WHERE username <> $1`, [ADMIN])
  if (process.env.STORAGE_DIR) await rm(process.env.STORAGE_DIR, { recursive: true, force: true })
  console.log('data lama dihapus')
}

// ---------- klien API ----------
async function call(token, method, path, body, form) {
  const headers = token ? { Authorization: `Bearer ${token}` } : {}
  if (body) headers['Content-Type'] = 'application/json'
  const r = await fetch(API + path, { method, headers, body: form || (body ? JSON.stringify(body) : undefined) })
  const t = await r.text()
  if (!r.ok) throw new Error(`${method} ${path} → ${r.status} ${t}`)
  return t ? JSON.parse(t) : null
}
const tokens = {}
async function as(user) {
  if (!tokens[user]) tokens[user] = (await call(null, 'POST', '/api/auth/login', { username: user, password: user === ADMIN ? process.env.ADMIN_PASSWORD : PASS })).token
  const t = tokens[user]
  return { get: (p) => call(t, 'GET', p), post: (p, b) => call(t, 'POST', p, b || {}), form: (p, f) => call(t, 'POST', p, null, f) }
}

// ---------- PDF teks sederhana (tanpa dependensi) ----------
function pdf(judul, nomor, baris) {
  const esc = (s) => s.replace(/[\\()]/g, (c) => '\\' + c).replace(/[^\x20-\x7e]/g, '-')
  const wrap = (s, w = 92) => { const out = []; let cur = ''; for (const k of s.split(' ')) { if ((cur + ' ' + k).trim().length > w) { out.push(cur); cur = k } else cur = (cur + ' ' + k).trim() } out.push(cur); return out }
  const ops = []
  const txt = (x, y, size, font, s) => ops.push(`BT /${font} ${size} Tf ${x} ${y} Td (${esc(s)}) Tj ET`)
  ops.push('0.043 0.165 0.369 rg 0 800 595 42 re f', '0.914 0.698 0.227 rg 0 796 595 4 re f')
  txt(40, 815, 14, 'F2', 'AEROFOOD ACS'); txt(400, 815, 9, 'F1', 'Document Management System')
  txt(40, 765, 15, 'F2', judul); txt(40, 747, 10, 'F1', `Nomor: ${nomor}`)
  ops.push('0.8 0.84 0.9 RG 40 738 m 555 738 l S')
  let y = 716
  for (const b of baris) {
    const head = b.startsWith('#')
    for (const l of wrap(head ? b.slice(1).trim() : b)) { if (y < 170) break; txt(40, y, head ? 11 : 10, head ? 'F2' : 'F1', l); y -= head ? 18 : 14 }
    y -= 4
  }
  txt(40, 40, 8, 'F1', 'Dokumen contoh untuk keperluan demo aplikasi. Bukan dokumen resmi.')
  const stream = ops.join('\n')
  const objs = ['<</Type/Catalog/Pages 2 0 R>>', '<</Type/Pages/Kids[3 0 R]/Count 1>>',
    '<</Type/Page/Parent 2 0 R/MediaBox[0 0 595 842]/Resources<</Font<</F1 4 0 R/F2 5 0 R>>>>/Contents 6 0 R>>',
    '<</Type/Font/Subtype/Type1/BaseFont/Helvetica/Encoding/WinAnsiEncoding>>', '<</Type/Font/Subtype/Type1/BaseFont/Helvetica-Bold/Encoding/WinAnsiEncoding>>',
    `<</Length ${Buffer.byteLength(stream)}>>\nstream\n${stream}\nendstream`]
  let out = '%PDF-1.4\n'; const off = []
  objs.forEach((o, i) => { off.push(Buffer.byteLength(out)); out += `${i + 1} 0 obj\n${o}\nendobj\n` })
  const x = Buffer.byteLength(out)
  out += `xref\n0 ${objs.length + 1}\n0000000000 65535 f \n` + off.map((o) => String(o).padStart(10, '0') + ' 00000 n \n').join('')
  out += `trailer\n<</Size ${objs.length + 1}/Root 1 0 R>>\nstartxref\n${x}\n%%EOF\n`
  return Buffer.from(out, 'latin1')
}
const berkas = (nama, buf) => new Blob([buf], { type: 'application/pdf' })

// ---------- pengguna, alur, folder ----------
const admin = await as(ADMIN)
const USERS = [
  ['rina', 'Rina Wulandari', 'editor', 'Document Control Officer'],
  ['fajar', 'Fajar Nugroho', 'editor', 'Production Supervisor'],
  ['hendra', 'Hendra Gunawan', 'reviewer', 'QA Supervisor'],
  ['andi', 'Andi Pratama, S.TP.', 'reviewer', 'QA & Food Safety Manager'],
  ['bambang', 'Bambang Setiawan', 'reviewer', 'Operations Manager'],
  ['yusuf', 'Ir. Yusuf Hakim, M.M.', 'reviewer', 'General Manager'],
  ['dewi', 'Dewi Lestari', 'viewer', 'Staf Produksi'],
]
const uid = {}
for (const [username, nama, peran, jabatan] of USERS) await admin.post('/api/pengguna', { username, nama, peran, jabatan, password: PASS })
for (const u of await admin.get('/api/pengguna')) uid[u.username] = u.id

const alurMutu = (await admin.post('/api/alur', { nama: 'Dokumen Mutu (SOP / IK)', deskripsi: 'SOP, instruksi kerja, dan rencana HACCP', aktif: true, tahap: [
  { nama: 'Review QA Supervisor', penyetuju_id: uid.hendra }, { nama: 'Persetujuan QA Manager', penyetuju_id: uid.andi }, { nama: 'Pengesahan General Manager', penyetuju_id: uid.yusuf }] })).id
const alurKontrak = (await admin.post('/api/alur', { nama: 'Kontrak & Pengadaan', deskripsi: 'Perjanjian maskapai dan kontrak pemasok', aktif: true, tahap: [
  { nama: 'Review Operations Manager', penyetuju_id: uid.bambang }, { nama: 'Pengesahan General Manager', penyetuju_id: uid.yusuf }] })).id
const STAGES = { [alurMutu]: ['hendra', 'andi', 'yusuf'], [alurKontrak]: ['bambang', 'yusuf'], 0: ['hendra'] }

const rina = await as('rina')
const folder = {}
for (const [k, nama, parent] of [['qa', 'Quality Assurance & Food Safety'], ['sop', 'SOP & Instruksi Kerja', 'qa'], ['sert', 'Sertifikasi', 'qa'],
  ['ops', 'Operasional Produksi'], ['kontrak', 'Kontrak Maskapai'], ['vendor', 'Pengadaan & Vendor'], ['sdm', 'SDM & Pelatihan']])
  folder[k] = (await rina.post('/api/folder', { nama, parent_id: parent ? folder[parent] : null })).id

// ---------- dokumen ----------
// alur: id alur atau 0 (review umum). akhir: draf | review:<tahap disetujui> | ditolak:<tahap> | disetujui. hari: berapa hari lalu dibuat.
const D = (o) => o
const DOCS = [
  D({ f: 'sop', oleh: 'rina', judul: 'SOP Penerimaan Bahan Baku', no: 'SOP-QA-001', kat: 'SOP', tags: ['bahan baku', 'food safety'], alur: alurMutu, akhir: 'disetujui', hari: 320, revisi: { hari: 40, catatan: 'Revisi batas suhu penerimaan daging beku' },
    isi: ['#1. Tujuan', 'Menjamin seluruh bahan baku yang diterima memenuhi spesifikasi mutu, keamanan pangan, dan kehalalan sebelum disimpan atau diolah.',
      '#2. Ruang Lingkup', 'Berlaku untuk penerimaan daging, unggas, ikan, sayur, buah, produk susu, dan bahan kering di area receiving.',
      '#3. Prosedur', 'Petugas receiving memeriksa surat jalan, sertifikat halal, dan certificate of analysis pemasok.', 'Suhu produk beku harus -18 C atau lebih rendah; produk dingin 0 sampai 5 C. Produk di luar batas ditolak dan dicatat pada formulir penolakan.',
      'Kemasan diperiksa terhadap kerusakan, kebocoran, dan tanggal kedaluwarsa. Sampel diambil sesuai rencana sampling QA.', '#4. Rekaman', 'Formulir Penerimaan Bahan Baku (F-QA-001) dan Log Suhu Receiving (F-QA-002) disimpan minimal 2 tahun.'] }),
  D({ f: 'sop', oleh: 'rina', judul: 'SOP Pengendalian Suhu Cold Storage', no: 'SOP-QA-004', kat: 'SOP', tags: ['cold chain', 'suhu'], alur: alurMutu, akhir: 'disetujui', hari: 255,
    isi: ['#1. Tujuan', 'Menjaga rantai dingin bahan baku dan produk jadi agar bebas dari pertumbuhan mikroba patogen.', '#2. Batas Kritis', 'Chiller 0-5 C, freezer -18 C atau lebih rendah, blast chiller menurunkan suhu inti makanan dari 60 C ke 5 C dalam 90 menit.',
      '#3. Pemantauan', 'Suhu dicatat setiap 2 jam oleh petugas shift. Data logger otomatis mengirim alarm bila suhu menyimpang lebih dari 15 menit.', '#4. Tindakan Koreksi', 'Produk yang terpapar suhu di luar batas dikarantina dan dievaluasi QA sebelum diputuskan dilepas atau dimusnahkan.'] }),
  D({ f: 'sop', oleh: 'fajar', judul: 'Rencana HACCP Produksi Hot Meal', no: 'HACCP-PRD-002', kat: 'HACCP', tags: ['haccp', 'hot meal'], alur: alurMutu, akhir: 'review:1', hari: 6,
    isi: ['#Deskripsi Produk', 'Hidangan panas (nasi, lauk berprotein, sayur) untuk penumpang kelas ekonomi dan bisnis, disajikan setelah dipanaskan ulang di pesawat.',
      '#CCP 1 - Pemasakan', 'Suhu inti minimal 75 C selama 2 menit. Diverifikasi dengan termometer probe terkalibrasi.', '#CCP 2 - Pendinginan Cepat', 'Dari 60 C ke 5 C maksimal 90 menit menggunakan blast chiller.',
      '#CCP 3 - Penyimpanan Sebelum Loading', 'Produk jadi disimpan pada 0-5 C dan diberangkatkan maksimal 24 jam setelah produksi.'] }),
  D({ f: 'sop', oleh: 'fajar', judul: 'IK Pencucian & Sanitasi Peralatan Dapur', no: 'IK-PRD-011', kat: 'Instruksi Kerja', tags: ['sanitasi'], alur: alurMutu, akhir: 'ditolak:1', hari: 18, tolak: 'Konsentrasi larutan klorin belum dicantumkan (ppm) dan belum ada langkah verifikasi ATP swab. Mohon dilengkapi.',
    isi: ['#Langkah Kerja', 'Bersihkan sisa makanan dari peralatan. Cuci dengan deterjen pada air 45-50 C. Bilas dengan air bersih.', 'Rendam dalam larutan sanitizer berbasis klorin selama 2 menit. Tiriskan di rak tanpa dilap.'] }),
  D({ f: 'sert', oleh: 'rina', judul: 'Sertifikat Halal Dapur Produksi', no: 'SH-2026-0412', kat: 'Sertifikat', tags: ['halal', 'sertifikasi'], alur: 0, akhir: 'disetujui', hari: 210,
    isi: ['#Ringkasan Sertifikat', 'Ruang lingkup: produksi makanan katering penerbangan, termasuk hot meal, cold meal, bakery, dan pastry.', 'Masa berlaku 4 tahun sejak tanggal terbit. Sistem Jaminan Produk Halal dipantau oleh Tim Halal internal.',
      '#Catatan', 'Salinan ini merupakan arsip internal. Dokumen asli disimpan oleh Document Control.'] }),
  D({ f: 'qa', oleh: 'rina', judul: 'Laporan Audit Internal Keamanan Pangan Q3 2026', no: 'AUD-QA-2026-03', kat: 'Laporan', tags: ['audit', 'food safety'], alur: alurMutu, akhir: 'disetujui', hari: 58,
    isi: ['#Ringkasan', 'Audit internal dilakukan pada 8-10 September 2026 terhadap area receiving, hot kitchen, cold kitchen, bakery, dan dispatch.', 'Ditemukan 0 temuan mayor, 4 temuan minor, dan 6 observasi.',
      '#Temuan Minor', '1. Kalibrasi dua termometer probe melewati jadwal. 2. Label tanggal produksi pada 3 tray tidak terbaca. 3. Rekaman pembersihan hood exhaust tidak lengkap. 4. Satu pintu chiller tidak menutup rapat.',
      '#Tindak Lanjut', 'Seluruh temuan wajib ditutup paling lambat 30 hari setelah laporan diterbitkan.'] }),
  D({ f: 'ops', oleh: 'fajar', judul: 'SOP Pengemasan Meal Tray Kelas Ekonomi', no: 'SOP-PRD-007', kat: 'SOP', tags: ['pengemasan', 'meal tray'], alur: alurMutu, akhir: 'disetujui', hari: 150,
    isi: ['#Komposisi Tray', 'Main course, salad, roti, mentega, dessert, air mineral 220 ml, dan cutlery kit sesuai spesifikasi maskapai.', '#Prosedur', 'Penataan mengikuti foto standar (menu spec). Casserole hot meal ditutup foil dan diberi label penerbangan, tanggal, serta kode menu.',
      'Tray dimasukkan ke trolley sesuai loading plan dan disegel sebelum dikirim ke pesawat.'] }),
  D({ f: 'ops', oleh: 'fajar', judul: 'Jadwal Produksi & Loading Desember 2026', no: 'JDW-OPS-2612', kat: 'Jadwal', tags: ['jadwal', 'loading'], alur: alurKontrak, akhir: 'review:0', hari: 2,
    isi: ['#Ringkasan', 'Perkiraan 1.240 penerbangan dan 186.000 porsi selama Desember 2026, naik 18% dibanding bulan sebelumnya karena musim liburan.', 'Penambahan shift malam di hot kitchen mulai 15 Desember. Loading dibagi ke 3 gelombang: 03.00, 09.00, dan 15.00.'] }),
  D({ f: 'ops', oleh: 'fajar', judul: 'IK Penanganan Special Meal & Alergen', no: 'IK-PRD-015', kat: 'Instruksi Kerja', tags: ['special meal', 'alergen'], alur: alurMutu, akhir: 'draf', hari: 1,
    isi: ['#Jenis Special Meal', 'VGML (vegetarian), DBML (diabetes), GFML (bebas gluten), NLML (bebas laktosa), CHML (anak).', '#Pencegahan Kontaminasi Silang', 'Special meal diproduksi di meja terpisah dengan peralatan berkode warna ungu dan dikemas dengan stiker nama penumpang.'] }),
  D({ f: 'kontrak', oleh: 'rina', judul: 'Perjanjian Kerja Sama Katering - Nusantara Air', no: 'PKS-ACS-2026-021', kat: 'Kontrak', tags: ['maskapai', 'kontrak'], alur: alurKontrak, akhir: 'disetujui', hari: 190,
    isi: ['#Para Pihak', 'Aerofood ACS sebagai penyedia jasa katering penerbangan dan Nusantara Air (maskapai fiktif untuk contoh) sebagai pengguna jasa.', '#Ruang Lingkup', 'Penyediaan makanan dan minuman penumpang serta awak untuk penerbangan dari bandara Soekarno-Hatta.',
      '#Jangka Waktu', 'Tiga tahun sejak penandatanganan dan dapat diperpanjang atas kesepakatan para pihak.', '#Standar Layanan', 'Ketepatan waktu loading minimal 99,5% dan keluhan mutu makanan maksimal 3 per 10.000 porsi.'] }),
  D({ f: 'kontrak', oleh: 'rina', judul: 'Addendum Harga Menu 2027 - Nusantara Air', no: 'ADD-PKS-2026-021-01', kat: 'Kontrak', tags: ['maskapai', 'harga'], alur: alurKontrak, akhir: 'review:1', hari: 4,
    isi: ['#Perubahan', 'Penyesuaian harga menu kelas ekonomi sebesar 4,5% dan kelas bisnis 3,8% berlaku mulai 1 Januari 2027.', 'Penyesuaian didasarkan pada kenaikan harga bahan baku protein dan biaya energi.'] }),
  D({ f: 'vendor', oleh: 'rina', judul: 'Kontrak Pemasok Daging Ayam Halal 2026', no: 'KTR-PGD-2026-007', kat: 'Kontrak', tags: ['pemasok', 'halal'], alur: alurKontrak, akhir: 'disetujui', hari: 280,
    isi: ['#Spesifikasi', 'Karkas dan potongan ayam halal, suhu kirim maksimal 4 C, dilengkapi sertifikat halal dan NKV pemasok.', '#Pengiriman', 'Setiap hari pukul 04.00-06.00 di area receiving. Produk yang tidak sesuai spesifikasi dikembalikan atas biaya pemasok.'] }),
  D({ f: 'vendor', oleh: 'rina', judul: 'Evaluasi Kinerja Vendor Sayur Segar 2026', no: 'EVL-PGD-2026-03', kat: 'Laporan', tags: ['vendor', 'evaluasi'], alur: alurKontrak, akhir: 'ditolak:0', hari: 24, tolak: 'Mohon lampirkan data tingkat penolakan per bulan dan rekomendasi vendor pengganti sebelum diajukan kembali.',
    isi: ['#Ringkasan', 'Evaluasi tiga vendor sayur segar berdasarkan mutu, ketepatan waktu, dan harga selama Januari-September 2026.'] }),
  D({ f: 'sdm', oleh: 'rina', judul: 'Modul Pelatihan Higiene Penjamah Makanan', no: 'MOD-SDM-003', kat: 'Modul', tags: ['pelatihan', 'higiene'], alur: alurMutu, akhir: 'disetujui', hari: 110,
    isi: ['#Materi', '1. Kebersihan diri dan cuci tangan 6 langkah. 2. Penggunaan APD. 3. Bahaya biologis, kimia, dan fisik. 4. Pelaporan penyakit menular.', '#Evaluasi', 'Peserta dinyatakan lulus dengan nilai post-test minimal 80. Pelatihan ulang dilakukan setiap 12 bulan.'] }),
  D({ f: 'sdm', oleh: 'rina', judul: 'Jadwal Pelatihan Food Safety Semester I 2027', no: 'JDW-SDM-2701', kat: 'Jadwal', tags: ['pelatihan'], alur: alurMutu, akhir: 'draf', hari: 0,
    isi: ['#Rencana', 'Pelatihan HACCP dasar untuk 120 karyawan produksi pada Januari-Maret 2027, dibagi dalam 8 angkatan.'] }),
  D({ f: 'qa', oleh: 'rina', judul: 'Surat Edaran Kewajiban APD di Area Produksi', no: 'SE-GM-2026-014', kat: 'Surat Edaran', tags: ['apd', 'keselamatan'], alur: alurMutu, akhir: 'disetujui', hari: 85,
    isi: ['#Isi Edaran', 'Seluruh karyawan, tamu, dan auditor wajib memakai penutup kepala, masker, sarung tangan, dan sepatu keselamatan selama berada di area produksi.', 'Pelanggaran akan dicatat dan ditindaklanjuti sesuai peraturan perusahaan.'] }),
]

const ditunda = [] // [dokId, hari, jedaJam per tahap]
async function proses(dokId, d, catatan) {
  const pengaju = await as(d.oleh)
  await pengaju.post(`/api/dokumen/${dokId}/ajukan`, { catatan, alur_id: d.alur })
  const [akhir, n] = d.akhir.split(':')
  const stages = STAGES[d.alur]
  const lulus = akhir === 'disetujui' ? stages.length : Number(n || 0)
  for (let i = 0; i <= Math.min(lulus, stages.length - 1); i++) {
    const tolak = akhir === 'ditolak' && i === lulus
    if (akhir === 'review' && i === lulus) break
    const p = await as(stages[i])
    const list = await p.get('/api/persetujuan?status=menunggu')
    const item = list.find((x) => x.dokumen_id === dokId)
    await p.post(`/api/persetujuan/${item.id}/putuskan`, tolak ? { keputusan: 'ditolak', catatan: d.tolak } : { keputusan: 'disetujui', catatan: ['Sudah sesuai.', 'Lanjutkan.', 'Disetujui.'][i % 3] })
    if (tolak) break
  }
}

for (const d of DOCS) {
  const fd = new FormData()
  fd.append('data', JSON.stringify({ folder_id: folder[d.f], judul: d.judul, deskripsi: `${d.no} - ${d.kat}`, kategori: d.kat, tags: d.tags }))
  fd.append('file', berkas(d.no, pdf(d.judul, d.no, d.isi)), `${d.no}.pdf`)
  const dok = await (await as(d.oleh)).form('/api/dokumen', fd)
  const id = dok.id
  if (d.revisi) {
    await proses(id, { ...d, akhir: 'disetujui' }, 'Pengajuan awal')
    ditunda.push([id, d.hari, 1])
    const fd2 = new FormData()
    fd2.append('data', JSON.stringify({ catatan: d.revisi.catatan }))
    fd2.append('file', berkas(d.no, pdf(d.judul + ' (Rev. 01)', d.no + ' Rev.01', [...d.isi, '#Riwayat Revisi', 'Rev. 01: ' + d.revisi.catatan + '.'])), `${d.no}-Rev01.pdf`)
    await (await as(d.oleh)).form(`/api/dokumen/${id}/versi`, fd2)
    await proses(id, d, d.revisi.catatan)
    ditunda.push([id, d.revisi.hari, 2])
  } else {
    if (d.akhir !== 'draf') await proses(id, d, 'Mohon direview.')
    ditunda.push([id, d.hari, 0])
  }
  console.log(`✓ ${d.judul} (${d.akhir})`)
}

// ---------- mundurkan tanggal ----------
// Semua aksi terjadi barusan; geser per dokumen (atau per versi bila ada revisi) ke "hari" lalu,
// dan beri jeda beberapa jam antar tahap persetujuan agar rata-rata waktu persetujuan realistis.
for (const [id, hari, versi] of ditunda) {
  const geser = `interval '${hari} days' - interval '${(id * 37) % 300} minutes'`
  const vf = versi ? `AND versi = ${versi}` : ''
  if (versi <= 1) await db.query(`UPDATE dokumen SET dibuat_pada = dibuat_pada - ${geser} WHERE id = $1`, [id])
  await db.query(`UPDATE dokumen_versi SET diunggah_pada = diunggah_pada - ${geser} WHERE dokumen_id = $1 ${vf}`, [id])
  await db.query(`UPDATE persetujuan SET diajukan_pada = diajukan_pada - ${geser} WHERE dokumen_id = $1 ${vf}`, [id])
  // tiap tahap ke-k diputuskan k × (3..20) jam setelah diajukan
  await db.query(`UPDATE persetujuan_tahap t SET diputuskan_pada = p.diajukan_pada + (t.urutan * (3 + (p.id * 7 + t.urutan * 5) % 18)) * interval '1 hour'
    FROM persetujuan p WHERE p.id = t.persetujuan_id AND p.dokumen_id = $1 ${vf.replace('versi', 'p.versi')} AND t.diputuskan_pada IS NOT NULL`, [id])
  await db.query(`UPDATE persetujuan p SET diputuskan_pada = (SELECT max(diputuskan_pada) FROM persetujuan_tahap WHERE persetujuan_id = p.id)
    WHERE dokumen_id = $1 ${vf} AND diputuskan_pada IS NOT NULL`, [id])
  await db.query(`UPDATE dokumen_versi v SET disahkan_pada = p.diputuskan_pada, path_sah = NULL, sha256_sah = NULL, ukuran_sah = NULL
    FROM persetujuan p WHERE p.dokumen_id = v.dokumen_id AND p.versi = v.versi AND p.status = 'disetujui' AND v.dokumen_id = $1 ${vf.replace('versi', 'v.versi')}`, [id])
  if (versi !== 1) await db.query(`UPDATE notifikasi SET dibuat_pada = dibuat_pada - ${geser}, dibaca = ${hari > 3} WHERE tautan = '/dokumen/' || $1::text`, [id])
}
await db.query(`UPDATE audit_log a SET waktu = COALESCE((SELECT diunggah_pada FROM dokumen_versi v WHERE v.dokumen_id::text = a.objek_id ORDER BY versi DESC LIMIT 1), waktu)
  WHERE objek = 'dokumen'`)
await db.query(`UPDATE dokumen d SET diperbarui_pada = GREATEST(d.dibuat_pada, COALESCE((SELECT max(COALESCE(p.diputuskan_pada, p.diajukan_pada)) FROM persetujuan p WHERE p.dokumen_id = d.id), d.dibuat_pada))`)
await db.end()

console.log(`\nSelesai: ${DOCS.length} dokumen, ${USERS.length} akun demo (password: ${PASS}).`)
console.log('Restart backend agar PDF yang disetujui dicap ulang dengan tanggal persetujuannya.')
for (const [u, n, p, j] of USERS) console.log(`  ${u.padEnd(8)} ${p.padEnd(9)} ${n} - ${j}`)

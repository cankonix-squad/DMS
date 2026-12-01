import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { api, formatKode, tgl } from '../api'
import { BRAND } from '../brand'
import LogoBrand from '../components/LogoBrand'

// Halaman publik (tanpa login) yang dibuka dari QR code pada dokumen bercap.
export default function Verifikasi() {
  const { kode } = useParams()
  const [v, setV] = useState(null)
  const [err, setErr] = useState('')
  const [cocok, setCocok] = useState(null) // null | {ok, nama}

  useEffect(() => { api.verifikasi(kode).then(setV).catch((e) => setErr(e.message)) }, [kode])

  // Mencocokkan file yang dimiliki pembaca dengan sidik jari (SHA-256) yang tercatat, tanpa mengunggah file.
  async function periksa(file) {
    if (!file) return
    const buf = await file.arrayBuffer()
    const hash = [...new Uint8Array(await crypto.subtle.digest('SHA-256', buf))].map((b) => b.toString(16).padStart(2, '0')).join('')
    setCocok({ ok: hash === v.sha256_sah || hash === v.sha256, nama: file.name })
  }

  return (
    <div className="verif">
      <header className="verif-head">
        <LogoBrand />
        <div><b>Verifikasi Dokumen</b><span>{BRAND.aplikasi}</span></div>
      </header>
      <main className="verif-main">
        {!v && !err && <p className="muted">Memeriksa kode…</p>}
        {err && (
          <div className="verif-card bad">
            <div className="verif-badge bad">✕</div>
            <h1>Dokumen tidak terverifikasi</h1>
            <p>Kode <b className="mono">{formatKode(kode)}</b> tidak terdaftar di sistem. Dokumen ini mungkin bukan dokumen resmi, atau kodenya salah ketik.</p>
          </div>
        )}
        {v && (
          <div className={`verif-card ${v.berlaku ? 'ok' : 'bad'}`}>
            <div className={`verif-badge ${v.berlaku ? 'ok' : 'bad'}`}>{v.berlaku ? '✓' : '!'}</div>
            <h1>{v.berlaku ? 'Dokumen asli dan sah' : 'Dokumen tidak berlaku'}</h1>
            {v.keterangan && <p className="verif-note">{v.keterangan}</p>}
            <dl className="meta">
              <dt>Judul</dt><dd><b>{v.judul}</b></dd>
              {v.kategori && <><dt>Kategori</dt><dd>{v.kategori}</dd></>}
              <dt>Versi</dt><dd>v{v.versi} · {v.nama_file}</dd>
              <dt>Disahkan</dt><dd>{tgl(v.disahkan_pada)}</dd>
              <dt>Diajukan oleh</dt><dd>{v.pengaju || '-'}</dd>
              <dt>Kode</dt><dd className="mono">{formatKode(v.kode)}</dd>
            </dl>
            {v.tahap.length > 0 && <>
              <h2>Rangkaian persetujuan · {v.alur_nama}</h2>
              <ol className="stepper">
                {v.tahap.map((t) => (
                  <li key={t.urutan} className={`step ${t.status}`}>
                    <span className="dot">{t.status === 'disetujui' ? '✓' : t.urutan}</span>
                    <div><b>{t.nama}</b>
                      <div className="muted">{t.nama_pemutus || t.nama_penyetuju}{t.jabatan && ` · ${t.jabatan}`}</div>
                      <div className="muted">{tgl(t.diputuskan_pada)}</div></div>
                  </li>
                ))}
              </ol>
            </>}
            <h2>Cocokkan file yang Anda pegang</h2>
            <p className="muted">Pilih file PDF yang Anda terima. File diperiksa di perangkat Anda dan tidak diunggah.</p>
            <input type="file" onChange={(e) => periksa(e.target.files[0])} />
            {cocok && (cocok.ok
              ? <div className="alert ok">✓ <b>{cocok.nama}</b> identik dengan dokumen yang disahkan.</div>
              : <div className="alert error">✕ <b>{cocok.nama}</b> berbeda dengan dokumen yang disahkan. File mungkin telah diubah.</div>)}
          </div>
        )}
        <p className="center muted"><Link to="/login">Masuk ke DMS</Link></p>
      </main>
    </div>
  )
}

import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { api, bisaReview, bisaTulis, peran, session, tgl, ukuran } from '../api'
import { FileIcon, Status } from '../components/ui'
import { GrafikBulanan, GrafikKategori } from '../components/Grafik'

const AKSI = {
  unggah_dokumen: 'mengunggah', unggah_versi: 'mengunggah versi baru', ajukan_review: 'mengajukan',
  review_disetujui: 'mengesahkan', review_ditolak: 'menolak', tahap_disetujui: 'menyetujui tahap',
}

function durasi(jam) {
  if (jam == null) return '-'
  if (jam < 1) return `${Math.max(1, Math.round(jam * 60))} menit`
  if (jam < 48) return `${jam.toFixed(1).replace('.', ',')} jam`
  return `${Math.round(jam / 24)} hari`
}

export default function Dashboard() {
  const [r, setR] = useState(null)
  const [st, setSt] = useState(null)
  const [terbaru, setTerbaru] = useState([])
  const [antrean, setAntrean] = useState([])
  const [err, setErr] = useState('')

  useEffect(() => {
    Promise.all([
      api.ringkasan(),
      api.statistik(),
      api.dokumen({ global: 1 }),
      bisaReview() ? api.persetujuan({ perlu: 1 }) : bisaTulis() ? api.persetujuan({ status: 'menunggu' }) : Promise.resolve([]),
    ]).then(([a, s, b, c]) => { setR(a); setSt(s); setTerbaru(b.slice(0, 6)); setAntrean(c) }).catch((e) => setErr(e.message))
  }, [])

  const s = session.get()
  return (
    <>
      <h1 className="page-title">Selamat datang, {s?.nama}</h1>
      {s?.jabatan && <p className="muted sub-title">{s.jabatan}</p>}
      {err && <div className="alert error">{err}</div>}
      {r && (
        <div className="stats">
          <div className="stat"><span>Total dokumen</span><b>{r.total}</b></div>
          <div className="stat"><span>Disahkan</span><b className="c-ok">{r.per_status.disetujui}</b></div>
          <div className="stat"><span>Dalam proses persetujuan</span><b className="c-warn">{r.menunggu_review}</b></div>
          <div className="stat"><span>Rata-rata waktu pengesahan</span><b>{durasi(st?.rata_jam_setuju)}</b><small>90 hari terakhir</small></div>
          <div className="stat"><span>Ruang terpakai</span><b>{ukuran(r.ukuran_byte)}</b></div>
        </div>
      )}

      {bisaTulis() && antrean.length > 0 && (
        <section className="card attention">
          <div className="card-head">
            <h2>{bisaReview() ? `Menunggu keputusan Anda (${antrean.length})` : `Pengajuan saya yang sedang diproses (${antrean.length})`}</h2>
            <Link className="more" to="/persetujuan">Buka persetujuan →</Link>
          </div>
          <ul className="doclist">
            {antrean.slice(0, 5).map((p) => (
              <li key={p.id}>
                <Link to={`/dokumen/${p.dokumen_id}`}><b>{p.judul_dokumen}</b>
                  <small>{p.alur_nama} · tahap {p.tahap_kini}/{p.jumlah_tahap}: {p.nama_tahap_kini} · diajukan {p.nama_pengaju}, {tgl(p.diajukan_pada)}</small></Link>
              </li>
            ))}
          </ul>
        </section>
      )}

      {st && (
        <div className="two-col wide-left">
          <section className="card">
            <h2>Dokumen per bulan</h2>
            <GrafikBulanan data={st.per_bulan} />
          </section>
          <section className="card">
            <h2>Dokumen per kategori</h2>
            <GrafikKategori data={st.per_kategori} />
          </section>
        </div>
      )}

      <div className="two-col">
        <section className="card">
          <h2>Dokumen terbaru</h2>
          {terbaru.length === 0 ? <p className="muted">Belum ada dokumen.</p> : (
            <ul className="doclist">
              {terbaru.map((d) => (
                <li key={d.id}>
                  <FileIcon mime={d.mime} />
                  <Link to={`/dokumen/${d.id}`}><b>{d.judul}</b><small>v{d.versi_terkini} · {tgl(d.diperbarui_pada)}</small></Link>
                  <Status s={d.status} />
                </li>
              ))}
            </ul>
          )}
          <Link className="more" to="/dokumen">Buka semua dokumen →</Link>
        </section>
        {peran() !== 'viewer' && st && (
          <section className="card">
            <h2>Aktivitas terakhir</h2>
            {st.aktivitas.length === 0 ? <p className="muted">Belum ada aktivitas.</p> : (
              <ol className="activity">
                {st.aktivitas.map((a, i) => (
                  <li key={i}>
                    <b>{a.nama}</b> {AKSI[a.aksi] || a.aksi} <Link to={`/dokumen/${a.dokumen_id}`}>{a.judul}</Link>
                    {a.aksi === 'tahap_disetujui' && a.keterangan && <span className="muted"> ({a.keterangan.replace(/^tahap \d+: /, '')})</span>}
                    <div className="muted">{tgl(a.waktu)}</div>
                  </li>
                ))}
              </ol>
            )}
          </section>
        )}
      </div>
    </>
  )
}

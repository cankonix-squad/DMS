import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { api, bisaReview, bisaTulis, session, tgl, ukuran } from '../api'
import { FileIcon, Status } from '../components/ui'

export default function Dashboard() {
  const [r, setR] = useState(null)
  const [terbaru, setTerbaru] = useState([])
  const [antrean, setAntrean] = useState([])
  const [err, setErr] = useState('')

  useEffect(() => {
    Promise.all([
      api.ringkasan(),
      api.dokumen({ global: 1 }),
      bisaTulis() ? api.persetujuan({ status: 'menunggu' }) : Promise.resolve([]),
    ]).then(([a, b, c]) => { setR(a); setTerbaru(b.slice(0, 8)); setAntrean(c) }).catch((e) => setErr(e.message))
  }, [])

  const s = session.get()
  return (
    <>
      <h1 className="page-title">Selamat datang, {s?.nama}</h1>
      {err && <div className="alert error">{err}</div>}
      {r && (
        <div className="stats">
          <div className="stat"><span>Total dokumen</span><b>{r.total}</b></div>
          <div className="stat"><span>Disetujui</span><b className="c-ok">{r.per_status.disetujui}</b></div>
          <div className="stat"><span>Menunggu review</span><b className="c-warn">{r.menunggu_review}</b></div>
          <div className="stat"><span>Draf / ditolak</span><b>{r.per_status.draf + r.per_status.ditolak}</b></div>
          <div className="stat"><span>Ruang terpakai</span><b>{ukuran(r.ukuran_byte)}</b></div>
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
        {bisaTulis() && (
          <section className="card">
            <h2>{bisaReview() ? 'Antrean persetujuan' : 'Pengajuan saya yang menunggu'}</h2>
            {antrean.length === 0 ? <p className="muted">Tidak ada pengajuan yang menunggu.</p> : (
              <ul className="doclist">
                {antrean.slice(0, 8).map((p) => (
                  <li key={p.id}>
                    <Link to={`/dokumen/${p.dokumen_id}`}><b>{p.judul_dokumen}</b><small>v{p.versi} · diajukan {p.nama_pengaju} · {tgl(p.diajukan_pada)}</small></Link>
                  </li>
                ))}
              </ul>
            )}
            <Link className="more" to="/persetujuan">Lihat semua →</Link>
          </section>
        )}
      </div>
    </>
  )
}

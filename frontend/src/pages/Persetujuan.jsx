import { useCallback, useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { api, bisaReview, peran, session, tgl } from '../api'
import { Status } from '../components/ui'
import { Putuskan } from './DetailDokumen'

export default function Persetujuan() {
  const [status, setStatus] = useState('menunggu')
  const [list, setList] = useState([])
  const [err, setErr] = useState('')
  const [aksi, setAksi] = useState(null)
  const s = session.get()

  const muat = useCallback(() => api.persetujuan({ status }).then(setList).catch((e) => setErr(e.message)), [status])
  useEffect(() => { muat() }, [muat])

  return (
    <>
      <div className="page-head">
        <h1 className="page-title">{bisaReview() ? 'Persetujuan dokumen' : 'Pengajuan saya'}</h1>
        <div className="tabs">
          {['menunggu', 'disetujui', 'ditolak', 'dibatalkan', ''].map((k) => (
            <button key={k} className={status === k ? 'active' : ''} onClick={() => setStatus(k)}>{k ? k[0].toUpperCase() + k.slice(1) : 'Semua'}</button>
          ))}
        </div>
      </div>
      {err && <div className="alert error">{err}</div>}
      <section className="card">
        <table>
          <thead><tr><th>Dokumen</th><th>Pengaju</th><th>Diajukan</th><th>Status</th><th>Keputusan</th><th /></tr></thead>
          <tbody>
            {list.map((p) => (
              <tr key={p.id}>
                <td><Link to={`/dokumen/${p.dokumen_id}`}><b>{p.judul_dokumen}</b></Link> <span className="muted">v{p.versi}</span>
                  {p.catatan_pengaju && <div className="muted">“{p.catatan_pengaju}”</div>}</td>
                <td>{p.nama_pengaju}</td>
                <td>{tgl(p.diajukan_pada)}</td>
                <td><Status s={p.status} /></td>
                <td>{p.nama_reviewer ? <>{p.nama_reviewer}<div className="muted">{tgl(p.diputuskan_pada)}{p.catatan_reviewer && ` · “${p.catatan_reviewer}”`}</div></> : '-'}</td>
                <td className="actions">
                  {p.status === 'menunggu' && bisaReview() && (p.pengaju_id !== s?.id || peran() === 'admin') && <>
                    <button className="small ok-btn" onClick={() => setAksi({ p, keputusan: 'disetujui' })}>Setujui</button>
                    <button className="small danger" onClick={() => setAksi({ p, keputusan: 'ditolak' })}>Tolak</button>
                  </>}
                </td>
              </tr>
            ))}
            {list.length === 0 && <tr><td colSpan="6" className="center muted">Tidak ada data.</td></tr>}
          </tbody>
        </table>
      </section>
      {aksi && <Putuskan p={aksi.p} keputusan={aksi.keputusan} onClose={() => setAksi(null)} onDone={() => { setAksi(null); muat() }} />}
    </>
  )
}

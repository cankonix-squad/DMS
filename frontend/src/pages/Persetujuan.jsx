import { useCallback, useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { api, bisaReview, tgl } from '../api'
import { Status } from '../components/ui'
import { Putuskan } from './DetailDokumen'

const TAB = [
  ['perlu', 'Perlu tindakan saya'],
  ['menunggu', 'Sedang diproses'],
  ['disetujui', 'Disetujui'],
  ['ditolak', 'Ditolak'],
  ['', 'Semua'],
]

export default function Persetujuan() {
  const tabs = bisaReview() ? TAB : TAB.filter(([k]) => k !== 'perlu')
  const [tab, setTab] = useState(tabs[0][0])
  const [list, setList] = useState([])
  const [err, setErr] = useState('')
  const [aksi, setAksi] = useState(null)

  const muat = useCallback(() => api.persetujuan(tab === 'perlu' ? { perlu: 1 } : { status: tab })
    .then(setList).catch((e) => setErr(e.message)), [tab])
  useEffect(() => { muat() }, [muat])

  return (
    <>
      <div className="page-head">
        <h1 className="page-title">{bisaReview() ? 'Persetujuan dokumen' : 'Pengajuan saya'}</h1>
        <div className="tabs">
          {tabs.map(([k, l]) => <button key={k} className={tab === k ? 'active' : ''} onClick={() => setTab(k)}>{l}</button>)}
        </div>
      </div>
      {err && <div className="alert error">{err}</div>}
      <section className="card">
        <table>
          <thead><tr><th>Dokumen</th><th>Pengaju</th><th>Alur &amp; tahap</th><th>Status</th><th /></tr></thead>
          <tbody>
            {list.map((p) => (
              <tr key={p.id}>
                <td><Link to={`/dokumen/${p.dokumen_id}`}><b>{p.judul_dokumen}</b></Link> <span className="muted">v{p.versi}</span>
                  {p.catatan_pengaju && <div className="muted">“{p.catatan_pengaju}”</div>}</td>
                <td>{p.nama_pengaju}<div className="muted">{tgl(p.diajukan_pada)}</div></td>
                <td>{p.alur_nama}
                  {p.status === 'menunggu'
                    ? <><Progres p={p} /><div className="muted">Tahap {p.tahap_kini}/{p.jumlah_tahap}: {p.nama_tahap_kini}{p.nama_penyetuju_kini && ` · ${p.nama_penyetuju_kini}`}</div></>
                    : p.nama_reviewer && <div className="muted">oleh {p.nama_reviewer}, {tgl(p.diputuskan_pada)}{p.catatan_reviewer && ` · “${p.catatan_reviewer}”`}</div>}
                </td>
                <td><Status s={p.status} /></td>
                <td className="actions">
                  {tab === 'perlu' && <>
                    <button className="small ok-btn" onClick={() => setAksi({ p, keputusan: 'disetujui' })}>Setujui</button>
                    <button className="small danger" onClick={() => setAksi({ p, keputusan: 'ditolak' })}>Tolak</button>
                  </>}
                </td>
              </tr>
            ))}
            {list.length === 0 && <tr><td colSpan="5" className="center muted">{tab === 'perlu' ? 'Tidak ada dokumen yang menunggu keputusan Anda.' : 'Tidak ada data.'}</td></tr>}
          </tbody>
        </table>
      </section>
      {aksi && <Putuskan p={aksi.p} keputusan={aksi.keputusan} onClose={() => setAksi(null)} onDone={() => { setAksi(null); muat() }} />}
    </>
  )
}

function Progres({ p }) {
  return (
    <div className="progres" aria-label={`Tahap ${p.tahap_kini} dari ${p.jumlah_tahap}`}>
      {Array.from({ length: p.jumlah_tahap }, (_, i) => <i key={i} className={i + 1 < p.tahap_kini ? 'done' : i + 1 === p.tahap_kini ? 'now' : ''} />)}
    </div>
  )
}

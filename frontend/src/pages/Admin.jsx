import { useCallback, useEffect, useState } from 'react'
import { api, tgl, LABEL_PERAN } from '../api'
import { Modal } from '../components/ui'

export default function Admin() {
  const [tab, setTab] = useState('pengguna')
  return (
    <>
      <div className="page-head">
        <h1 className="page-title">Administrasi</h1>
        <div className="tabs">
          <button className={tab === 'pengguna' ? 'active' : ''} onClick={() => setTab('pengguna')}>Pengguna</button>
          <button className={tab === 'audit' ? 'active' : ''} onClick={() => setTab('audit')}>Log audit</button>
        </div>
      </div>
      {tab === 'pengguna' ? <Pengguna /> : <Audit />}
    </>
  )
}

function Pengguna() {
  const [list, setList] = useState([])
  const [err, setErr] = useState('')
  const [form, setForm] = useState(null) // {} baru | pengguna
  const [reset, setReset] = useState(null)
  const muat = useCallback(() => api.pengguna().then(setList).catch((e) => setErr(e.message)), [])
  useEffect(() => { muat() }, [muat])

  return (
    <section className="card">
      <div className="card-head"><h2>Pengguna</h2><button className="small" onClick={() => setForm({})}>+ Pengguna</button></div>
      {err && <div className="alert error">{err}</div>}
      <table>
        <thead><tr><th>Username</th><th>Nama</th><th>Peran</th><th>Status</th><th>Dibuat</th><th /></tr></thead>
        <tbody>
          {list.map((p) => (
            <tr key={p.id}>
              <td className="mono">{p.username}</td><td>{p.nama}</td><td>{LABEL_PERAN[p.peran]}</td>
              <td>{p.aktif ? <span className="badge st-disetujui">Aktif</span> : <span className="badge st-ditolak">Nonaktif</span>}</td>
              <td>{tgl(p.dibuat_pada)}</td>
              <td className="actions">
                <button className="small secondary" onClick={() => setForm(p)}>Ubah</button>
                <button className="small secondary" onClick={() => setReset(p)}>Reset password</button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
      <p className="muted">Admin: semua akses · Reviewer: menyetujui dokumen · Editor: unggah &amp; ajukan · Viewer: hanya melihat dokumen yang disetujui.</p>
      {form && <FormPengguna p={form} onClose={() => setForm(null)} onDone={() => { setForm(null); muat() }} />}
      {reset && <ResetPassword p={reset} onClose={() => setReset(null)} />}
    </section>
  )
}

function FormPengguna({ p, onClose, onDone }) {
  const baru = !p.id
  const [m, setM] = useState({ username: p.username || '', nama: p.nama || '', password: '', peran: p.peran || 'editor', aktif: p.aktif ?? true })
  const [err, setErr] = useState('')
  const set = (k) => (e) => setM({ ...m, [k]: e.target.type === 'checkbox' ? e.target.checked : e.target.value })
  async function submit(e) {
    e.preventDefault()
    try {
      if (baru) await api.tambahPengguna(m)
      else await api.ubahPengguna(p.id, { nama: m.nama, peran: m.peran, aktif: m.aktif })
      onDone()
    } catch (e) { setErr(e.message) }
  }
  return (
    <Modal title={baru ? 'Pengguna baru' : `Ubah ${p.username}`} onClose={onClose}>
      <form onSubmit={submit} className="form">
        {baru && <label>Username<input value={m.username} onChange={set('username')} required autoFocus /></label>}
        <label>Nama<input value={m.nama} onChange={set('nama')} required /></label>
        {baru && <label>Password<input type="password" value={m.password} onChange={set('password')} minLength={8} required autoComplete="new-password" /></label>}
        <label>Peran
          <select value={m.peran} onChange={set('peran')}>
            {Object.entries(LABEL_PERAN).map(([k, v]) => <option key={k} value={k}>{v}</option>)}
          </select>
        </label>
        {!baru && <label className="inline"><input type="checkbox" checked={m.aktif} onChange={set('aktif')} /> Aktif</label>}
        {err && <div className="alert error">{err}</div>}
        <div className="row end"><button type="button" className="secondary" onClick={onClose}>Batal</button><button>Simpan</button></div>
      </form>
    </Modal>
  )
}

function ResetPassword({ p, onClose }) {
  const [pw, setPw] = useState('')
  const [msg, setMsg] = useState(null)
  async function submit(e) {
    e.preventDefault()
    try { await api.resetPassword(p.id, pw); setMsg({ ok: true, t: 'Password diganti. Semua sesi pengguna ini telah dikeluarkan.' }) } catch (e) { setMsg({ t: e.message }) }
  }
  return (
    <Modal title={`Reset password ${p.username}`} onClose={onClose}>
      <form onSubmit={submit} className="form">
        <label>Password baru<input type="password" value={pw} onChange={(e) => setPw(e.target.value)} minLength={8} required autoFocus autoComplete="new-password" /></label>
        {msg && <div className={`alert ${msg.ok ? 'ok' : 'error'}`}>{msg.t}</div>}
        <div className="row end"><button type="button" className="secondary" onClick={onClose}>Tutup</button><button>Simpan</button></div>
      </form>
    </Modal>
  )
}

function Audit() {
  const [f, setF] = useState({ dari: '', sampai: '', aksi: '' })
  const [aksi, setAksi] = useState([])
  const [res, setRes] = useState({ data: [], total: 0 })
  const [offset, setOffset] = useState(0)
  const [err, setErr] = useState('')
  const limit = 50

  useEffect(() => { api.aksiAudit().then(setAksi).catch(() => {}) }, [])
  useEffect(() => { api.audit({ ...f, limit, offset }).then(setRes).catch((e) => setErr(e.message)) }, [f, offset])
  const set = (k) => (e) => { setOffset(0); setF({ ...f, [k]: e.target.value }) }

  return (
    <section className="card">
      <div className="filters plain">
        <label>Dari<input type="date" value={f.dari} onChange={set('dari')} /></label>
        <label>Sampai<input type="date" value={f.sampai} onChange={set('sampai')} /></label>
        <label>Aksi<select value={f.aksi} onChange={set('aksi')}><option value="">Semua</option>{aksi.map((a) => <option key={a}>{a}</option>)}</select></label>
      </div>
      {err && <div className="alert error">{err}</div>}
      <table>
        <thead><tr><th>Waktu</th><th>Pengguna</th><th>Aksi</th><th>Objek</th><th>Keterangan</th><th>IP</th></tr></thead>
        <tbody>
          {res.data.map((a) => (
            <tr key={a.id}>
              <td>{tgl(a.waktu)}</td><td>{a.username || '-'}</td><td className="mono">{a.aksi}</td>
              <td>{a.objek}{a.objek_id && ` #${a.objek_id}`}</td><td>{a.keterangan}</td><td className="mono">{a.ip}</td>
            </tr>
          ))}
        </tbody>
      </table>
      <div className="row end">
        <span className="muted">{res.total === 0 ? 0 : offset + 1}–{Math.min(offset + limit, res.total)} dari {res.total}</span>
        <button className="small secondary" disabled={offset === 0} onClick={() => setOffset(offset - limit)}>‹ Sebelumnya</button>
        <button className="small secondary" disabled={offset + limit >= res.total} onClick={() => setOffset(offset + limit)}>Berikutnya ›</button>
      </div>
    </section>
  )
}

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
          <button className={tab === 'alur' ? 'active' : ''} onClick={() => setTab('alur')}>Alur persetujuan</button>
          <button className={tab === 'audit' ? 'active' : ''} onClick={() => setTab('audit')}>Log audit</button>
        </div>
      </div>
      {tab === 'pengguna' ? <Pengguna /> : tab === 'alur' ? <AlurAdmin /> : <Audit />}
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
        <thead><tr><th>Username</th><th>Nama</th><th>Jabatan</th><th>Peran</th><th>Status</th><th>Dibuat</th><th /></tr></thead>
        <tbody>
          {list.map((p) => (
            <tr key={p.id}>
              <td className="mono">{p.username}</td><td>{p.nama}</td><td>{p.jabatan || <span className="muted">-</span>}</td><td>{LABEL_PERAN[p.peran]}</td>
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
  const [m, setM] = useState({ username: p.username || '', nama: p.nama || '', jabatan: p.jabatan || '', password: '', peran: p.peran || 'editor', aktif: p.aktif ?? true })
  const [err, setErr] = useState('')
  const set = (k) => (e) => setM({ ...m, [k]: e.target.type === 'checkbox' ? e.target.checked : e.target.value })
  async function submit(e) {
    e.preventDefault()
    try {
      if (baru) await api.tambahPengguna(m)
      else await api.ubahPengguna(p.id, { nama: m.nama, jabatan: m.jabatan, peran: m.peran, aktif: m.aktif })
      onDone()
    } catch (e) { setErr(e.message) }
  }
  return (
    <Modal title={baru ? 'Pengguna baru' : `Ubah ${p.username}`} onClose={onClose}>
      <form onSubmit={submit} className="form">
        {baru && <label>Username<input value={m.username} onChange={set('username')} required autoFocus /></label>}
        <label>Nama<input value={m.nama} onChange={set('nama')} required /></label>
        <label>Jabatan<input value={m.jabatan} onChange={set('jabatan')} placeholder="mis. Kepala Dinas" /></label>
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

function AlurAdmin() {
  const [list, setList] = useState([])
  const [form, setForm] = useState(null)
  const [err, setErr] = useState('')
  const muat = useCallback(() => api.alur(true).then(setList).catch((e) => setErr(e.message)), [])
  useEffect(() => { muat() }, [muat])
  return (
    <section className="card">
      <div className="card-head"><h2>Alur persetujuan</h2><button className="small" onClick={() => setForm({ nama: '', deskripsi: '', aktif: true, tahap: [{ nama: '', penyetuju_id: '' }] })}>+ Alur</button></div>
      {err && <div className="alert error">{err}</div>}
      <p className="muted">Alur menentukan urutan pejabat yang harus menyetujui dokumen. Pengaju memilih alur saat mengajukan.</p>
      <div className="alur-list">
        {list.map((a) => (
          <div key={a.id} className={`alur-item ${a.aktif ? '' : 'off'}`}>
            <div className="card-head"><b>{a.nama}{!a.aktif && ' (nonaktif)'}</b><button className="small secondary" onClick={() => setForm(a)}>Ubah</button></div>
            {a.deskripsi && <div className="muted">{a.deskripsi}</div>}
            <ol className="alur-chain">
              {a.tahap.map((t) => <li key={t.urutan}><b>{t.nama}</b><span>{t.nama_penyetuju}</span><small>{t.jabatan}</small></li>)}
            </ol>
          </div>
        ))}
        {list.length === 0 && <p className="muted">Belum ada alur. Tanpa alur, dokumen direview satu tahap oleh reviewer mana pun.</p>}
      </div>
      {form && <FormAlur a={form} onClose={() => setForm(null)} onDone={() => { setForm(null); muat() }} />}
    </section>
  )
}

function FormAlur({ a, onClose, onDone }) {
  const [m, setM] = useState({ ...a, tahap: a.tahap.map((t) => ({ nama: t.nama, penyetuju_id: String(t.penyetuju_id) })) })
  const [pengguna, setPengguna] = useState([])
  const [err, setErr] = useState('')
  useEffect(() => { api.pengguna().then((l) => setPengguna(l.filter((p) => p.aktif && ['admin', 'reviewer'].includes(p.peran)))).catch(() => {}) }, [])
  const setT = (i, k, v) => setM({ ...m, tahap: m.tahap.map((t, j) => (j === i ? { ...t, [k]: v } : t)) })
  const geser = (i, d) => {
    const t = [...m.tahap]; [t[i], t[i + d]] = [t[i + d], t[i]]; setM({ ...m, tahap: t })
  }
  async function submit(e) {
    e.preventDefault()
    try {
      await api.simpanAlur({ ...m, tahap: m.tahap.map((t) => ({ nama: t.nama, penyetuju_id: Number(t.penyetuju_id) })) })
      onDone()
    } catch (e) { setErr(e.message) }
  }
  return (
    <Modal title={a.id ? `Ubah alur ${a.nama}` : 'Alur baru'} onClose={onClose}>
      <form onSubmit={submit} className="form">
        <label>Nama alur<input value={m.nama} onChange={(e) => setM({ ...m, nama: e.target.value })} required placeholder="mis. Surat Keluar" autoFocus /></label>
        <label>Deskripsi<input value={m.deskripsi} onChange={(e) => setM({ ...m, deskripsi: e.target.value })} /></label>
        <div className="tahap-edit">
          <span className="lbl">Tahap (berurutan)</span>
          {m.tahap.map((t, i) => (
            <div key={i} className="tahap-row">
              <span className="num">{i + 1}</span>
              <input value={t.nama} onChange={(e) => setT(i, 'nama', e.target.value)} placeholder="Nama tahap, mis. Paraf Sekretaris" required />
              <select value={t.penyetuju_id} onChange={(e) => setT(i, 'penyetuju_id', e.target.value)} required>
                <option value="">Pilih penyetuju…</option>
                {pengguna.map((p) => <option key={p.id} value={p.id}>{p.nama}{p.jabatan && ` — ${p.jabatan}`}</option>)}
              </select>
              <button type="button" className="icon-btn" disabled={i === 0} onClick={() => geser(i, -1)} aria-label="Naikkan">↑</button>
              <button type="button" className="icon-btn" disabled={i === m.tahap.length - 1} onClick={() => geser(i, 1)} aria-label="Turunkan">↓</button>
              <button type="button" className="icon-btn" disabled={m.tahap.length === 1} onClick={() => setM({ ...m, tahap: m.tahap.filter((_, j) => j !== i) })} aria-label="Hapus tahap">✕</button>
            </div>
          ))}
          <button type="button" className="small secondary" onClick={() => setM({ ...m, tahap: [...m.tahap, { nama: '', penyetuju_id: '' }] })}>+ Tahap</button>
        </div>
        <label className="inline"><input type="checkbox" checked={m.aktif} onChange={(e) => setM({ ...m, aktif: e.target.checked })} /> Aktif</label>
        {err && <div className="alert error">{err}</div>}
        <div className="row end"><button type="button" className="secondary" onClick={onClose}>Batal</button><button>Simpan</button></div>
      </form>
    </Modal>
  )
}

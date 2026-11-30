import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { api, session } from '../api'

export default function Login() {
  const nav = useNavigate()
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [show, setShow] = useState(false)
  const [err, setErr] = useState('')
  const [loading, setLoading] = useState(false)

  async function submit(e) {
    e.preventDefault()
    setErr(''); setLoading(true)
    try {
      session.set(await api.login(username, password))
      nav('/')
    } catch (e) {
      setErr(e.message)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="lg">
      <section className="lg-hero">
        <div className="lg-brand"><img src="/favicon.svg" alt="" /><b>DMS</b></div>
        <div className="lg-copy">
          <h1>Document <em>Management</em> System</h1>
          <div className="lg-bar"><i /><i /></div>
          <p>Simpan, kelola versi, cari, dan setujui dokumen organisasi Anda di satu tempat yang aman dan tercatat.</p>
          <ul className="lg-feat">
            <li><b>Folder &amp; metadata</b><span>Kategori, tag, dan pencarian cepat</span></li>
            <li><b>Riwayat versi</b><span>Setiap perubahan tersimpan dan bisa diunduh</span></li>
            <li><b>Alur persetujuan</b><span>Ajukan, review, setujui, dengan log audit</span></li>
          </ul>
        </div>
      </section>
      <div className="lg-side">
        <form className="lg-card" onSubmit={submit}>
          <h2>Masuk</h2>
          <p className="sub">Gunakan akun yang diberikan administrator.</p>
          <label>Username
            <input value={username} onChange={(e) => setUsername(e.target.value)} autoComplete="username" autoFocus required />
          </label>
          <label>Password
            <span className="pw">
              <input type={show ? 'text' : 'password'} value={password} onChange={(e) => setPassword(e.target.value)} autoComplete="current-password" required />
              <button type="button" className="link-btn" onClick={() => setShow(!show)}>{show ? 'Sembunyikan' : 'Tampilkan'}</button>
            </span>
          </label>
          {err && <div className="alert error">{err}</div>}
          <button className="lg-submit" disabled={loading}>{loading ? 'Memproses…' : 'Masuk'}</button>
        </form>
      </div>
    </div>
  )
}

import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { api, session } from '../api'
import { BRAND } from '../brand'
import LogoBrand from '../components/LogoBrand'

const Ic = ({ children, size = 22 }) => (
  <svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">{children}</svg>
)
const IcDok = <Ic size={26}><path d="M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8l-5-5Z" /><path d="M14 3v5h5M9 13h6M9 17h6M9 9h2" /></Ic>
const IcRiwayat = <Ic size={26}><path d="M3 12a9 9 0 1 0 3-6.7L3 8" /><path d="M3 3v5h5M12 7v5l3 2" /></Ic>
const IcSetuju = <Ic size={26}><circle cx="12" cy="12" r="9" /><path d="m8 12 3 3 5-6" /></Ic>
const IcUser = <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><path d="M12 12a4.5 4.5 0 1 0 0-9 4.5 4.5 0 0 0 0 9Zm0 2c-4.4 0-8 2.2-8 5v2h16v-2c0-2.8-3.6-5-8-5Z" /></svg>
const IcLock = <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><path d="M17 9V7a5 5 0 0 0-10 0v2a2 2 0 0 0-2 2v9a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2v-9a2 2 0 0 0-2-2Zm-8-2a3 3 0 0 1 6 0v2H9V7Zm4 9.7V18h-2v-1.3a2 2 0 1 1 2 0Z" /></svg>
const IcMata = (buka) => (
  <Ic>
    <path d="M2 12s3.6-7 10-7 10 7 10 7-3.6 7-10 7S2 12 2 12Z" /><circle cx="12" cy="12" r="3" />
    {!buka && <path d="M4 4l16 16" />}
  </Ic>
)

export default function Login() {
  const nav = useNavigate()
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [lihat, setLihat] = useState(false)
  const [ingat, setIngat] = useState(false)
  const [lupa, setLupa] = useState(false)
  const [err, setErr] = useState('')
  const [loading, setLoading] = useState(false)

  async function submit(e) {
    e.preventDefault()
    setErr(''); setLoading(true)
    try {
      session.set(await api.login(username.trim(), password), ingat)
      nav('/')
    } catch (e) {
      setErr(e.message)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="ln">
      <section className="ln-hero">
        <div className="ln-photo" aria-hidden="true" />
        <div className="ln-content">
          <LogoBrand className="ln-logo" />
          <h1>Document<br /><em>Management</em><br />System</h1>
          <span className="ln-bar" />
          <p>Kelola dokumen, versi, dan persetujuan dalam satu platform terintegrasi.</p>
          <ul className="ln-feat">
            <li><span>{IcDok}</span>Kontrol Dokumen</li>
            <li><span>{IcRiwayat}</span>Riwayat &amp; Versi</li>
            <li><span>{IcSetuju}</span>Alur Persetujuan</li>
          </ul>
        </div>
        <svg className="ln-swoosh" viewBox="0 0 600 160" preserveAspectRatio="none" aria-hidden="true">
          <path d="M0 40 C 180 50, 360 100, 600 160 L 0 160 Z" fill="#0a2a63" opacity=".55" />
          <path d="M0 52 C 200 58, 380 108, 560 160" fill="none" stroke="#e9b23a" strokeWidth="5" />
        </svg>
      </section>

      <section className="ln-side">
        <form className="ln-card" onSubmit={submit}>
          <div className="ln-eyebrow">PORTAL INTERNAL</div>
          <h2>Selamat Datang</h2>
          <p className="ln-sub">Masuk untuk melanjutkan ke {BRAND.aplikasi}</p>

          <label className="ln-field">Username
            <span className="ln-input">
              <span className="ln-ic">{IcUser}</span>
              <input value={username} onChange={(e) => setUsername(e.target.value)} placeholder="Masukkan username" autoComplete="username" autoFocus required />
            </span>
          </label>
          <label className="ln-field">Password
            <span className="ln-input">
              <span className="ln-ic">{IcLock}</span>
              <input type={lihat ? 'text' : 'password'} value={password} onChange={(e) => setPassword(e.target.value)} placeholder="Masukkan password" autoComplete="current-password" required />
              <button type="button" className="ln-eye" onClick={() => setLihat(!lihat)} aria-label={lihat ? 'Sembunyikan password' : 'Tampilkan password'}>{IcMata(lihat)}</button>
            </span>
          </label>

          <div className="ln-row">
            <label className="ln-check"><input type="checkbox" checked={ingat} onChange={(e) => setIngat(e.target.checked)} /> Ingat saya</label>
            <button type="button" className="ln-link" onClick={() => setLupa(!lupa)}>Lupa kata sandi?</button>
          </div>
          {lupa && <div className="alert warn">Hubungi administrator {BRAND.nama} untuk mengatur ulang kata sandi Anda.</div>}
          {err && <div className="alert error">{err}</div>}

          <button className="ln-submit" disabled={loading}>{loading ? 'Memproses…' : 'Masuk ke DMS'}</button>
          <div className="ln-note">Akses terbatas untuk pengguna terotorisasi</div>
        </form>
        <footer className="ln-foot">© {BRAND.tahun} {BRAND.nama}</footer>
      </section>
    </div>
  )
}

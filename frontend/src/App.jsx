import { Navigate, NavLink, Route, Routes, useNavigate } from 'react-router-dom'
import LogoBrand from './components/LogoBrand'
import { api, session, bisaTulis, LABEL_PERAN } from './api'
import Login from './pages/Login'
import Dashboard from './pages/Dashboard'
import Dokumen from './pages/Dokumen'
import DetailDokumen from './pages/DetailDokumen'
import Persetujuan from './pages/Persetujuan'
import Admin from './pages/Admin'
import Verifikasi from './pages/Verifikasi'
import Lonceng from './components/Lonceng'

function Protected({ children, roles }) {
  const s = session.get()
  if (!s) return <Navigate to="/login" replace />
  if (roles && !roles.includes(s.peran)) return <Navigate to="/" replace />
  return children
}

const Icon = ({ d }) => <svg viewBox="0 0 24 24" aria-hidden="true"><path d={d} /></svg>

function Layout({ children }) {
  const nav = useNavigate()
  const s = session.get()
  return (
    <>
      <header className="topbar">
        <div className="brand-wrap">
          <LogoBrand />
          <div className="brand">
            <strong>DMS</strong>
            <span>Document Management System</span>
          </div>
        </div>
        <div className="topnav">
          <nav className="menu">
            <NavLink to="/" end><Icon d="M3 13h8V3H3v10Zm0 8h8v-6H3v6Zm10 0h8V11h-8v10Zm0-18v6h8V3h-8Z" />Beranda</NavLink>
            <NavLink to="/dokumen"><Icon d="M10 4H4a2 2 0 0 0-2 2v12a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-8l-2-2Z" />Dokumen</NavLink>
            {bisaTulis() && <NavLink to="/persetujuan"><Icon d="M9 16.2 4.8 12l-1.4 1.4L9 19 21 7l-1.4-1.4L9 16.2Z" />Persetujuan</NavLink>}
            {s?.peran === 'admin' && <NavLink to="/admin"><Icon d="M12 12a4 4 0 1 0-4-4 4 4 0 0 0 4 4Zm0 2c-2.7 0-8 1.3-8 4v2h16v-2c0-2.7-5.3-4-8-4Z" />Admin</NavLink>}
          </nav>
          <Lonceng />
          <div className="usr">
            <span className="avatar" aria-hidden="true">{(s?.nama || '?').trim().charAt(0).toUpperCase()}</span>
            <span className="usr-txt"><b>{s?.nama}</b><small>{s?.jabatan || LABEL_PERAN[s?.peran]}</small></span>
          </div>
          <button className="logout" onClick={async () => { await api.logout(); session.clear(); nav('/login') }} title="Keluar">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true"><path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4" /><path d="M16 17l5-5-5-5" /><path d="M21 12H9" /></svg>
            <span>Keluar</span>
          </button>
        </div>
      </header>
      <main>{children}</main>
    </>
  )
}

const page = (el, roles) => <Protected roles={roles}><Layout>{el}</Layout></Protected>

export default function App() {
  return (
    <Routes>
      <Route path="/login" element={<Login />} />
      <Route path="/v/:kode" element={<Verifikasi />} />
      <Route path="/" element={page(<Dashboard />)} />
      <Route path="/dokumen" element={page(<Dokumen />)} />
      <Route path="/dokumen/:id" element={page(<DetailDokumen />)} />
      <Route path="/persetujuan" element={page(<Persetujuan />, ['admin', 'reviewer', 'editor'])} />
      <Route path="/admin" element={page(<Admin />, ['admin'])} />
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}

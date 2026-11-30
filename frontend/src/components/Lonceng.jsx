import { useCallback, useEffect, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { api, tgl } from '../api'

// Lonceng notifikasi di topbar. Memeriksa notifikasi baru setiap 20 detik.
export default function Lonceng() {
  const nav = useNavigate()
  const [data, setData] = useState({ data: [], belum_dibaca: 0 })
  const [buka, setBuka] = useState(false)
  const ref = useRef(null)

  const muat = useCallback(() => api.notifikasi().then(setData).catch(() => {}), [])
  useEffect(() => {
    muat()
    const t = setInterval(muat, 20000)
    return () => clearInterval(t)
  }, [muat])
  useEffect(() => {
    if (!buka) return
    const tutup = (e) => ref.current && !ref.current.contains(e.target) && setBuka(false)
    document.addEventListener('mousedown', tutup)
    return () => document.removeEventListener('mousedown', tutup)
  }, [buka])

  async function klik(n) {
    setBuka(false)
    if (!n.dibaca) await api.bacaNotifikasi(n.id).catch(() => {})
    muat()
    if (n.tautan) nav(n.tautan)
  }
  async function bacaSemua() {
    await api.bacaNotifikasi().catch(() => {})
    muat()
  }

  return (
    <div className="bell" ref={ref}>
      <button className="bell-btn" onClick={() => { setBuka(!buka); if (!buka) muat() }} aria-label={`Notifikasi, ${data.belum_dibaca} belum dibaca`}>
        <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 22a2.5 2.5 0 0 0 2.5-2.5h-5A2.5 2.5 0 0 0 12 22Zm7-6V11a7 7 0 0 0-5.5-6.8V3.5a1.5 1.5 0 0 0-3 0v.7A7 7 0 0 0 5 11v5l-2 2v1h18v-1l-2-2Z" /></svg>
        {data.belum_dibaca > 0 && <span className="bell-count">{data.belum_dibaca > 9 ? '9+' : data.belum_dibaca}</span>}
      </button>
      {buka && (
        <div className="bell-panel" role="dialog" aria-label="Notifikasi">
          <div className="bell-head">
            <b>Notifikasi</b>
            {data.belum_dibaca > 0 && <button className="link-btn" onClick={bacaSemua}>Tandai semua dibaca</button>}
          </div>
          {data.data.length === 0 ? <p className="muted bell-empty">Belum ada notifikasi.</p> : (
            <ul>
              {data.data.map((n) => (
                <li key={n.id} className={n.dibaca ? '' : 'unread'}>
                  <button onClick={() => klik(n)}>
                    <b>{n.judul}</b>
                    <span>{n.pesan}</span>
                    <small>{tgl(n.dibuat_pada)}</small>
                  </button>
                </li>
              ))}
            </ul>
          )}
        </div>
      )}
    </div>
  )
}

import { useEffect } from 'react'
import { LABEL_STATUS } from '../api'

export function Status({ s }) {
  return <span className={`badge st-${s}`}>{LABEL_STATUS[s] || s}</span>
}

export function Modal({ title, onClose, children, wide }) {
  useEffect(() => {
    const k = (e) => e.key === 'Escape' && onClose()
    window.addEventListener('keydown', k)
    return () => window.removeEventListener('keydown', k)
  }, [onClose])
  return (
    <div className="overlay" onMouseDown={(e) => e.target === e.currentTarget && onClose()}>
      <div className={`dialog ${wide ? 'wide' : ''}`} role="dialog" aria-modal="true" aria-label={title}>
        <div className="dialog-head">
          <h3>{title}</h3>
          <button className="icon-btn" onClick={onClose} aria-label="Tutup">✕</button>
        </div>
        {children}
      </div>
    </div>
  )
}

export function TagInput({ value, onChange, saran = [] }) {
  return (
    <>
      <input list="saran-tag" value={value} onChange={(e) => onChange(e.target.value)} placeholder="pisahkan dengan koma, mis. keuangan, 2026" />
      <datalist id="saran-tag">{saran.map((t) => <option key={t} value={t} />)}</datalist>
    </>
  )
}

export const parseTags = (s) => s.split(',').map((t) => t.trim()).filter(Boolean)

export function FileIcon({ mime = '' }) {
  let label = 'FILE', cls = ''
  if (mime === 'application/pdf') { label = 'PDF'; cls = 'pdf' }
  else if (mime.startsWith('image/')) { label = 'IMG'; cls = 'img' }
  else if (mime.includes('word')) { label = 'DOC'; cls = 'doc' }
  else if (mime.includes('sheet') || mime.includes('excel') || mime === 'text/csv') { label = 'XLS'; cls = 'xls' }
  else if (mime.includes('presentation') || mime.includes('powerpoint')) { label = 'PPT'; cls = 'ppt' }
  else if (mime.startsWith('text/')) { label = 'TXT' }
  else if (mime.includes('zip')) { label = 'ZIP' }
  return <span className={`ficon ${cls}`}>{label}</span>
}

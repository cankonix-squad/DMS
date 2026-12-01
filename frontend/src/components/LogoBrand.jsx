import { BRAND } from '../brand'

// Wordmark klien: nama dengan busur emas di atasnya.
export default function LogoBrand({ className = '' }) {
  return (
    <svg className={`logo-brand ${className}`} viewBox="0 0 300 64" role="img" aria-label={BRAND.nama}>
      <path d="M52 22 C 110 -4, 190 -4, 230 20" fill="none" stroke="#e9b23a" strokeWidth="4.5" strokeLinecap="round" />
      <text x="0" y="56" fill="currentColor" fontFamily="'Plus Jakarta Sans', system-ui, sans-serif" fontWeight="700" fontSize="31" letterSpacing="1">
        {BRAND.nama.toUpperCase()}
      </text>
    </svg>
  )
}

import { useState } from 'react'

// Warna seri divalidasi (CVD & normal vision) dengan skrip palet dataviz.
// Kuning di bawah 3:1 terhadap latar, sehingga grafik selalu punya legenda, tooltip, dan tampilan tabel.
export const WARNA = { a: '#1a73c4', b: '#e8a200' }
const BULAN = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des']
const labelBulan = (ym) => BULAN[Number(ym.slice(5)) - 1] + ' ' + ym.slice(2, 4)

// skala "rapi" untuk sumbu Y
function skala(maks) {
  if (maks <= 4) return [4, 1]
  const kasar = maks / 4
  const p = 10 ** Math.floor(Math.log10(kasar))
  const step = [1, 2, 5, 10].map((m) => m * p).find((s) => s >= kasar)
  return [Math.ceil(maks / step) * step, step]
}

// Grafik batang berkelompok: dokumen diunggah vs disetujui per bulan.
export function GrafikBulanan({ data }) {
  const [hover, setHover] = useState(null)
  const [tabel, setTabel] = useState(false)
  const W = 640, H = 220, L = 30, B = 24, T = 10
  const maks = Math.max(1, ...data.flatMap((d) => [d.diunggah, d.disetujui]))
  const [atas, step] = skala(maks)
  const lebar = (W - L) / data.length
  const bw = Math.min(14, (lebar - 10) / 2)
  const y = (v) => T + (H - T - B) * (1 - v / atas)
  const ticks = Array.from({ length: atas / step + 1 }, (_, i) => i * step)

  return (
    <div className="chart">
      <div className="chart-head">
        <div className="legend">
          <span><i style={{ background: WARNA.a }} />Diunggah</span>
          <span><i style={{ background: WARNA.b }} />Disetujui</span>
        </div>
        <button className="link-btn small-txt" onClick={() => setTabel(!tabel)}>{tabel ? 'Tampilkan grafik' : 'Tampilkan tabel'}</button>
      </div>
      {tabel ? (
        <table className="compact">
          <thead><tr><th>Bulan</th><th>Diunggah</th><th>Disetujui</th></tr></thead>
          <tbody>{data.map((d) => <tr key={d.bulan}><td>{labelBulan(d.bulan)}</td><td>{d.diunggah}</td><td>{d.disetujui}</td></tr>)}</tbody>
        </table>
      ) : (
        <div className="chart-wrap">
          <svg viewBox={`0 0 ${W} ${H}`} role="img" aria-label="Dokumen diunggah dan disetujui per bulan, 12 bulan terakhir">
            {ticks.map((t) => (
              <g key={t}>
                <line x1={L} x2={W} y1={y(t)} y2={y(t)} className="grid" />
                <text x={L - 6} y={y(t) + 3} className="ax" textAnchor="end">{t}</text>
              </g>
            ))}
            {data.map((d, i) => {
              const cx = L + lebar * i + lebar / 2
              return (
                <g key={d.bulan}>
                  {[['diunggah', WARNA.a, -bw - 1], ['disetujui', WARNA.b, 1]].map(([k, c, dx]) => d[k] > 0 && (
                    <path key={k} fill={c} d={batang(cx + dx, y(d[k]), bw, y(0) - y(d[k]))} />
                  ))}
                  <text x={cx} y={H - 6} className="ax" textAnchor="middle">{labelBulan(d.bulan)}</text>
                  <rect x={cx - lebar / 2} y={T} width={lebar} height={H - T - B} fill="transparent"
                    onMouseEnter={() => setHover(i)} onMouseLeave={() => setHover(null)} />
                </g>
              )
            })}
            {hover !== null && <line x1={L + lebar * hover + lebar / 2} x2={L + lebar * hover + lebar / 2} y1={T} y2={H - B} className="cross" />}
          </svg>
          {hover !== null && (
            <div className="tip" style={{ left: `${((L + lebar * hover + lebar / 2) / W) * 100}%` }}>
              <b>{labelBulan(data[hover].bulan)}</b>
              <span><i style={{ background: WARNA.a }} />Diunggah <b>{data[hover].diunggah}</b></span>
              <span><i style={{ background: WARNA.b }} />Disetujui <b>{data[hover].disetujui}</b></span>
            </div>
          )}
        </div>
      )}
    </div>
  )
}

// batang dengan ujung atas membulat 4px, menempel di garis dasar
function batang(x, y0, w, h) {
  if (h <= 0) return ''
  const r = Math.min(4, w / 2, h)
  return `M${x},${y0 + h} V${y0 + r} Q${x},${y0} ${x + r},${y0} H${x + w - r} Q${x + w},${y0} ${x + w},${y0 + r} V${y0 + h} Z`
}

// Batang horizontal satu seri: jumlah dokumen per kategori (label & nilai langsung).
export function GrafikKategori({ data }) {
  const maks = Math.max(1, ...data.map((d) => d.nilai))
  if (data.length === 0) return <p className="muted">Belum ada data.</p>
  return (
    <ul className="hbar" aria-label="Jumlah dokumen per kategori">
      {data.map((d) => (
        <li key={d.label} title={`${d.label}: ${d.nilai} dokumen`}>
          <span className="hbar-l">{d.label}</span>
          <span className="hbar-t"><i style={{ width: `${(d.nilai / maks) * 100}%`, background: WARNA.a }} /></span>
          <b>{d.nilai}</b>
        </li>
      ))}
    </ul>
  )
}

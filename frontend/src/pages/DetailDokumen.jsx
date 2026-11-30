import { useCallback, useEffect, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { api, bisaReview, peran, session, simpanBlob, tgl, ukuran, LABEL_STATUS } from '../api'
import { FileIcon, Modal, Status, TagInput, parseTags } from '../components/ui'

export default function DetailDokumen() {
  const { id } = useParams()
  const nav = useNavigate()
  const [data, setData] = useState(null)
  const [err, setErr] = useState('')
  const [ok, setOk] = useState('')
  const [modal, setModal] = useState(null) // 'meta' | 'versi' | 'ajukan' | {putuskan, keputusan}
  const [preview, setPreview] = useState(null) // {url, mime, nama}

  const muat = useCallback(() => api.detail(id).then(setData).catch((e) => setErr(e.message)), [id])
  useEffect(() => { muat() }, [muat])
  useEffect(() => () => preview && URL.revokeObjectURL(preview.url), [preview])

  if (err && !data) return <div className="alert error">{err}</div>
  if (!data) return <p className="muted">Memuat…</p>

  const { dokumen: d, versi, persetujuan, jejak } = data
  const s = session.get()
  const menunggu = persetujuan?.find((p) => p.status === 'menunggu')
  const selesai = (msg) => { setModal(null); setOk(msg); setErr(''); muat() }
  const gagal = (e) => { setErr(e.message); setOk('') }

  async function unduh(v) {
    try { simpanBlob(await api.file(d.id, v.versi), v.nama_file) } catch (e) { gagal(e) }
  }
  async function pratinjau(v) {
    try {
      const blob = await api.file(d.id, v.versi, true)
      setPreview({ url: URL.createObjectURL(blob), mime: v.mime, nama: `${v.nama_file} (v${v.versi})` })
    } catch (e) { gagal(e) }
  }
  async function hapus() {
    if (!confirm(`Hapus dokumen "${d.judul}"?`)) return
    try { await api.hapusDokumen(d.id); nav(d.folder_id ? `/dokumen?folder=${d.folder_id}` : '/dokumen') } catch (e) { gagal(e) }
  }
  async function batal() {
    if (!confirm('Tarik kembali pengajuan review?')) return
    try { await api.batalReview(menunggu.id); selesai('Pengajuan dibatalkan.') } catch (e) { gagal(e) }
  }

  const pemilik = d.dibuat_oleh === s?.id
  const bolehHapus = peran() === 'admin' || (pemilik && ['draf', 'ditolak'].includes(d.status))
  const bolehPutus = menunggu && bisaReview() && (menunggu.pengaju_id !== s?.id || peran() === 'admin')

  return (
    <>
      <nav className="crumb">
        <Link to="/dokumen">Dokumen</Link>
        {jejak?.map((j) => <span key={j.id}> / <Link to={`/dokumen?folder=${j.id}`}>{j.nama}</Link></span>)}
      </nav>
      <div className="page-head">
        <div className="title-row"><FileIcon mime={d.mime} /><h1 className="page-title">{d.judul}</h1><Status s={d.status} /></div>
        <div className="row">
          {data.pratinjau && <button className="secondary" onClick={() => pratinjau(versi[0])}>👁 Pratinjau</button>}
          <button onClick={() => unduh(versi[0])}>⬇ Unduh</button>
        </div>
      </div>
      {ok && <div className="alert ok">{ok}</div>}
      {err && <div className="alert error">{err}</div>}

      {menunggu && (
        <div className="alert warn workflow">
          <div><b>Menunggu persetujuan</b> — v{menunggu.versi} diajukan oleh {menunggu.nama_pengaju}, {tgl(menunggu.diajukan_pada)}
            {menunggu.catatan_pengaju && <div className="muted">“{menunggu.catatan_pengaju}”</div>}</div>
          <div className="row">
            {bolehPutus && <>
              <button className="ok-btn" onClick={() => setModal({ putuskan: menunggu, keputusan: 'disetujui' })}>Setujui</button>
              <button className="danger" onClick={() => setModal({ putuskan: menunggu, keputusan: 'ditolak' })}>Tolak</button>
            </>}
            {(menunggu.pengaju_id === s?.id || peran() === 'admin') && <button className="secondary" onClick={batal}>Tarik pengajuan</button>}
          </div>
        </div>
      )}

      <div className="two-col wide-left">
        <section className="card">
          <div className="card-head">
            <h2>Riwayat versi</h2>
            {data.boleh_ubah && d.status !== 'review' && <button className="small" onClick={() => setModal('versi')}>⬆ Versi baru</button>}
          </div>
          <table>
            <thead><tr><th>Versi</th><th>File</th><th>Diunggah</th><th /></tr></thead>
            <tbody>
              {versi.map((v) => (
                <tr key={v.id}>
                  <td><b>v{v.versi}</b>{v.versi === d.versi_terkini && <span className="tag">terkini</span>}</td>
                  <td>{v.nama_file}<div className="muted">{ukuran(v.ukuran)} · SHA-256 <span className="mono" title={v.sha256}>{v.sha256.slice(0, 12)}…</span></div>
                    {v.catatan && <div className="muted">“{v.catatan}”</div>}</td>
                  <td>{tgl(v.diunggah_pada)}<div className="muted">{v.nama_pengunggah}</div></td>
                  <td className="actions">
                    {data.pratinjau && <button className="small secondary" onClick={() => pratinjau(v)}>Lihat</button>}
                    <button className="small secondary" onClick={() => unduh(v)}>Unduh</button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>

          {persetujuan?.length > 0 && <>
            <h2 className="mt">Riwayat persetujuan</h2>
            <ol className="timeline">
              {persetujuan.map((p) => (
                <li key={p.id} className={`tl-${p.status}`}>
                  <b>v{p.versi} — {LABEL_STATUS[p.status]}</b>
                  <div className="muted">Diajukan {p.nama_pengaju}, {tgl(p.diajukan_pada)}{p.catatan_pengaju && ` · “${p.catatan_pengaju}”`}</div>
                  {p.diputuskan_pada && <div className="muted">{LABEL_STATUS[p.status]} oleh {p.nama_reviewer}, {tgl(p.diputuskan_pada)}{p.catatan_reviewer && ` · “${p.catatan_reviewer}”`}</div>}
                </li>
              ))}
            </ol>
          </>}
        </section>

        <aside className="card">
          <div className="card-head">
            <h2>Informasi</h2>
            {data.boleh_ubah && d.status !== 'review' && <button className="small secondary" onClick={() => setModal('meta')}>Ubah</button>}
          </div>
          <dl className="meta">
            <dt>Deskripsi</dt><dd>{d.deskripsi || <span className="muted">-</span>}</dd>
            <dt>Kategori</dt><dd>{d.kategori || <span className="muted">-</span>}</dd>
            <dt>Tag</dt><dd>{d.tags.length ? d.tags.map((t) => <span key={t} className="tag">{t}</span>) : <span className="muted">-</span>}</dd>
            <dt>Versi terkini</dt><dd>v{d.versi_terkini}</dd>
            <dt>Pemilik</dt><dd>{d.nama_pembuat}</dd>
            <dt>Dibuat</dt><dd>{tgl(d.dibuat_pada)}</dd>
            <dt>Diperbarui</dt><dd>{tgl(d.diperbarui_pada)}</dd>
          </dl>
          <div className="stack">
            {data.boleh_ubah && ['draf', 'ditolak'].includes(d.status) && <button onClick={() => setModal('ajukan')}>Ajukan untuk persetujuan</button>}
            {d.status === 'disetujui' && data.boleh_ubah && <p className="muted">Mengunggah versi baru akan mengembalikan status ke draf.</p>}
            {bolehHapus && <button className="danger" onClick={hapus}>Hapus dokumen</button>}
          </div>
        </aside>
      </div>

      {modal === 'meta' && <UbahMeta d={d} onClose={() => setModal(null)} onDone={() => selesai('Metadata disimpan.')} />}
      {modal === 'versi' && <VersiBaru d={d} onClose={() => setModal(null)} onDone={() => selesai('Versi baru diunggah.')} />}
      {modal === 'ajukan' && <Ajukan d={d} onClose={() => setModal(null)} onDone={() => selesai('Dokumen diajukan untuk persetujuan.')} />}
      {modal?.putuskan && <Putuskan p={modal.putuskan} keputusan={modal.keputusan} onClose={() => setModal(null)}
        onDone={() => selesai(modal.keputusan === 'disetujui' ? 'Dokumen disetujui.' : 'Dokumen ditolak.')} />}
      {preview && (
        <Modal title={preview.nama} wide onClose={() => setPreview(null)}>
          {preview.mime.startsWith('image/')
            ? <img className="preview" src={preview.url} alt={preview.nama} />
            : <iframe className="preview" src={preview.url} title={preview.nama} />}
        </Modal>
      )}
    </>
  )
}

function UbahMeta({ d, onClose, onDone }) {
  const [m, setM] = useState({ judul: d.judul, deskripsi: d.deskripsi, kategori: d.kategori, tags: d.tags.join(', ') })
  const [err, setErr] = useState('')
  const set = (k) => (e) => setM({ ...m, [k]: e.target.value })
  async function submit(e) {
    e.preventDefault()
    try { await api.ubahDokumen(d.id, { ...m, tags: parseTags(m.tags), folder_id: d.folder_id }); onDone() } catch (e) { setErr(e.message) }
  }
  return (
    <Modal title="Ubah metadata" onClose={onClose}>
      <form onSubmit={submit} className="form">
        <label>Judul<input value={m.judul} onChange={set('judul')} required maxLength={300} /></label>
        <label>Deskripsi<textarea rows="3" value={m.deskripsi} onChange={set('deskripsi')} /></label>
        <label>Kategori<input value={m.kategori} onChange={set('kategori')} /></label>
        <label>Tag<TagInput value={m.tags} onChange={(v) => setM({ ...m, tags: v })} /></label>
        {err && <div className="alert error">{err}</div>}
        <div className="row end"><button type="button" className="secondary" onClick={onClose}>Batal</button><button>Simpan</button></div>
      </form>
    </Modal>
  )
}

function VersiBaru({ d, onClose, onDone }) {
  const [file, setFile] = useState(null)
  const [catatan, setCatatan] = useState('')
  const [err, setErr] = useState('')
  const [busy, setBusy] = useState(false)
  async function submit(e) {
    e.preventDefault()
    if (!file) return setErr('Pilih file')
    setBusy(true)
    try { await api.unggahVersi(d.id, catatan, file); onDone() } catch (e) { setErr(e.message) } finally { setBusy(false) }
  }
  return (
    <Modal title={`Versi baru (v${d.versi_terkini + 1})`} onClose={onClose}>
      <form onSubmit={submit} className="form">
        <label>File<input type="file" onChange={(e) => setFile(e.target.files[0])} required /></label>
        <label>Catatan perubahan<textarea rows="2" value={catatan} onChange={(e) => setCatatan(e.target.value)} placeholder="Apa yang berubah?" /></label>
        {d.status === 'disetujui' && <div className="alert warn">Dokumen ini sudah disetujui. Versi baru akan mengubah status menjadi draf dan perlu diajukan ulang.</div>}
        {err && <div className="alert error">{err}</div>}
        <div className="row end"><button type="button" className="secondary" onClick={onClose}>Batal</button><button disabled={busy}>{busy ? 'Mengunggah…' : 'Unggah'}</button></div>
      </form>
    </Modal>
  )
}

function Ajukan({ d, onClose, onDone }) {
  const [catatan, setCatatan] = useState('')
  const [err, setErr] = useState('')
  async function submit(e) {
    e.preventDefault()
    try { await api.ajukan(d.id, catatan); onDone() } catch (e) { setErr(e.message) }
  }
  return (
    <Modal title={`Ajukan v${d.versi_terkini} untuk persetujuan`} onClose={onClose}>
      <form onSubmit={submit} className="form">
        <label>Catatan untuk reviewer<textarea rows="3" value={catatan} onChange={(e) => setCatatan(e.target.value)} placeholder="opsional" /></label>
        <p className="muted">Selama direview, dokumen tidak bisa diubah atau diberi versi baru.</p>
        {err && <div className="alert error">{err}</div>}
        <div className="row end"><button type="button" className="secondary" onClick={onClose}>Batal</button><button>Ajukan</button></div>
      </form>
    </Modal>
  )
}

export function Putuskan({ p, keputusan, onClose, onDone }) {
  const [catatan, setCatatan] = useState('')
  const [err, setErr] = useState('')
  const setuju = keputusan === 'disetujui'
  async function submit(e) {
    e.preventDefault()
    try { await api.putuskan(p.id, keputusan, catatan); onDone() } catch (e) { setErr(e.message) }
  }
  return (
    <Modal title={`${setuju ? 'Setujui' : 'Tolak'}: ${p.judul_dokumen} v${p.versi}`} onClose={onClose}>
      <form onSubmit={submit} className="form">
        <label>{setuju ? 'Catatan (opsional)' : 'Alasan penolakan'}
          <textarea rows="3" value={catatan} onChange={(e) => setCatatan(e.target.value)} required={!setuju} autoFocus />
        </label>
        {err && <div className="alert error">{err}</div>}
        <div className="row end"><button type="button" className="secondary" onClick={onClose}>Batal</button>
          <button className={setuju ? 'ok-btn' : 'danger'}>{setuju ? 'Setujui' : 'Tolak'}</button></div>
      </form>
    </Modal>
  )
}

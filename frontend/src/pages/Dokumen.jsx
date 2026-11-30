import { useCallback, useEffect, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { api, bisaTulis, peran, tgl, ukuran } from '../api'
import { FileIcon, Modal, Status, TagInput, parseTags } from '../components/ui'

// sorot: escape HTML dari cuplikan server, lalu ubah penanda «…» menjadi <mark>.
const sorot = (t) => t.replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]))
  .replace(/«/g, '<mark>').replace(/»/g, '</mark>')

export default function Dokumen() {
  const [sp, setSp] = useSearchParams()
  const folderId = sp.get('folder') || ''
  const [cari, setCari] = useState({ q: '', status: '', kategori: '', tag: '' })
  const [folder, setFolder] = useState([])
  const [jejak, setJejak] = useState([])
  const [dok, setDok] = useState([])
  const [kategori, setKategori] = useState([])
  const [tags, setTags] = useState([])
  const [err, setErr] = useState('')
  const [modal, setModal] = useState(null) // 'unggah' | 'folder' | {ubahFolder}
  const mencari = Object.values(cari).some(Boolean)

  const muat = useCallback(async () => {
    setErr('')
    try {
      const params = mencari ? cari : { folder_id: folderId }
      const [f, d] = await Promise.all([mencari ? Promise.resolve(null) : api.folder(folderId), api.dokumen(params)])
      if (f) { setFolder(f.folder); setJejak(f.jejak) }
      setDok(d)
    } catch (e) { setErr(e.message) }
  }, [folderId, cari, mencari])

  useEffect(() => { muat() }, [muat])
  useEffect(() => { api.kategori().then(setKategori).catch(() => {}); api.tag().then(setTags).catch(() => {}) }, [dok.length])

  const buka = (id) => setSp(id ? { folder: id } : {})
  const set = (k) => (e) => setCari({ ...cari, [k]: e.target.value })

  async function hapusFolder(f) {
    if (!confirm(`Hapus folder "${f.nama}"? Folder harus kosong.`)) return
    try { await api.hapusFolder(f.id); muat() } catch (e) { setErr(e.message) }
  }

  return (
    <>
      <div className="page-head">
        <h1 className="page-title">Dokumen</h1>
        {bisaTulis() && (
          <div className="row">
            <button className="secondary" onClick={() => setModal('folder')}>+ Folder</button>
            <button onClick={() => setModal('unggah')}>⬆ Unggah dokumen</button>
          </div>
        )}
      </div>

      <div className="card filters">
        <input className="grow" placeholder="Cari judul, tag, atau isi dokumen (PDF, Word, Excel)…" value={cari.q} onChange={set('q')} />
        {peran() !== 'viewer' && (
          <select value={cari.status} onChange={set('status')}>
            <option value="">Semua status</option>
            <option value="draf">Draf</option><option value="review">Direview</option>
            <option value="disetujui">Disetujui</option><option value="ditolak">Ditolak</option>
          </select>
        )}
        <select value={cari.kategori} onChange={set('kategori')}>
          <option value="">Semua kategori</option>
          {kategori.map((k) => <option key={k}>{k}</option>)}
        </select>
        <select value={cari.tag} onChange={set('tag')}>
          <option value="">Semua tag</option>
          {tags.map((k) => <option key={k}>{k}</option>)}
        </select>
        {mencari && <button className="secondary" onClick={() => setCari({ q: '', status: '', kategori: '', tag: '' })}>Reset</button>}
      </div>

      {err && <div className="alert error">{err}</div>}

      <section className="card">
        {mencari ? <h2>Hasil pencarian ({dok.length})</h2> : (
          <nav className="crumb">
            <button className="link-btn" onClick={() => buka('')}>Semua dokumen</button>
            {jejak.map((j) => <span key={j.id}> / <button className="link-btn" onClick={() => buka(j.id)}>{j.nama}</button></span>)}
          </nav>
        )}
        <table className="files">
          <thead><tr><th>Nama</th><th>Status</th><th>Kategori</th><th>Ukuran</th><th>Diperbarui</th><th /></tr></thead>
          <tbody>
            {!mencari && folder.map((f) => (
              <tr key={'f' + f.id} className="clickable" onClick={() => buka(f.id)}>
                <td><span className="ficon folder">📁</span> <b>{f.nama}</b> <small className="muted">{f.jml_folder} folder · {f.jml_dokumen} dokumen</small></td>
                <td /><td /><td /><td>{tgl(f.dibuat_pada)}</td>
                <td className="actions" onClick={(e) => e.stopPropagation()}>
                  {peran() === 'admin' && <>
                    <button className="small secondary" onClick={() => setModal({ ubahFolder: f })}>Ubah</button>
                    <button className="small danger" onClick={() => hapusFolder(f)}>Hapus</button>
                  </>}
                </td>
              </tr>
            ))}
            {dok.map((d) => (
              <tr key={d.id}>
                <td><FileIcon mime={d.mime} /> <Link to={`/dokumen/${d.id}`}><b>{d.judul}</b></Link>
                  {d.cuplikan && <div className="snippet" dangerouslySetInnerHTML={{ __html: sorot(d.cuplikan) }} />}
                  <div className="muted">{d.nama_file} · v{d.versi_terkini}{d.tags.length > 0 && ' · '}{d.tags.map((t) => <span key={t} className="tag">{t}</span>)}</div></td>
                <td><Status s={d.status} /></td>
                <td>{d.kategori || <span className="muted">-</span>}</td>
                <td>{ukuran(d.ukuran)}</td>
                <td>{tgl(d.diperbarui_pada)}<div className="muted">{d.nama_pembuat}</div></td>
                <td />
              </tr>
            ))}
            {folder.length + dok.length === 0 && <tr><td colSpan="6" className="center muted">Kosong.</td></tr>}
          </tbody>
        </table>
      </section>

      {modal === 'unggah' && <Unggah folderId={folderId} kategori={kategori} tags={tags} onClose={() => setModal(null)} onDone={() => { setModal(null); muat() }} />}
      {modal === 'folder' && <FolderBaru parentId={folderId} onClose={() => setModal(null)} onDone={() => { setModal(null); muat() }} />}
      {modal?.ubahFolder && <UbahFolder f={modal.ubahFolder} onClose={() => setModal(null)} onDone={() => { setModal(null); muat() }} />}
    </>
  )
}

function Unggah({ folderId, kategori, tags, onClose, onDone }) {
  const [file, setFile] = useState(null)
  const [m, setM] = useState({ judul: '', deskripsi: '', kategori: '', tags: '', catatan: '' })
  const [err, setErr] = useState('')
  const [busy, setBusy] = useState(false)
  const set = (k) => (e) => setM({ ...m, [k]: e.target.value })

  async function submit(e) {
    e.preventDefault()
    if (!file) return setErr('Pilih file terlebih dahulu')
    setBusy(true); setErr('')
    try {
      await api.unggah({ ...m, tags: parseTags(m.tags), folder_id: folderId ? Number(folderId) : null }, file)
      onDone()
    } catch (e) { setErr(e.message) } finally { setBusy(false) }
  }

  return (
    <Modal title="Unggah dokumen" onClose={onClose}>
      <form onSubmit={submit} className="form">
        <label className={`drop ${file ? 'has' : ''}`}
          onDragOver={(e) => e.preventDefault()}
          onDrop={(e) => { e.preventDefault(); const f = e.dataTransfer.files[0]; if (f) { setFile(f); if (!m.judul) setM({ ...m, judul: f.name.replace(/\.[^.]+$/, '') }) } }}>
          <input type="file" hidden onChange={(e) => { const f = e.target.files[0]; setFile(f); if (f && !m.judul) setM({ ...m, judul: f.name.replace(/\.[^.]+$/, '') }) }} />
          {file ? <><b>{file.name}</b><span>{(file.size / 1048576).toFixed(2)} MB · klik untuk ganti</span></> : <><b>Klik atau seret file ke sini</b><span>PDF, Office, gambar, dll.</span></>}
        </label>
        <label>Judul<input value={m.judul} onChange={set('judul')} required maxLength={300} /></label>
        <label>Deskripsi<textarea rows="2" value={m.deskripsi} onChange={set('deskripsi')} /></label>
        <div className="grid2">
          <label>Kategori
            <input list="saran-kat" value={m.kategori} onChange={set('kategori')} placeholder="mis. Surat Keputusan" />
            <datalist id="saran-kat">{kategori.map((k) => <option key={k} value={k} />)}</datalist>
          </label>
          <label>Tag<TagInput value={m.tags} onChange={(v) => setM({ ...m, tags: v })} saran={tags} /></label>
        </div>
        <label>Catatan versi<input value={m.catatan} onChange={set('catatan')} placeholder="opsional" /></label>
        {err && <div className="alert error">{err}</div>}
        <div className="row end"><button type="button" className="secondary" onClick={onClose}>Batal</button><button disabled={busy}>{busy ? 'Mengunggah…' : 'Unggah'}</button></div>
      </form>
    </Modal>
  )
}

function FolderBaru({ parentId, onClose, onDone }) {
  const [nama, setNama] = useState('')
  const [err, setErr] = useState('')
  async function submit(e) {
    e.preventDefault()
    try { await api.buatFolder(nama, parentId ? Number(parentId) : null); onDone() } catch (e) { setErr(e.message) }
  }
  return (
    <Modal title="Folder baru" onClose={onClose}>
      <form onSubmit={submit} className="form">
        <label>Nama folder<input value={nama} onChange={(e) => setNama(e.target.value)} autoFocus required maxLength={120} /></label>
        {err && <div className="alert error">{err}</div>}
        <div className="row end"><button type="button" className="secondary" onClick={onClose}>Batal</button><button>Buat</button></div>
      </form>
    </Modal>
  )
}

function UbahFolder({ f, onClose, onDone }) {
  const [nama, setNama] = useState(f.nama)
  const [err, setErr] = useState('')
  async function submit(e) {
    e.preventDefault()
    try { await api.ubahFolder(f.id, { nama }); onDone() } catch (e) { setErr(e.message) }
  }
  return (
    <Modal title="Ubah nama folder" onClose={onClose}>
      <form onSubmit={submit} className="form">
        <label>Nama folder<input value={nama} onChange={(e) => setNama(e.target.value)} autoFocus required maxLength={120} /></label>
        {err && <div className="alert error">{err}</div>}
        <div className="row end"><button type="button" className="secondary" onClick={onClose}>Batal</button><button>Simpan</button></div>
      </form>
    </Modal>
  )
}

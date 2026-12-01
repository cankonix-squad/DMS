// Postgres lokal untuk pengembangan (data di backend/data/pgdata, port 55433).
import EmbeddedPostgres from 'embedded-postgres'
import { fileURLToPath } from 'node:url'
import { existsSync } from 'node:fs'
const pg = new EmbeddedPostgres({ databaseDir: fileURLToPath(new URL('../../backend/data/pgdata', import.meta.url)), port: 55433, user: 'dms', password: 'dms', persistent: true })
const dir = fileURLToPath(new URL('../../backend/data/pgdata', import.meta.url))
if (!existsSync(dir)) { await pg.initialise(); console.log('database baru dibuat') }
await pg.start()
const c = pg.getPgClient(); await c.connect()
if (!(await c.query("SELECT 1 FROM pg_database WHERE datname='dms'")).rowCount) await c.query('CREATE DATABASE dms')
await c.end()
console.log('postgres siap di :55433')
const stop = async () => { await pg.stop(); process.exit(0) }
process.on('SIGINT', stop); process.on('SIGTERM', stop)
setInterval(() => {}, 1 << 30)

#!/bin/bash
# Menjalankan database lokal, backend, dan frontend sekaligus untuk pengembangan.
#   ./scripts/dev.sh        → buka http://localhost:5173, hentikan semua dengan Ctrl+C
# Layanan yang portnya sudah terpakai dianggap sudah berjalan dan tidak dijalankan ulang.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
LOG="$ROOT/backend/data/logs"
mkdir -p "$LOG"

[ -f "$ROOT/.env" ] || { echo "File .env belum ada (salin dari .env.example)"; exit 1; }
set -a; . "$ROOT/.env"; set +a

DB_PORT=55433
API_PORT="${ADDR##*:}"; API_PORT="${API_PORT:-8080}"
WEB_PORT=5173
PIDS=(); N=0

terpakai() { nc -z localhost "$1" >/dev/null 2>&1; }
tunggu() { # tunggu <port> <nama>
  for _ in $(seq 1 120); do terpakai "$1" && { echo "✓ $2 siap di :$1"; return; }; sleep 0.5; done
  echo "✗ $2 tidak juga siap; lihat log di $LOG"; exit 1
}
berhenti() {
  trap - INT TERM EXIT
  echo; echo "Menghentikan layanan…"
  # urutan terbalik: frontend, backend, lalu database (agar database berhenti dengan rapi)
  for ((i=N-1; i>=0; i--)); do
    pkill -TERM -P "${PIDS[i]}" 2>/dev/null || true
    kill -TERM "${PIDS[i]}" 2>/dev/null || true
    wait "${PIDS[i]}" 2>/dev/null || true
  done
  echo "Selesai."
  exit 0
}
trap berhenti INT TERM EXIT

# 1. Database
if terpakai $DB_PORT; then echo "• database sudah berjalan di :$DB_PORT"; else
  [ -d "$ROOT/scripts/devdb/node_modules" ] || (cd "$ROOT/scripts/devdb" && npm install --silent)
  (cd "$ROOT/scripts/devdb" && exec node dev.mjs) >"$LOG/db.log" 2>&1 & PIDS[N]=$!; N=$((N+1))
  for _ in $(seq 1 240); do grep -q "postgres siap" "$LOG/db.log" && break; sleep 0.5; done
  tunggu $DB_PORT database
fi

# 2. Backend
if terpakai "$API_PORT"; then echo "• backend sudah berjalan di :$API_PORT"; else
  (cd "$ROOT/backend" && exec go run ./cmd/server) >"$LOG/backend.log" 2>&1 & PIDS[N]=$!; N=$((N+1))
  tunggu "$API_PORT" backend
fi

# 3. Frontend
if terpakai $WEB_PORT; then echo "• frontend sudah berjalan di :$WEB_PORT"; else
  [ -d "$ROOT/frontend/node_modules" ] || (cd "$ROOT/frontend" && npm install --silent)
  (cd "$ROOT/frontend" && API_TARGET="http://localhost:$API_PORT" exec npx vite --port $WEB_PORT --strictPort) >"$LOG/frontend.log" 2>&1 & PIDS[N]=$!; N=$((N+1))
  tunggu $WEB_PORT frontend
fi

echo
echo "Aplikasi siap: http://localhost:$WEB_PORT   (log: $LOG)"
if [ $N -eq 0 ]; then trap - INT TERM EXIT; exit 0; fi
echo "Tekan Ctrl+C untuk menghentikan."
# tetap berjalan; bila salah satu layanan mati, hentikan semuanya
while :; do
  for ((i=0; i<N; i++)); do kill -0 "${PIDS[i]}" 2>/dev/null || break 2; done
  sleep 2
done
echo "Salah satu layanan berhenti; lihat log di $LOG"

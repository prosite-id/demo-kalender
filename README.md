# demo-kalender

Demo kalender dengan frontend dan backend dalam satu repositori.

```
backend/    REST API Go, disusun mengikuti github.com/evrone/go-clean-template
  cmd/app/             titik masuk
  config/              pengaturan dari variabel lingkungan
  internal/entity/     objek bisnis dan aturannya
  internal/usecase/    logika bisnis (antarmuka + implementasi)
  internal/repo/       antarmuka penyimpanan; memory/ = penyimpanan di memori
  internal/controller/restapi/   rute HTTP dan JSON
  internal/app/        perakitan dan start/stop server
frontend/   Vite + TypeScript: tampilan kalender per bulan
.prosite/ci.json   perintah CI yang dibaca executor Prosite dari cabang bawaan
```

## Menjalankan

```bash
cd backend && go run ./cmd/app          # API di :8080 (ubah dengan PORT=...)
cd frontend && npm ci && npm run dev    # tampilan di :5173, /v1 diteruskan ke :8080
```

## API

| Metode | Jalur | Keterangan |
|---|---|---|
| `POST` | `/v1/events` | body `{"title","description","date"}`, `date` = `YYYY-MM-DD`; 201 |
| `GET` | `/v1/events?month=YYYY-MM` | acara satu bulan, urut tanggal |
| `DELETE` | `/v1/events/{id}` | 204; 404 bila tidak ada |
| `GET` | `/healthz` | 200 |

Penyimpanan saat ini di memori: acara hilang bila proses dimulai ulang.

## Tes

```bash
cd backend && go vet ./... && go test ./...
cd frontend && npm test && npm run build
```

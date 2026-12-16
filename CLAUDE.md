# CLAUDE.md

Panduan untuk agent yang mengerjakan repo `demo-kalender`. Executor Prosite membaca file ini dari cabang bawaan dan
menambahkannya ke prompt agent, jadi aturan di sini berlaku untuk setiap job.

## Struktur

- `backend/`: REST API Go. Module `github.com/prosite-id/demo-kalender/backend`, `go 1.22`, hanya pustaka standar.
  Jangan menambah dependensi tanpa alasan yang disebut di PR. Lapisannya mengikuti `evrone/go-clean-template`
  (diadaptasi ke repo ini): untuk setiap perubahan di `backend/`, baca skill `go-clean-backend`
  di `.prosite/skills/go-clean-backend/SKILL.md`. Executor hanya memuat skill bila `RUNNER_SKILLS` diisi di mesinnya.
  - `cmd/app/`: titik masuk. Jangan menaruh logika bisnis di sini.
  - `config/`: pengaturan dari variabel lingkungan (`PORT`).
  - `internal/entity/`: objek dan aturannya (`Validate`, `ValidateMonth`, `InvalidError`, `ErrNotFound`).
  - `internal/usecase/`: logika bisnis. Antarmuka `Event` dan implementasi `EventService`.
  - `internal/repo/`: antarmuka penyimpanan (`Events`). `memory/` adalah implementasi di memori.
  - `internal/controller/restapi/`: router (`router.go`), handler (`event.go`), dan respons JSON (`response.go`).
  - `internal/app/`: perakitan dan start/stop server dengan graceful shutdown.
- `frontend/`: Vite, TypeScript, Vitest.
  - `src/calendar.ts`: logika kalender yang murni (grid bulan, pindah bulan). Tes ada di `calendar.test.ts`.
  - `src/api.ts`: klien untuk API. Semua pemanggilan `fetch` ada di sini.
  - `src/main.ts`: UI. Teks dari pengguna dimasukkan dengan `textContent`, jangan dengan `innerHTML`.
- `.prosite/ci.json`: perintah CI yang dijalankan executor. Jangan diubah kecuali atas permintaan manusia.

## Perintah

```bash
cd backend && go vet ./... && go test ./...
cd frontend && npm ci && npm test && npm run build
```

Keduanya harus lulus sebelum PR dibuat.

## Aturan

- Kode, identifier, komentar, dan nama berkas dalam bahasa Inggris. Pesan untuk pengguna (yang dikirim ke klien atau
  tampil di UI) dalam bahasa Indonesia, seperti yang sudah ada di `entity` dan `restapi`.
- Aturan validasi ada di `entity`. Handler hanya memetakan error ke status: `InvalidError` jadi 400, `ErrNotFound` jadi
  404, dan error lain jadi 500 tanpa detail ke klien (detailnya masuk log).
- Setiap perubahan perilaku disertai tes. Tes tidak boleh bergantung pada jaringan atau waktu nyata; gunakan jam yang
  disuntikkan seperti di `usecase.NewEventService`.
- Penyimpanan saat ini di memori. Menambah database berarti implementasi baru di `internal/repo/`, bukan mengubah
  `usecase`.
- Jangan mengubah `.prosite/ci.json`, path module di `go.mod`, atau `package-lock.json` tanpa alasan yang ditulis di PR.

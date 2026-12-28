# demo-hris-backend

Backend HRIS (Go, `net/http` standar).

## Environment

Salin `.env.example` dan atur nilainya. Semua variabel opsional:

| Variabel   | Fungsi                                   |
|------------|------------------------------------------|
| `PORT`     | Port server (default `8080`)             |
| `DATA_DIR` | Folder berkas data (mis. SQLite)         |

Jangan menulis kunci API, token, atau kredensial di kode; baca dari environment.

## Perintah

- `make vet` / `make test` / `make build`; `make ci` menjalankan ketiganya berurutan.
- `make run` menyalakan server; cek `GET /health` dan `GET /api/health`.

## CI/CD

- `.prosite/ci.json` — perintah pemeriksaan yang dijalankan Prosite (`go vet`, `go test`).
- `.prosite/preview.json` — build dan start backend di belakang pratinjau.
- `ci/github-actions.yml` — pipeline GitHub Actions. Salin ke `.github/workflows/ci.yml`
  secara manual (butuh izin `workflows`; GitHub App Prosite tidak punya izin itu).

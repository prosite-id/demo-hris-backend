# Panduan Backend (Go)

- Gunakan **Go** (`net/http` standar, penyimpanan SQLite/JSON atau PostgreSQL).
- Jadikan `prototipe/index.html` sebagai acuan fitur, entitas data, dan endpoint API yang dibutuhkan.
- Pastikan `go vet ./...` dan `go test ./...` selalu lulus.
- Pasang semua rute aplikasi di bawah `/api/` (mis. `/api/orders`). Di pratinjau, hanya `/api/` yang diteruskan ke backend.
- Server membaca port dari env `PORT` dan menjawab `/health` dengan 200. Di pratinjau hanya ada env `PORT` dan `DATA_DIR`, jadi backend harus bisa menyala tanpa env lain.
- Simpan berkas data (mis. SQLite) di folder `DATA_DIR` bila env itu ada. Berkas di folder lain hilang setiap kali backend diperbarui.
- Untuk SQLite pakai driver tanpa CGO (`modernc.org/sqlite`): backend dibangun dengan `CGO_ENABLED=0`.
- `.prosite/preview.json` mengatur cara backend dibangun dan dinyalakan di belakang pratinjau. Pertahankan, atau buat bila backend punya repositori sendiri dan berkas itu belum ada.

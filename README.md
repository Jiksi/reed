# wa-reader

Service lokal berbasis **Go** agar AI dapat **membaca dan mencari** pesan WhatsApp (**read-only**) dengan kontrol privasi berlapis.

> **Peringatan ToS:** `wa-reader` memakai `go.mau.fi/whatsmeow` (linked device tidak resmi). Gunakan **nomor WhatsApp sekunder** untuk uji coba terlebih dahulu.

## Fitur Utama
- **Read-only total:** Tidak ada kode untuk mengirim, membalas, menghapus, atau mengirim read-receipt. Dicek otomatis lewat `make check-readonly` / CI.
- **Privasi 5 lapis:**
  1. Filter ingestion default-deny (`allowlist`) + resolusi JID ↔ `@lid`.
  2. Semua query API wajib lewat SQL view `readable_messages` (dibatasi `allowed_chats` & `max_age_days`).
  3. Redaksi otomatis (nomor kartu, OTP, keyword sensitif, token URL) + pemotongan teks panjang.
  4. Scope per token (daftar chat & batas umur pesan per token, hash SHA-256 constant-time).
  5. Audit log tanpa isi pesan, retensi harian, `purge --chat`, dan kill switch `pause`/`resume`.
- **REST API GET-only** (`127.0.0.1:8787`) & **MCP server** (`wa-reader mcp`, transport stdio).

## Instalasi & Build

```bash
git clone https://github.com/Jiksi/reed.git
cd reed
go build -o bin/wa-reader ./cmd/wa-reader
```

Di Windows PowerShell (jika `go` ada di `D:\go_bin\go\bin`):

```powershell
$env:PATH = "D:\go_bin\go\bin;" + $env:PATH
go build -o bin\wa-reader.exe .\cmd\wa-reader
```

## Konfigurasi & Login Pertama

1. Edit `config.yaml` (masukkan JID dan label chat yang diizinkan pada `privacy.chats`).
2. Buat token API baru (hanya hash SHA-256 yang disimpan di `config.yaml`):
   ```bash
   ./bin/wa-reader tokens new --name ai-local --chats "*" --max-age 90
   ```
   Simpan token mentah yang tampil ke `.env` atau konfigurasi klien MCP.
3. Jalankan service dan scan QR code dari **WhatsApp → Perangkat Tertaut**:
   ```bash
   ./bin/wa-reader run
   ```
   Sesi tersimpan di `data/session.db`, sehingga restart berikutnya tidak perlu scan ulang.

## Perintah CLI

| Perintah | Fungsi |
|---|---|
| `wa-reader run [-config config.yaml]` | Menjalankan client WA + REST API (`127.0.0.1:8787`) |
| `wa-reader mcp` | Menjalankan MCP server stdio (`WA_READER_URL`, `WA_READER_TOKEN`) |
| `wa-reader tokens new --name <n> [--chats "..."] [--max-age 90]` | Membuat bearer token baru |
| `wa-reader tokens revoke --name <n>` | Mencabut bearer token |
| `wa-reader purge --chat "<label/JID>"` | Menghapus semua pesan satu chat + indeks FTS5 |
| `wa-reader pause` / `resume` | Kill switch darurat (menghentikan ingestion & API → `503`) |
| `wa-reader status` | Menampilkan status pause, jumlah chat, pesan, dan audit log |

## Contoh `curl`

```bash
export T="<token-mentah>"
curl -s -H "Authorization: Bearer $T" http://127.0.0.1:8787/health
curl -s -H "Authorization: Bearer $T" "http://127.0.0.1:8787/chats?q=klien"
curl -s -H "Authorization: Bearer $T" "http://127.0.0.1:8787/search?q=alamat&chat=Klien%20A&since=7d&limit=10"
curl -s -H "Authorization: Bearer $T" "http://127.0.0.1:8787/chats/Klien%20A/messages?limit=20"
```

## Integrasi MCP

Tambahkan ke konfigurasi klien MCP Anda:

```json
{
  "mcpServers": {
    "whatsapp": {
      "command": "/path/ke/bin/wa-reader",
      "args": ["mcp"],
      "env": {
        "WA_READER_URL": "http://127.0.0.1:8787",
        "WA_READER_TOKEN": "<token-mentah>"
      }
    }
  }
}
```

## Menjalankan sebagai Service & Backup

- **Linux (`systemd`):** gunakan template [deploy/wa-reader.service](deploy/wa-reader.service).
- **Windows:** jalankan `wa-reader.exe run` lewat Task Scheduler atau NSSM setelah login QR pertama selesai.
- **Backup terjadwal:** gunakan `sqlite3 data/messages.db ".backup ..."` (atau [deploy/backup.ps1](deploy/backup.ps1) di Windows) agar konsisten saat WAL aktif.

## Troubleshooting

- **QR tidak muncul / gagal connect:** pastikan `data/` memiliki izin tulis dan koneksi internet stabil; cek log di stderr.
- **`401 unauthorized`:** pastikan header `Authorization: Bearer <token>` cocok dengan token dari `tokens new`.
- **`404 not_found` pada chat yang ada:** pastikan chat terdaftar di `privacy.chats` dan masuk dalam `chats` pada scope token.
- **`503 paused`:** jalankan `wa-reader resume`.

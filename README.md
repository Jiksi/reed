# reed

Service lokal berbasis **Go** agar AI dapat **membaca dan mencari** pesan WhatsApp (**read-only**) dengan kontrol privasi berlapis, dilengkapi **Web App visual (React + shadcn/ui)** yang ter-embed langsung ke dalam binary tunggal.

> **Peringatan ToS:** `reed` memakai `go.mau.fi/whatsmeow` (linked device tidak resmi). Gunakan **nomor WhatsApp sekunder** untuk uji coba terlebih dahulu.

## Fitur Utama
- **Read-only total:** Tidak ada kode untuk mengirim, membalas, menghapus, atau mengirim read-receipt. Dicek otomatis lewat `make check-readonly` / CI.
- **Web App shadcn/ui Ter-embed (`http://127.0.0.1:8787`):**
  - **QR Login & Status Real-Time (SSE):** Scan QR WhatsApp langsung dari browser, reconnect, dan unlink/logout.
  - **Checklist Whitelist Dinamis (Hot-Reload):** Centang grup atau kontak DM dari direktori WhatsApp, ubah label AI, atur retensi per chat (`30d` / `90d` / `permanen`), dan toggle unduh media tanpa restart service.
  - **Download Old Chat / All Old Chats:** Tarik pesan lama secara on-demand per chat atau seluruh chat whitelisted dengan progress bar real-time, plus fallback **Import Export WA (`.txt` / `.zip`)**.
  - **Chat Explorer & Global Search (FTS5):** Baca riwayat pesan dengan toggle **AI View (Redacted) vs Raw View**, filter tipe media/link, statistik chat, dan **Export** ke `JSON`, `Markdown`, `CSV`, atau `TXT`.
  - **MCP & Token Manager:** Buat/cabut scoped bearer token, salin konfigurasi MCP (`stdio` atau `Streamable HTTP /mcp`), dan pantau **Audit Log** tanpa menyimpan isi pesan.
  - **Privacy & Redaction Tester:** Atur redaksi kartu, OTP, keyword sensitif, serta uji langsung preview output AI.
- **Privasi 5 lapis:**
  1. Filter ingestion default-deny (`allowlist`) + resolusi JID ↔ `@lid` (hanya metadata direktori yang dicatat untuk chat non-whitelist).
  2. Semua query AI wajib lewat SQL view `readable_messages` (dibatasi `allowed_chats` & retensi per-chat/global).
  3. Redaksi otomatis (nomor kartu, OTP, keyword sensitif, token URL) + pemotongan teks panjang.
  4. Scope per token (daftar chat & batas umur pesan per token, hash SHA-256 constant-time).
  5. Audit log tanpa isi pesan, retensi harian, `purge --chat`, dan kill switch `pause`/`resume`.
- **REST API GET-only** (`127.0.0.1:8787`) & **MCP Server** (`reed mcp` stdio + **Streamable HTTP** di `/mcp`) dengan 6 tools: `list_chats`, `search_messages`, `get_chat_messages`, `get_message_context`, `get_chat_stats`, `list_shared_links`.

## Instalasi & Build

```bash
git clone https://github.com/Jiksi/reed.git
cd reed
cd web && npm install && npm run build && cd ..
go build -o bin/reed ./cmd/reed
```

Di Windows PowerShell (jika `go` ada di `D:\go_bin\go\bin`):

```powershell
cd web; npm.cmd install; npm.cmd run build; cd ..
$env:PATH = "D:\go_bin\go\bin;" + $env:PATH
go build -o bin\reed.exe .\cmd\reed
```

## Menjalankan & Setup Pertama

1. Jalankan service:
   ```powershell
   .\bin\reed.exe run
   ```
2. Buka Web UI di **`http://127.0.0.1:8787`** lalu scan QR code dari **WhatsApp → Perangkat Tertaut**.
3. Buka menu **Whitelist & Sync** untuk mencentang grup/kontak yang diizinkan dan menarik *old chat*.
4. Buka menu **MCP & Tokens** untuk membuat token baru dan menyalin konfigurasi MCP.

## Integrasi MCP

### Opsi A: Streamable HTTP (`/mcp`)
```json
{
  "mcpServers": {
    "whatsapp": {
      "url": "http://127.0.0.1:8787/mcp",
      "headers": {
        "Authorization": "Bearer <token-mentah>"
      }
    }
  }
}
```

### Opsi B: Stdio (`reed mcp`)
```json
{
  "mcpServers": {
    "whatsapp": {
      "command": "/path/ke/bin/reed",
      "args": ["mcp"],
      "env": {
        "REED_URL": "http://127.0.0.1:8787",
        "REED_TOKEN": "<token-mentah>"
      }
    }
  }
}
```

## Perintah CLI

| Perintah | Fungsi |
|---|---|
| `reed run [-config config.yaml]` | Menjalankan WA reader + Web UI + REST API + MCP HTTP (`127.0.0.1:8787`) |
| `reed mcp` | Menjalankan MCP server stdio (`REED_URL`, `REED_TOKEN`) |
| `reed tokens new\|revoke\|list` | Mengelola bearer token di SQLite |
| `reed groups` | Menampilkan daftar grup WhatsApp beserta JID |
| `reed purge --chat "<label/JID>"` | Menghapus semua pesan satu chat + indeks FTS5 |
| `reed pause` / `resume` | Kill switch darurat (menghentikan ingestion & AI API → `503`) |
| `reed status` | Menampilkan status pause, jumlah chat, pesan, token, dan audit log |

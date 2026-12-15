export type Language = "id" | "en"

export const translations = {
  id: {
    // Common
    "common.refresh": "Refresh",
    "common.cancel": "Batal",
    "common.close": "Tutup",
    "common.save": "Simpan",
    "common.copy": "Salin",
    "common.copied": "Disalin ke clipboard",
    "common.copyError": "Gagal menyalin ke clipboard",
    "common.filter": "Filter",
    "common.loading": "Memuat…",
    "common.previous": "Sebelumnya",
    "common.next": "Berikutnya",
    "common.open": "Buka",
    "common.search": "Cari",
    "common.delete": "Hapus",
    "common.all": "Semua",

    // Navigation & Sidebar
    "nav.workspaceGroup": "Workspace",
    "nav.securityGroup": "Keamanan & Sistem",
    "nav.dashboard": "Dashboard",
    "nav.whitelist": "Whitelist & Sync",
    "nav.chats": "Chat Explorer",
    "nav.mcp": "MCP & Tokens",
    "nav.privacy": "Privacy & Redaction",
    "nav.audit": "Audit Log",
    "nav.subtitle": "Read-Only WA MCP",
    "nav.readOnlyTitle": "Mode: Strictly Read-Only",
    "nav.readOnlyDesc": "Loopback 127.0.0.1 only · Tanpa kode kirim/balas",
    "nav.toggleTheme": "Ubah tema",
    "nav.switchLanguage": "Bahasa / Language",
    "nav.langIndonesian": "Bahasa Indonesia (ID)",
    "nav.langEnglish": "English (EN)",

    // Header & Status
    "header.waConnected": "WA Terhubung",
    "header.waQrPending": "Perlu Scan QR",
    "header.waConnecting": "Menghubungkan…",
    "header.waLoggedOut": "Logged Out",
    "header.waError": "WA Error",
    "header.waDisconnected": "Terputus",
    "header.syncing": "Sync ({count})",
    "header.pauseKillSwitch": "Pause Kill-Switch",
    "header.resumeService": "Resume Service",
    "header.pausedBanner":
      "Service sedang dalam mode PAUSE — ingestion pesan baru dan seluruh endpoint AI/MCP dinonaktifkan (HTTP 503).",
    "header.pausedToast": "Service dijeda (AI & ingestion dihentikan)",
    "header.resumedToast": "Service dilanjutkan",
    "header.pauseErrorToast": "Gagal mengubah status pause",

    // WA states
    "waState.disconnected": "Terputus",
    "waState.connecting": "Menghubungkan",
    "waState.qr_pending": "Menunggu Scan QR",
    "waState.connected": "Terhubung",
    "waState.logged_out": "Keluar (Logged Out)",
    "waState.error": "Error",

    // Sync job statuses
    "syncStatus.queued": "antre",
    "syncStatus.running": "berjalan",
    "syncStatus.completed": "selesai",
    "syncStatus.cancelled": "dibatalkan",
    "syncStatus.failed": "gagal",

    // Dashboard
    "dashboard.title": "Dashboard",
    "dashboard.subtitle":
      "Monitor koneksi WhatsApp, indeks pesan lokal, dan aktivitas MCP secara real-time.",
    "dashboard.downloadAllOld": "Tarik Semua Old Chat",
    "dashboard.kpiWhitelisted": "Chat Whitelisted",
    "dashboard.kpiFromDiscovered": "dari {count} chat terdeteksi",
    "dashboard.kpiIndexedMessages": "Pesan Terindeks",
    "dashboard.kpiTotalStored": "Total tersimpan: {count}",
    "dashboard.kpiMcpCalls24h": "Panggilan MCP / API (24j)",
    "dashboard.kpiTotalAuditLog": "Total audit log: {count}",
    "dashboard.kpiActiveTokens": "Token Aktif",
    "dashboard.kpiManageTokens": "Kelola token & config →",
    "dashboard.waCardTitle": "Koneksi WhatsApp (Linked Device)",
    "dashboard.waCardDesc": "Sesi lokal {path} · strictly read-only.",
    "dashboard.viewLogs": "Lihat Log",
    "dashboard.qrInstructions":
      "Buka WhatsApp di HP → Perangkat Tertaut → Tautkan Perangkat",
    "dashboard.resetSessionQr": "Reset Sesi / QR Baru",
    "dashboard.linkedDeviceFallback": "WhatsApp Linked Device",
    "dashboard.connectedAgo": "Terhubung {time}",
    "dashboard.online": "Online",
    "dashboard.refreshGroupsContacts": "Refresh Grup & Kontak",
    "dashboard.chooseWhitelist": "Pilih Whitelist →",
    "dashboard.switchAccountReset": "Ganti Akun / Reset",
    "dashboard.unlinkLogout": "Unlink / Logout",
    "dashboard.statusLabel": "Status: {state}",
    "dashboard.connectPrompt":
      "Klik tombol di bawah untuk menghubungkan atau memunculkan QR Code baru.",
    "dashboard.connectShowQr": "Hubungkan / Munculkan QR",
    "dashboard.connecting": "Menghubungkan…",
    "dashboard.resetWaSession": "Reset Sesi WA",
    "dashboard.switchNumberHint": "Mau ganti nomor / hapus DB?",
    "dashboard.openResetMenu": "Buka Menu Reset →",
    "dashboard.chartTitle": "Aktivitas Query MCP & API (14 Hari Terakhir)",
    "dashboard.chartDesc":
      "Hanya mencatat jumlah akses & endpoint — tidak pernah menyimpan isi pesan.",
    "dashboard.chartEmpty":
      "Belum ada panggilan MCP / API dalam 14 hari terakhir.",
    "dashboard.syncHistoryTitle":
      "Riwayat Penarikan Old Chat (On-Demand Backfill)",
    "dashboard.syncHistoryDesc":
      "Progress sinkronisasi pesan lama dari HP utama per chat whitelisted.",
    "dashboard.manageInWhitelist": "Kelola di Whitelist →",
    "dashboard.syncHistoryEmptyBefore": "Belum ada sync job. Buka halaman ",
    "dashboard.syncHistoryEmptyLink": "Whitelist & Sync",
    "dashboard.syncHistoryEmptyAfter": " untuk menarik chat lama.",
    "dashboard.messagesAdded": "+{count} pesan",
    "dashboard.chunkProgress": "Chunk {completed}/{requested}",
    "dashboard.oldestLabel": "Tertua: {date}",
    "dashboard.cancelJob": "Batal",
    "dashboard.logsDialogTitle": "Log Diagnostik Service (Live)",
    "dashboard.logsDialogDesc":
      "Menampilkan 120 baris log terbaru tanpa isi pesan WhatsApp.",
    "dashboard.logsEmpty": "Belum ada log tercatat.",
    "dashboard.loadError": "Gagal memuat overview",
    "dashboard.connectToast": "Menghubungkan ke WhatsApp…",
    "dashboard.logoutConfirm":
      "Putuskan perangkat tertaut WhatsApp? Anda perlu scan QR ulang nanti.",
    "dashboard.logoutSuccess": "Perangkat WhatsApp berhasil diputus",
    "dashboard.refreshDirSuccess":
      "Direktori diperbarui ({count} chat ditemukan)",
    "dashboard.syncAllStarted": "Sync all dimulai untuk {count} chat whitelisted",
    "dashboard.cancelRequested": "Permintaan pembatalan dikirim",
    "dashboard.resetSessionConfirm":
      "Reset sesi WhatsApp (hapus session.db) dan buat QR baru? Pesan & whitelist tetap aman.",
    "dashboard.resetSessionSuccess": "Sesi WhatsApp di-reset; menunggu QR baru…",

    // Whitelist
    "whitelist.title": "Whitelist & Old Chat Sync",
    "whitelist.subtitle":
      "Centang kontak atau grup yang boleh dibaca AI. Perubahan langsung aktif tanpa restart.",
    "whitelist.syncDepth": "Kedalaman sync:",
    "whitelist.chunksOption": "{chunks} chunks (~{approx})",
    "whitelist.refreshWa": "Refresh WA",
    "whitelist.importExport": "Import .txt / .zip",
    "whitelist.syncAllRecent": "Sync Semua Terbaru ({count})",
    "whitelist.syncAll": "Sync All ({count})",
    "whitelist.tabAll": "Semua ({count})",
    "whitelist.tabWhitelisted": "Whitelist ({count})",
    "whitelist.tabGroups": "Grup ({count})",
    "whitelist.tabDms": "DM ({count})",
    "whitelist.autoWhitelistMembers": "Auto-whitelist anggota grup",
    "whitelist.searchPlaceholder": "Cari nama, label, nomor, JID…",
    "whitelist.colAllow": "Izinkan",
    "whitelist.colChatGroup": "Chat / Grup",
    "whitelist.colAiLabel": "Label AI",
    "whitelist.colStoredMessages": "Pesan Tersimpan",
    "whitelist.colRetention": "Retensi",
    "whitelist.colMedia": "Media",
    "whitelist.colActionsSync": "Aksi & Sync",
    "whitelist.loadingChats": "Memuat daftar chat…",
    "whitelist.emptyChatsBefore": "Tidak ada chat yang cocok. Klik ",
    "whitelist.emptyChatsStrong": "Refresh WA",
    "whitelist.emptyChatsAfter":
      " saat terhubung untuk mengambil daftar grup & kontak.",
    "whitelist.notAllowed": "Belum diizinkan",
    "whitelist.messagesCount": "{count} pesan",
    "whitelist.oldestPrefix": "Tertua: {time}",
    "whitelist.newestPrefix": " · Terbaru: {time}",
    "whitelist.activePrefix": "Aktif: {time}",
    "whitelist.noMessages": "Belum ada pesan",
    "whitelist.recentGapBadge": "Ada pesan terbaru belum ditarik",
    "whitelist.retentionGlobal": "Ikuti Global",
    "whitelist.retentionDays": "{days} Hari",
    "whitelist.retentionPermanent": "Permanen",
    "whitelist.mediaTooltip": "Simpan lampiran media secara lokal",
    "whitelist.cancelSyncTooltip": "Batalkan sync",
    "whitelist.syncRecent": "Sync Terbaru",
    "whitelist.syncOld": "Sync Old",
    "whitelist.menuWhitelistGroupMembers": "Whitelist Semua Anggota Grup",
    "whitelist.menuOpenInExplorer": "Buka di Chat Explorer",
    "whitelist.menuImportToChat": "Import Export WA ke Chat Ini",
    "whitelist.menuExportJsonRedacted": "Export JSON (Redacted)",
    "whitelist.menuExportMdRaw": "Export Markdown (Raw)",
    "whitelist.menuExportCsv": "Export CSV",
    "whitelist.menuPurgeAll": "Purge Semua Pesan",
    "whitelist.syncQueueTitle": "Sync Queue & Riwayat",
    "whitelist.syncQueueDesc":
      "Status penarikan pesan lama via WhatsApp On-Demand History Sync.",
    "whitelist.importDialogTitle": "Import WhatsApp Export (.txt / .zip)",
    "whitelist.importDialogDesc":
      "Fallback untuk arsip lama bertahun-tahun lalu yang sudah tidak dikirim WhatsApp ke linked device.",
    "whitelist.importTargetLabel": "Pilih Chat Target (atau ketik JID)",
    "whitelist.importSelectPlaceholder": "Pilih dari daftar chat…",
    "whitelist.importManualPlaceholder":
      "Atau ketik JID manual, mis: 628123456789@s.whatsapp.net",
    "whitelist.importChatLabel": "Label Chat",
    "whitelist.importChatLabelPlaceholder": "Nama chat untuk AI",
    "whitelist.importFileLabel": "File Export WhatsApp (.txt atau .zip)",
    "whitelist.importSubmitting": "Mengimport…",
    "whitelist.importSubmit": "Import & Masukkan Whitelist",
    "whitelist.loadError": "Gagal memuat direktori chat",
    "whitelist.groupAddedToast":
      "\"{label}\" + {count} anggota grup masuk whitelist",
    "whitelist.addedToast": "\"{label}\" aktif di whitelist",
    "whitelist.removedToast": "\"{label}\" dihapus dari whitelist",
    "whitelist.autoMembersOnToast": "Auto-whitelist anggota grup diaktifkan",
    "whitelist.autoMembersOffToast": "Auto-whitelist anggota grup dimatikan",
    "whitelist.groupMembersAddedToast":
      "{added} anggota baru dari \"{label}\" ditambahkan (total {total} anggota)",
    "whitelist.refreshDirToast": "{count} chat/grup diperbarui dari WhatsApp",
    "whitelist.syncChatToast": "Menarik old chat untuk \"{label}\"…",
    "whitelist.syncRecentStartedToast":
      "Sync pesan terbaru dimulai untuk {count} chat",
    "whitelist.syncAllStartedToast":
      "Sync All dimulai untuk {count} chat whitelisted",
    "whitelist.noGapInfoToast":
      "Tidak ada chat dengan jeda pesan terbaru (atau masih sedang berjalan).",
    "whitelist.alreadySyncedInfoToast":
      "Semua chat sudah tersinkron atau antrean sync sedang berjalan.",
    "whitelist.purgeConfirm":
      "Hapus permanen semua pesan yang tersimpan untuk \"{label}\" ({count} pesan)?",
    "whitelist.purgeSuccess": "Berhasil menghapus {count} pesan",
    "whitelist.importValidationError": "Pilih file .txt/.zip dan chat target",
    "whitelist.importSuccessToast":
      "Import selesai: {inserted} pesan baru ditambahkan ({skipped} duplikat dilewati)",

    // Chats
    "chats.title": "Chat Explorer & Search",
    "chats.subtitle":
      "Baca riwayat chat read-only, bandingkan AI View (ter-redaksi) vs Raw View, dan export arsip.",
    "chats.aiViewRedacted": "AI View (Redacted)",
    "chats.rawView": "Raw View",
    "chats.syncAllRecent": "Sync Semua Terbaru ({count})",
    "chats.syncAll": "Sync All",
    "chats.exportAll": "Export All",
    "chats.export": "Export",
    "chats.redactedLabel": "Redacted",
    "chats.rawLabel": "Raw",
    "chats.tabViewer": "Chat Viewer",
    "chats.tabSearch": "Pencarian Global (FTS5)",
    "chats.filterWhitelistedPlaceholder": "Filter chat whitelisted…",
    "chats.noWhitelistedChats": "Belum ada chat whitelisted.",
    "chats.groupBadge": "Grup",
    "chats.dmBadge": "DM",
    "chats.notLatestBadge": "Belum terbaru",
    "chats.messagesCount": "{count} pesan",
    "chats.typeAll": "Semua Tipe",
    "chats.typeText": "Teks",
    "chats.typeImage": "Gambar",
    "chats.typeVideo": "Video",
    "chats.typeDocument": "Dokumen",
    "chats.typeAudio": "Audio",
    "chats.typeLink": "Ada Link",
    "chats.statsBtn": "Statistik",
    "chats.syncRecent": "Sync Terbaru",
    "chats.syncOlder": "Sync Lama",
    "chats.gapBannerBefore": "Pesan terbaru s.d. ",
    "chats.gapBannerMid":
      " belum ditarik ke database lokal. Klik ",
    "chats.gapBannerStrong": "Sync Terbaru",
    "chats.gapBannerAfter": " untuk mengisi jeda tersebut.",
    "chats.loadOlderMessages": "Muat pesan lebih lama",
    "chats.loadingMessages": "Memuat pesan…",
    "chats.noMatchingMessages":
      "Belum ada pesan yang sesuai filter di rentang retensi aktif.",
    "chats.meSender": "Saya",
    "chats.redactedForAi": "Disensor untuk AI",
    "chats.containsRedactedData": "Berisi Data Sensitif",
    "chats.openMedia": "Buka",
    "chats.selectChatPrompt":
      "Pilih chat whitelisted di sebelah kiri untuk membaca pesan.",
    "chats.searchPlaceholder":
      "Cari kata kunci di seluruh chat whitelisted (FTS5)…",
    "chats.allChatsOption": "Semua Chat",
    "chats.searching": "Mencari…",
    "chats.searchBtn": "Cari",
    "chats.openChatBtn": "Buka Chat →",
    "chats.statsDialogTitle": "Statistik Chat: {chat}",
    "chats.statsDialogDesc":
      "Ringkasan aktivitas pesan dalam jendela retensi aktif.",
    "chats.calculatingStats": "Menghitung statistik…",
    "chats.totalMessages": "Total Pesan",
    "chats.oldestMessage": "Pesan Tertua",
    "chats.newestMessage": "Pesan Terbaru",
    "chats.dailyActivity30d": "Aktivitas Harian (30 Hari Terakhir)",
    "chats.topSenders": "Pengirim Paling Aktif",
    "chats.loadMsgsError": "Gagal memuat pesan",
    "chats.syncOlderToast": "Penarikan pesan lama dimulai di background",
    "chats.syncRecentStartedToast":
      "Sync pesan terbaru dimulai untuk {count} chat",
    "chats.syncAllStartedToast":
      "Sync All dimulai untuk {count} chat whitelisted",
    "chats.alreadySyncedInfoToast":
      "Semua chat sudah tersinkron atau antrean sync sedang berjalan.",

    // MCP & Tokens
    "mcp.title": "MCP & Scoped Tokens",
    "mcp.subtitle":
      "Buat token dengan scope chat tertentu, lalu tempel config MCP (stdio atau Streamable HTTP) ke klien AI Anda.",
    "mcp.createTokenBtn": "Buat Token Baru",
    "mcp.tokensCardTitle": "Daftar Bearer Token",
    "mcp.tokensCardDesc": "Hanya hash SHA-256 yang disimpan di SQLite.",
    "mcp.colName": "Nama",
    "mcp.colChatScope": "Scope Chat",
    "mcp.colMaxAge": "Max Age",
    "mcp.colCreated": "Dibuat",
    "mcp.colLastUsed": "Terakhir Dipakai",
    "mcp.colAction": "Aksi",
    "mcp.loadingTokens": "Memuat token…",
    "mcp.noTokensBefore": "Belum ada token. Klik ",
    "mcp.noTokensStrong": "Buat Token Baru",
    "mcp.noTokensAfter": " untuk mulai menghubungkan MCP.",
    "mcp.allChatsScope": "Semua Chat (*)",
    "mcp.daysUnit": "{days} hari",
    "mcp.neverUsed": "Belum pernah",
    "mcp.revokeBtn": "Cabut",
    "mcp.integrationTitle":
      "Integrasi Klien MCP (Antigravity / Claude Desktop / Cursor)",
    "mcp.integrationDescPrefix": "Mendukung ",
    "mcp.integrationDescMid": " maupun ",
    "mcp.httpTab": "Streamable HTTP (/mcp)",
    "mcp.stdioTab": "Stdio (reed mcp)",
    "mcp.catalogTitle": "Katalog MCP Tools (6 Read-Only Tools)",
    "mcp.toolListChats":
      "Daftar chat whitelisted beserta jumlah pesan & aktivitas terakhir.",
    "mcp.toolSearchMessages":
      "Full-text search (FTS5) dengan filter chat, pengirim, msg_type, dan tanggal.",
    "mcp.toolGetChatMessages":
      "Ambil pesan terbaru atau paginasi mundur dari satu chat.",
    "mcp.toolGetMessageContext":
      "Ambil N pesan sebelum dan sesudah sebuah message_id.",
    "mcp.toolGetChatStats":
      "Ringkasan statistik chat: total pesan, top pengirim, dan breakdown tipe.",
    "mcp.toolListSharedLinks":
      "Daftar URL/tautan yang pernah dibagikan di chat yang diizinkan.",
    "mcp.createDialogTitle": "Buat Bearer Token Baru",
    "mcp.createDialogDesc":
      "Token mentah hanya ditampilkan satu kali setelah dibuat.",
    "mcp.tokenNameLabel": "Nama Token",
    "mcp.tokenNamePlaceholder": "mis. antigravity-local atau claude-kerja",
    "mcp.maxAgeLabel": "Batas Umur Pesan (hari)",
    "mcp.allowedScopeLabel": "Scope Chat yang Diizinkan",
    "mcp.allWhitelistedOption": "Semua Chat Whitelisted (*)",
    "mcp.noWhitelistedHint": "Belum ada chat whitelisted.",
    "mcp.creating": "Membuat…",
    "mcp.generateToken": "Generate Token",
    "mcp.revealDialogTitle": "Token Berhasil Dibuat",
    "mcp.revealDialogDesc":
      "Salin token di bawah ini sekarang — token mentah tidak disimpan dan tidak akan ditampilkan lagi.",
    "mcp.copyRawToken": "Salin Token Mentah",
    "mcp.minOneChatError": "Pilih minimal 1 chat atau centang Semua Chat (*)",
    "mcp.revokeConfirm":
      "Cabut token \"{name}\"? Klien AI yang memakai token ini akan langsung mendapat 401.",
    "mcp.revokeSuccess": "Token \"{name}\" dicabut",

    // Privacy & Redaction
    "privacy.loadingSettings": "Memuat pengaturan…",
    "privacy.title": "Privacy & Redaction",
    "privacy.subtitle":
      "Atur retensi pesan, penyensoran data sensitif sebelum dikirim ke AI, dan penyimpanan media lokal.",
    "privacy.redactionCardTitle": "Aturan Redaksi AI",
    "privacy.redactionCardDesc":
      "Diterapkan otomatis saat AI membaca pesan via REST API atau MCP.",
    "privacy.redactCardLabel": "Sensor Nomor Kartu (13–19 digit)",
    "privacy.redactCardDesc": "Diganti menjadi [REDACTED-CARD]",
    "privacy.redactOtpLabel": "Sensor Kode OTP / Verifikasi",
    "privacy.redactOtpDesc": "Diganti menjadi [REDACTED-OTP]",
    "privacy.keywordsLabel": "Keyword Sensitif (nilai setelah keyword disensor)",
    "privacy.keywordsPlaceholder": "Tambah keyword, mis: token, secret, nik",
    "privacy.maxTextLenLabel": "Maksimal Panjang Teks per Pesan (karakter)",
    "privacy.retentionCardTitle": "Retensi, Media & Audit",
    "privacy.retentionCardDesc": "Pengaturan global penyimpanan SQLite lokal.",
    "privacy.globalRetentionLabel":
      "Retensi Global Pesan (hari, 0 = tanpa batas)",
    "privacy.globalRetentionHint":
      "Chat tertentu dapat meng-override nilai ini di halaman Whitelist.",
    "privacy.autoWhitelistLabel": "Otomatis Whitelist Anggota Grup",
    "privacy.autoWhitelistDesc":
      "Saat mencentang grup di Whitelist, seluruh anggota grup otomatis ikut di-whitelist.",
    "privacy.downloadMediaLabel": "Unduh Media Global (Gambar / Dokumen)",
    "privacy.downloadMediaDesc":
      "Jika mati, hanya metadata filename/mimetype yang disimpan.",
    "privacy.mediaMaxMbLabel": "Batas Ukuran File Media (MB)",
    "privacy.auditEnabledLabel": "Aktifkan Audit Log MCP & API",
    "privacy.auditEnabledDesc":
      "Mencatat endpoint & query tanpa isi pesan.",
    "privacy.auditRetentionLabel": "Retensi Audit Log (hari)",
    "privacy.saving": "Menyimpan…",
    "privacy.saveAndApply": "Simpan & Terapkan Live",
    "privacy.savedToast": "Pengaturan privasi & redaksi diperbarui secara live",
    "privacy.testerTitle": "Live Redaction Preview",
    "privacy.testerDesc":
      "Uji teks contoh untuk melihat persis apa yang diterima AI setelah aturan di atas diterapkan.",
    "privacy.rawInputLabel": "Teks Mentah (Raw Input)",
    "privacy.redactedOutputLabel": "Output untuk AI (Redacted)",
    "privacy.sensitiveMaskedBadge": "Data Sensitif Disensor",
    "privacy.defaultSampleText":
      "Halo, OTP kamu 482910. Password: rahasia123. Kartu 4532-1122-3344-5566. Link: https://app.test/?token=abc123xyz",
    "privacy.dangerZoneTitle": "Manajemen Akun & Reset Database",
    "privacy.dangerZoneDesc":
      "Gunakan opsi ini jika ingin mengganti nomor WhatsApp tertaut, memperbaiki sesi rusak, atau mengosongkan database lokal.",
    "privacy.resetSessionTitle": "1. Reset Sesi WA Saja",
    "privacy.resetSessionDesc":
      "Menghapus session.db dan memunculkan QR baru. Semua pesan, whitelist, dan token MCP tetap aman.",
    "privacy.resetSessionBtn": "Reset Sesi WA",
    "privacy.processing": "Memproses…",
    "privacy.switchAccountTitle": "2. Ganti Akun WhatsApp",
    "privacy.switchAccountDesc":
      "Menghapus sesi WA, pesan, direktori chat, media, dan whitelist. Token MCP & aturan redaksi tetap disimpan.",
    "privacy.switchAccountBtn": "Ganti Akun WA",
    "privacy.cleaning": "Membersihkan…",
    "privacy.factoryResetTitle": "3. Factory Reset Total",
    "privacy.factoryResetDesc":
      "Menghapus permanen sesi WA, semua pesan, whitelist, audit log, dan seluruh token MCP.",
    "privacy.factoryResetBtn": "Hapus Semua Data",
    "privacy.factoryDialogTitle": "Konfirmasi Factory Reset Total",
    "privacy.factoryDialogDesc":
      "Tindakan ini akan menghapus seluruh pesan, whitelist, media, token MCP, dan sesi WhatsApp secara permanen.",
    "privacy.typeResetBefore": "Ketik ",
    "privacy.typeResetAfter": " untuk melanjutkan",
    "privacy.deleting": "Menghapus…",
    "privacy.deleteAllPermanent": "Hapus Semua Permanen",
    "privacy.resetSessionConfirm":
      "Reset sesi WhatsApp (hapus session.db) dan scan QR ulang? Pesan, whitelist, & token MCP tetap tersimpan.",
    "privacy.resetSessionSuccess":
      "Sesi WhatsApp di-reset. Buka Dashboard untuk scan QR baru.",
    "privacy.switchAccountConfirm":
      "Ganti akun WhatsApp? Sesi WA, seluruh pesan tersimpan, direktori chat, dan whitelist akan dihapus. Token MCP & aturan redaksi tetap dipertahankan.",
    "privacy.switchAccountSuccess":
      "Data akun & pesan lama dibersihkan. Silakan scan QR akun WhatsApp baru di Dashboard.",
    "privacy.typeResetError": "Ketik RESET untuk konfirmasi",
    "privacy.factoryResetSuccess":
      "Factory reset selesai — semua database & sesi dikosongkan.",

    // Audit Log
    "audit.title": "Audit Log & Analytics",
    "audit.subtitle":
      "Jejak akses MCP & REST API. Isi pesan WhatsApp tidak pernah dicatat di audit log.",
    "audit.dailyVolumeTitle": "Volume Panggilan Harian (14 Hari)",
    "audit.noActivityData": "Belum ada data aktivitas.",
    "audit.topEndpointsTitle": "Top Tools / Endpoints",
    "audit.last24hTotal": "Total 24 jam terakhir: {count}",
    "audit.noRecords": "Belum ada catatan.",
    "audit.endpointFilterPlaceholder":
      "Filter endpoint / tool (mis. mcp:search_messages, /search)…",
    "audit.tokenFilterPlaceholder": "Filter nama token…",
    "audit.colTime": "Waktu",
    "audit.colToken": "Token",
    "audit.colEndpoint": "Endpoint / Tool",
    "audit.colParams": "Parameter",
    "audit.colResults": "Hasil",
    "audit.colStatus": "Status",
    "audit.emptyEntries": "Belum ada entri audit log yang cocok.",
    "audit.showingRange": "Menampilkan {start}–{end} dari {total}",
  },

  en: {
    // Common
    "common.refresh": "Refresh",
    "common.cancel": "Cancel",
    "common.close": "Close",
    "common.save": "Save",
    "common.copy": "Copy",
    "common.copied": "Copied to clipboard",
    "common.copyError": "Failed to copy to clipboard",
    "common.filter": "Filter",
    "common.loading": "Loading…",
    "common.previous": "Previous",
    "common.next": "Next",
    "common.open": "Open",
    "common.search": "Search",
    "common.delete": "Delete",
    "common.all": "All",

    // Navigation & Sidebar
    "nav.workspaceGroup": "Workspace",
    "nav.securityGroup": "Security & System",
    "nav.dashboard": "Dashboard",
    "nav.whitelist": "Whitelist & Sync",
    "nav.chats": "Chat Explorer",
    "nav.mcp": "MCP & Tokens",
    "nav.privacy": "Privacy & Redaction",
    "nav.audit": "Audit Log",
    "nav.subtitle": "Read-Only WA MCP",
    "nav.readOnlyTitle": "Mode: Strictly Read-Only",
    "nav.readOnlyDesc": "Loopback 127.0.0.1 only · No send/reply code",
    "nav.toggleTheme": "Toggle theme",
    "nav.switchLanguage": "Language / Bahasa",
    "nav.langIndonesian": "Bahasa Indonesia (ID)",
    "nav.langEnglish": "English (EN)",

    // Header & Status
    "header.waConnected": "WA Connected",
    "header.waQrPending": "Scan QR Needed",
    "header.waConnecting": "Connecting…",
    "header.waLoggedOut": "Logged Out",
    "header.waError": "WA Error",
    "header.waDisconnected": "Disconnected",
    "header.syncing": "Syncing ({count})",
    "header.pauseKillSwitch": "Pause Kill-Switch",
    "header.resumeService": "Resume Service",
    "header.pausedBanner":
      "Service is PAUSED — new message ingestion and all AI/MCP endpoints are disabled (HTTP 503).",
    "header.pausedToast": "Service paused (AI & ingestion stopped)",
    "header.resumedToast": "Service resumed",
    "header.pauseErrorToast": "Failed to toggle pause status",

    // WA states
    "waState.disconnected": "Disconnected",
    "waState.connecting": "Connecting",
    "waState.qr_pending": "QR Pending",
    "waState.connected": "Connected",
    "waState.logged_out": "Logged Out",
    "waState.error": "Error",

    // Sync job statuses
    "syncStatus.queued": "queued",
    "syncStatus.running": "running",
    "syncStatus.completed": "completed",
    "syncStatus.cancelled": "cancelled",
    "syncStatus.failed": "failed",

    // Dashboard
    "dashboard.title": "Dashboard",
    "dashboard.subtitle":
      "Monitor WhatsApp connection, local message index, and MCP activity in real time.",
    "dashboard.downloadAllOld": "Download All Old Chats",
    "dashboard.kpiWhitelisted": "Whitelisted Chats",
    "dashboard.kpiFromDiscovered": "of {count} discovered chats",
    "dashboard.kpiIndexedMessages": "Indexed Messages",
    "dashboard.kpiTotalStored": "Total stored: {count}",
    "dashboard.kpiMcpCalls24h": "MCP / API Calls (24h)",
    "dashboard.kpiTotalAuditLog": "Total audit entries: {count}",
    "dashboard.kpiActiveTokens": "Active Tokens",
    "dashboard.kpiManageTokens": "Manage tokens & config →",
    "dashboard.waCardTitle": "WhatsApp Connection (Linked Device)",
    "dashboard.waCardDesc": "Local session {path} · strictly read-only.",
    "dashboard.viewLogs": "View Logs",
    "dashboard.qrInstructions":
      "Open WhatsApp on your phone → Linked Devices → Link a Device",
    "dashboard.resetSessionQr": "Reset Session / New QR",
    "dashboard.linkedDeviceFallback": "WhatsApp Linked Device",
    "dashboard.connectedAgo": "Connected {time}",
    "dashboard.online": "Online",
    "dashboard.refreshGroupsContacts": "Refresh Groups & Contacts",
    "dashboard.chooseWhitelist": "Choose Whitelist →",
    "dashboard.switchAccountReset": "Switch Account / Reset",
    "dashboard.unlinkLogout": "Unlink / Logout",
    "dashboard.statusLabel": "Status: {state}",
    "dashboard.connectPrompt":
      "Click the button below to connect or generate a new QR Code.",
    "dashboard.connectShowQr": "Connect / Show QR",
    "dashboard.connecting": "Connecting…",
    "dashboard.resetWaSession": "Reset WA Session",
    "dashboard.switchNumberHint": "Want to switch numbers / wipe DB?",
    "dashboard.openResetMenu": "Open Reset Menu →",
    "dashboard.chartTitle": "MCP & API Query Activity (Last 14 Days)",
    "dashboard.chartDesc":
      "Records call counts & endpoints only — never stores message content.",
    "dashboard.chartEmpty": "No MCP / API calls in the last 14 days.",
    "dashboard.syncHistoryTitle": "Old Chat Sync History (On-Demand Backfill)",
    "dashboard.syncHistoryDesc":
      "Older message synchronization progress from your primary phone per whitelisted chat.",
    "dashboard.manageInWhitelist": "Manage in Whitelist →",
    "dashboard.syncHistoryEmptyBefore": "No sync jobs yet. Open ",
    "dashboard.syncHistoryEmptyLink": "Whitelist & Sync",
    "dashboard.syncHistoryEmptyAfter": " to pull older messages.",
    "dashboard.messagesAdded": "+{count} messages",
    "dashboard.chunkProgress": "Chunk {completed}/{requested}",
    "dashboard.oldestLabel": "Oldest: {date}",
    "dashboard.cancelJob": "Cancel",
    "dashboard.logsDialogTitle": "Service Diagnostic Logs (Live)",
    "dashboard.logsDialogDesc":
      "Showing the latest 120 log lines without any WhatsApp message content.",
    "dashboard.logsEmpty": "No log entries recorded yet.",
    "dashboard.loadError": "Failed to load overview",
    "dashboard.connectToast": "Connecting to WhatsApp…",
    "dashboard.logoutConfirm":
      "Unlink WhatsApp device? You will need to scan a QR code again later.",
    "dashboard.logoutSuccess": "WhatsApp device unlinked",
    "dashboard.refreshDirSuccess":
      "Directory refreshed ({count} chats discovered)",
    "dashboard.syncAllStarted": "Sync all started for {count} whitelisted chats",
    "dashboard.cancelRequested": "Cancellation requested",
    "dashboard.resetSessionConfirm":
      "Reset WhatsApp session (delete session.db) and generate a new QR? Messages & whitelist stay intact.",
    "dashboard.resetSessionSuccess":
      "WhatsApp session reset; waiting for a new QR…",

    // Whitelist
    "whitelist.title": "Whitelist & Old Chat Sync",
    "whitelist.subtitle":
      "Select contacts or groups AI is allowed to read. Changes take effect immediately without restart.",
    "whitelist.syncDepth": "Sync depth:",
    "whitelist.chunksOption": "{chunks} chunks (~{approx})",
    "whitelist.refreshWa": "Refresh WA",
    "whitelist.importExport": "Import .txt / .zip",
    "whitelist.syncAllRecent": "Sync All Recent ({count})",
    "whitelist.syncAll": "Sync All ({count})",
    "whitelist.tabAll": "All ({count})",
    "whitelist.tabWhitelisted": "Whitelisted ({count})",
    "whitelist.tabGroups": "Groups ({count})",
    "whitelist.tabDms": "DMs ({count})",
    "whitelist.autoWhitelistMembers": "Auto-whitelist group members",
    "whitelist.searchPlaceholder": "Search name, label, number, JID…",
    "whitelist.colAllow": "Allow",
    "whitelist.colChatGroup": "Chat / Group",
    "whitelist.colAiLabel": "AI Label",
    "whitelist.colStoredMessages": "Stored Messages",
    "whitelist.colRetention": "Retention",
    "whitelist.colMedia": "Media",
    "whitelist.colActionsSync": "Actions & Sync",
    "whitelist.loadingChats": "Loading chat list…",
    "whitelist.emptyChatsBefore": "No matching chats. Click ",
    "whitelist.emptyChatsStrong": "Refresh WA",
    "whitelist.emptyChatsAfter":
      " while connected to fetch your groups & contacts.",
    "whitelist.notAllowed": "Not allowed",
    "whitelist.messagesCount": "{count} messages",
    "whitelist.oldestPrefix": "Oldest: {time}",
    "whitelist.newestPrefix": " · Latest: {time}",
    "whitelist.activePrefix": "Active: {time}",
    "whitelist.noMessages": "No messages yet",
    "whitelist.recentGapBadge": "Recent messages not yet synced",
    "whitelist.retentionGlobal": "Follow Global",
    "whitelist.retentionDays": "{days} Days",
    "whitelist.retentionPermanent": "Permanent",
    "whitelist.mediaTooltip": "Save media attachments locally",
    "whitelist.cancelSyncTooltip": "Cancel sync",
    "whitelist.syncRecent": "Sync Recent",
    "whitelist.syncOld": "Sync Old",
    "whitelist.menuWhitelistGroupMembers": "Whitelist All Group Members",
    "whitelist.menuOpenInExplorer": "Open in Chat Explorer",
    "whitelist.menuImportToChat": "Import WA Export to This Chat",
    "whitelist.menuExportJsonRedacted": "Export JSON (Redacted)",
    "whitelist.menuExportMdRaw": "Export Markdown (Raw)",
    "whitelist.menuExportCsv": "Export CSV",
    "whitelist.menuPurgeAll": "Purge All Messages",
    "whitelist.syncQueueTitle": "Sync Queue & History",
    "whitelist.syncQueueDesc":
      "Status of older message retrieval via WhatsApp On-Demand History Sync.",
    "whitelist.importDialogTitle": "Import WhatsApp Export (.txt / .zip)",
    "whitelist.importDialogDesc":
      "Fallback for multi-year archives that WhatsApp no longer sends to linked devices.",
    "whitelist.importTargetLabel": "Select Target Chat (or type JID)",
    "whitelist.importSelectPlaceholder": "Choose from chat list…",
    "whitelist.importManualPlaceholder":
      "Or enter JID manually, e.g. 628123456789@s.whatsapp.net",
    "whitelist.importChatLabel": "Chat Label",
    "whitelist.importChatLabelPlaceholder": "Chat name for AI",
    "whitelist.importFileLabel": "WhatsApp Export File (.txt or .zip)",
    "whitelist.importSubmitting": "Importing…",
    "whitelist.importSubmit": "Import & Add to Whitelist",
    "whitelist.loadError": "Failed to load chat directory",
    "whitelist.groupAddedToast":
      "\"{label}\" + {count} group members added to whitelist",
    "whitelist.addedToast": "\"{label}\" enabled in whitelist",
    "whitelist.removedToast": "\"{label}\" removed from whitelist",
    "whitelist.autoMembersOnToast": "Auto-whitelist group members enabled",
    "whitelist.autoMembersOffToast": "Auto-whitelist group members disabled",
    "whitelist.groupMembersAddedToast":
      "{added} new members from \"{label}\" added ({total} total members)",
    "whitelist.refreshDirToast":
      "{count} chats/groups refreshed from WhatsApp",
    "whitelist.syncChatToast": "Pulling older messages for \"{label}\"…",
    "whitelist.syncRecentStartedToast":
      "Recent message sync started for {count} chats",
    "whitelist.syncAllStartedToast":
      "Sync All started for {count} whitelisted chats",
    "whitelist.noGapInfoToast":
      "No chats with missing recent messages (or sync is already running).",
    "whitelist.alreadySyncedInfoToast":
      "All chats are already synced or a sync queue is currently running.",
    "whitelist.purgeConfirm":
      "Permanently delete all stored messages for \"{label}\" ({count} messages)?",
    "whitelist.purgeSuccess": "Deleted {count} messages",
    "whitelist.importValidationError":
      "Select a .txt/.zip file and target chat",
    "whitelist.importSuccessToast":
      "Import complete: {inserted} new messages added ({skipped} duplicates skipped)",

    // Chats
    "chats.title": "Chat Explorer & Search",
    "chats.subtitle":
      "Browse read-only chat history, compare AI View (redacted) vs Raw View, and export archives.",
    "chats.aiViewRedacted": "AI View (Redacted)",
    "chats.rawView": "Raw View",
    "chats.syncAllRecent": "Sync All Recent ({count})",
    "chats.syncAll": "Sync All",
    "chats.exportAll": "Export All",
    "chats.export": "Export",
    "chats.redactedLabel": "Redacted",
    "chats.rawLabel": "Raw",
    "chats.tabViewer": "Chat Viewer",
    "chats.tabSearch": "Global Search (FTS5)",
    "chats.filterWhitelistedPlaceholder": "Filter whitelisted chats…",
    "chats.noWhitelistedChats": "No whitelisted chats yet.",
    "chats.groupBadge": "Group",
    "chats.dmBadge": "DM",
    "chats.notLatestBadge": "Behind",
    "chats.messagesCount": "{count} messages",
    "chats.typeAll": "All Types",
    "chats.typeText": "Text",
    "chats.typeImage": "Image",
    "chats.typeVideo": "Video",
    "chats.typeDocument": "Document",
    "chats.typeAudio": "Audio",
    "chats.typeLink": "Has Link",
    "chats.statsBtn": "Stats",
    "chats.syncRecent": "Sync Recent",
    "chats.syncOlder": "Sync Older",
    "chats.gapBannerBefore": "Recent messages up to ",
    "chats.gapBannerMid":
      " haven't been pulled into the local database yet. Click ",
    "chats.gapBannerStrong": "Sync Recent",
    "chats.gapBannerAfter": " to fill the gap.",
    "chats.loadOlderMessages": "Load older messages",
    "chats.loadingMessages": "Loading messages…",
    "chats.noMatchingMessages":
      "No messages match the current filter within the active retention window.",
    "chats.meSender": "Me",
    "chats.redactedForAi": "Redacted for AI",
    "chats.containsRedactedData": "Contains Sensitive Data",
    "chats.openMedia": "Open",
    "chats.selectChatPrompt":
      "Select a whitelisted chat on the left to read messages.",
    "chats.searchPlaceholder":
      "Search keywords across all whitelisted chats (FTS5)…",
    "chats.allChatsOption": "All Chats",
    "chats.searching": "Searching…",
    "chats.searchBtn": "Search",
    "chats.openChatBtn": "Open Chat →",
    "chats.statsDialogTitle": "Chat Stats: {chat}",
    "chats.statsDialogDesc":
      "Summary of message activity within the active retention window.",
    "chats.calculatingStats": "Calculating statistics…",
    "chats.totalMessages": "Total Messages",
    "chats.oldestMessage": "Oldest Message",
    "chats.newestMessage": "Newest Message",
    "chats.dailyActivity30d": "Daily Activity (Last 30 Days)",
    "chats.topSenders": "Most Active Senders",
    "chats.loadMsgsError": "Failed to load messages",
    "chats.syncOlderToast": "Older message sync started in background",
    "chats.syncRecentStartedToast":
      "Recent message sync started for {count} chats",
    "chats.syncAllStartedToast":
      "Sync All started for {count} whitelisted chats",
    "chats.alreadySyncedInfoToast":
      "All chats are already synced or a sync queue is currently running.",

    // MCP & Tokens
    "mcp.title": "MCP & Scoped Tokens",
    "mcp.subtitle":
      "Create tokens scoped to specific chats, then paste the MCP config (stdio or Streamable HTTP) into your AI client.",
    "mcp.createTokenBtn": "Create New Token",
    "mcp.tokensCardTitle": "Bearer Tokens",
    "mcp.tokensCardDesc": "Only SHA-256 hashes are stored in SQLite.",
    "mcp.colName": "Name",
    "mcp.colChatScope": "Chat Scope",
    "mcp.colMaxAge": "Max Age",
    "mcp.colCreated": "Created",
    "mcp.colLastUsed": "Last Used",
    "mcp.colAction": "Action",
    "mcp.loadingTokens": "Loading tokens…",
    "mcp.noTokensBefore": "No tokens yet. Click ",
    "mcp.noTokensStrong": "Create New Token",
    "mcp.noTokensAfter": " to start connecting MCP.",
    "mcp.allChatsScope": "All Chats (*)",
    "mcp.daysUnit": "{days} days",
    "mcp.neverUsed": "Never",
    "mcp.revokeBtn": "Revoke",
    "mcp.integrationTitle":
      "MCP Client Integration (Antigravity / Claude Desktop / Cursor)",
    "mcp.integrationDescPrefix": "Supports both ",
    "mcp.integrationDescMid": " and ",
    "mcp.httpTab": "Streamable HTTP (/mcp)",
    "mcp.stdioTab": "Stdio (reed mcp)",
    "mcp.catalogTitle": "MCP Tools Catalog (6 Read-Only Tools)",
    "mcp.toolListChats":
      "List whitelisted chats with message counts & recent activity.",
    "mcp.toolSearchMessages":
      "Full-text search (FTS5) filtered by chat, sender, msg_type, and dates.",
    "mcp.toolGetChatMessages":
      "Fetch latest messages or paginate backwards in a single chat.",
    "mcp.toolGetMessageContext":
      "Fetch N messages before and after a specific message_id.",
    "mcp.toolGetChatStats":
      "Chat statistics summary: total messages, top senders, and type breakdown.",
    "mcp.toolListSharedLinks":
      "List URLs/links shared across allowed chats.",
    "mcp.createDialogTitle": "Create New Bearer Token",
    "mcp.createDialogDesc":
      "The raw token is shown only once immediately after creation.",
    "mcp.tokenNameLabel": "Token Name",
    "mcp.tokenNamePlaceholder": "e.g. antigravity-local or claude-work",
    "mcp.maxAgeLabel": "Message Age Limit (days)",
    "mcp.allowedScopeLabel": "Allowed Chat Scope",
    "mcp.allWhitelistedOption": "All Whitelisted Chats (*)",
    "mcp.noWhitelistedHint": "No whitelisted chats yet.",
    "mcp.creating": "Creating…",
    "mcp.generateToken": "Generate Token",
    "mcp.revealDialogTitle": "Token Created",
    "mcp.revealDialogDesc":
      "Copy the token below now — raw tokens are not stored and will not be shown again.",
    "mcp.copyRawToken": "Copy Raw Token",
    "mcp.minOneChatError":
      "Select at least 1 chat or check All Whitelisted Chats (*)",
    "mcp.revokeConfirm":
      "Revoke token \"{name}\"? AI clients using this token will immediately receive 401.",
    "mcp.revokeSuccess": "Token \"{name}\" revoked",

    // Privacy & Redaction
    "privacy.loadingSettings": "Loading settings…",
    "privacy.title": "Privacy & Redaction",
    "privacy.subtitle":
      "Configure message retention, sensitive data redaction before AI sees it, and local media storage.",
    "privacy.redactionCardTitle": "AI Redaction Rules",
    "privacy.redactionCardDesc":
      "Applied automatically whenever AI reads messages via REST API or MCP.",
    "privacy.redactCardLabel": "Redact Card Numbers (13–19 digits)",
    "privacy.redactCardDesc": "Replaced with [REDACTED-CARD]",
    "privacy.redactOtpLabel": "Redact OTP / Verification Codes",
    "privacy.redactOtpDesc": "Replaced with [REDACTED-OTP]",
    "privacy.keywordsLabel":
      "Sensitive Keywords (values after keyword are redacted)",
    "privacy.keywordsPlaceholder": "Add keyword, e.g. token, secret, ssn",
    "privacy.maxTextLenLabel": "Max Text Length per Message (characters)",
    "privacy.retentionCardTitle": "Retention, Media & Audit",
    "privacy.retentionCardDesc": "Global local SQLite storage settings.",
    "privacy.globalRetentionLabel":
      "Global Message Retention (days, 0 = unlimited)",
    "privacy.globalRetentionHint":
      "Individual chats can override this on the Whitelist page.",
    "privacy.autoWhitelistLabel": "Auto-Whitelist Group Members",
    "privacy.autoWhitelistDesc":
      "When whitelisting a group, all of its members are automatically whitelisted too.",
    "privacy.downloadMediaLabel": "Global Media Download (Images / Documents)",
    "privacy.downloadMediaDesc":
      "If disabled, only filename/mimetype metadata is stored.",
    "privacy.mediaMaxMbLabel": "Max Media File Size (MB)",
    "privacy.auditEnabledLabel": "Enable MCP & API Audit Log",
    "privacy.auditEnabledDesc":
      "Logs endpoints & queries without message content.",
    "privacy.auditRetentionLabel": "Audit Log Retention (days)",
    "privacy.saving": "Saving…",
    "privacy.saveAndApply": "Save & Apply Live",
    "privacy.savedToast": "Privacy & redaction settings updated live",
    "privacy.testerTitle": "Live Redaction Preview",
    "privacy.testerDesc":
      "Test sample text to preview exactly what AI receives after the rules above are applied.",
    "privacy.rawInputLabel": "Raw Input Text",
    "privacy.redactedOutputLabel": "Output for AI (Redacted)",
    "privacy.sensitiveMaskedBadge": "Sensitive Data Masked",
    "privacy.defaultSampleText":
      "Hi, your OTP is 482910. Password: secret123. Card 4532-1122-3344-5566. Link: https://app.test/?token=abc123xyz",
    "privacy.dangerZoneTitle": "Account Management & Database Reset",
    "privacy.dangerZoneDesc":
      "Use these options to switch linked WhatsApp numbers, repair a broken session, or wipe the local database.",
    "privacy.resetSessionTitle": "1. Reset WA Session Only",
    "privacy.resetSessionDesc":
      "Deletes session.db and generates a new QR code. All messages, whitelist, and MCP tokens remain safe.",
    "privacy.resetSessionBtn": "Reset WA Session",
    "privacy.processing": "Processing…",
    "privacy.switchAccountTitle": "2. Switch WhatsApp Account",
    "privacy.switchAccountDesc":
      "Deletes WA session, messages, chat directory, media, and whitelist. MCP tokens & redaction rules are kept.",
    "privacy.switchAccountBtn": "Switch WA Account",
    "privacy.cleaning": "Cleaning…",
    "privacy.factoryResetTitle": "3. Full Factory Reset",
    "privacy.factoryResetDesc":
      "Permanently deletes WA session, all messages, whitelist, audit logs, and all MCP tokens.",
    "privacy.factoryResetBtn": "Delete All Data",
    "privacy.factoryDialogTitle": "Confirm Full Factory Reset",
    "privacy.factoryDialogDesc":
      "This will permanently delete all messages, whitelist, media, MCP tokens, and WhatsApp session.",
    "privacy.typeResetBefore": "Type ",
    "privacy.typeResetAfter": " to continue",
    "privacy.deleting": "Deleting…",
    "privacy.deleteAllPermanent": "Delete Everything Permanently",
    "privacy.resetSessionConfirm":
      "Reset WhatsApp session (delete session.db) and scan a new QR? Messages, whitelist, & MCP tokens remain saved.",
    "privacy.resetSessionSuccess":
      "WhatsApp session reset. Open Dashboard to scan a new QR.",
    "privacy.switchAccountConfirm":
      "Switch WhatsApp account? WA session, all stored messages, chat directory, and whitelist will be deleted. MCP tokens & redaction rules will be kept.",
    "privacy.switchAccountSuccess":
      "Old account data & messages cleared. Please scan the new WhatsApp QR on the Dashboard.",
    "privacy.typeResetError": "Type RESET to confirm",
    "privacy.factoryResetSuccess":
      "Factory reset complete — all databases & session cleared.",

    // Audit Log
    "audit.title": "Audit Log & Analytics",
    "audit.subtitle":
      "MCP & REST API access trail. WhatsApp message content is never recorded in audit logs.",
    "audit.dailyVolumeTitle": "Daily Call Volume (14 Days)",
    "audit.noActivityData": "No activity data yet.",
    "audit.topEndpointsTitle": "Top Tools / Endpoints",
    "audit.last24hTotal": "Last 24 hours total: {count}",
    "audit.noRecords": "No records yet.",
    "audit.endpointFilterPlaceholder":
      "Filter endpoint / tool (e.g. mcp:search_messages, /search)…",
    "audit.tokenFilterPlaceholder": "Filter token name…",
    "audit.colTime": "Time",
    "audit.colToken": "Token",
    "audit.colEndpoint": "Endpoint / Tool",
    "audit.colParams": "Params",
    "audit.colResults": "Results",
    "audit.colStatus": "Status",
    "audit.emptyEntries": "No matching audit log entries.",
    "audit.showingRange": "Showing {start}–{end} of {total}",
  },
} as const

export type TranslationKey = keyof typeof translations.id

export function translate(
  lang: Language,
  key: TranslationKey,
  vars?: Record<string, string | number>
): string {
  const dict = translations[lang] ?? translations.id
  let text: string = dict[key] ?? translations.id[key] ?? key
  if (vars) {
    for (const [k, v] of Object.entries(vars)) {
      text = text.replaceAll(`{${k}}`, String(v))
    }
  }
  return text
}

import React, { useEffect, useState } from "react"
import { Check, Copy, KeyRound, Plus, Terminal, Trash2, Webhook } from "lucide-react"
import { toast } from "sonner"
import { api, DirectoryEntry, TokenRecord } from "@/lib/api"
import { formatRelativeTime, formatUnixDate } from "@/lib/utils"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Checkbox } from "@/components/ui/checkbox"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"

const mcpTools = [
  { name: "list_chats", desc: "Daftar chat whitelisted beserta jumlah pesan & aktivitas terakhir." },
  { name: "search_messages", desc: "Full-text search (FTS5) dengan filter chat, pengirim, msg_type, dan tanggal." },
  { name: "get_chat_messages", desc: "Ambil pesan terbaru atau paginasi mundur dari satu chat." },
  { name: "get_message_context", desc: "Ambil N pesan sebelum dan sesudah sebuah message_id." },
  { name: "get_chat_stats", desc: "Ringkasan statistik chat: total pesan, top pengirim, dan breakdown tipe." },
  { name: "list_shared_links", desc: "Daftar URL/tautan yang pernah dibagikan di chat yang diizinkan." },
]

export function McpPage() {
  const [tokens, setTokens] = useState<TokenRecord[]>([])
  const [whitelisted, setWhitelisted] = useState<DirectoryEntry[]>([])
  const [loading, setLoading] = useState(true)

  // Create modal
  const [createOpen, setCreateOpen] = useState(false)
  const [newName, setNewName] = useState("")
  const [allChats, setAllChats] = useState(true)
  const [selectedChats, setSelectedChats] = useState<string[]>([])
  const [maxAgeDays, setMaxAgeDays] = useState("90")
  const [creating, setCreating] = useState(false)

  // Created raw token dialog
  const [revealedToken, setRevealedToken] = useState<string | null>(null)
  const [copiedKey, setCopiedKey] = useState<string | null>(null)

  const load = async () => {
    try {
      const [tokRes, dirRes] = await Promise.all([
        api.tokens(),
        api.directory({ whitelisted: "true" }),
      ])
      setTokens(tokRes.tokens)
      setWhitelisted(dirRes.entries)
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    load()
  }, [])

  const copyText = async (key: string, text: string) => {
    try {
      await navigator.clipboard.writeText(text)
      setCopiedKey(key)
      toast.success("Disalin ke clipboard")
      setTimeout(() => setCopiedKey(null), 2000)
    } catch {
      toast.error("Gagal menyalin ke clipboard")
    }
  }

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!newName.trim()) return
    const chats = allChats ? ["*"] : selectedChats
    if (chats.length === 0) {
      toast.error("Pilih minimal 1 chat atau centang Semua Chat (*)")
      return
    }
    setCreating(true)
    try {
      const res = await api.createToken({
        name: newName.trim(),
        chats,
        max_age_days: Number(maxAgeDays) || 90,
      })
      setRevealedToken(res.token)
      setCreateOpen(false)
      setNewName("")
      setSelectedChats([])
      setAllChats(true)
      await load()
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setCreating(false)
    }
  }

  const handleRevoke = async (name: string) => {
    if (!confirm(`Cabut token "${name}"? Klien AI yang memakai token ini akan langsung mendapat 401.`)) {
      return
    }
    try {
      await api.revokeToken(name)
      toast.success(`Token "${name}" dicabut`)
      load()
    } catch (err: any) {
      toast.error(err.message)
    }
  }

  const tokenPlaceholder = revealedToken || "<PASTE_YOUR_TOKEN_HERE>"
  const originUrl = window.location.origin

  const stdioConfigJSON = JSON.stringify(
    {
      mcpServers: {
        whatsapp: {
          command: "reed",
          args: ["mcp"],
          env: {
            REED_URL: originUrl,
            REED_TOKEN: tokenPlaceholder,
          },
        },
      },
    },
    null,
    2
  )

  const httpConfigJSON = JSON.stringify(
    {
      mcpServers: {
        whatsapp: {
          url: `${originUrl}/mcp`,
          headers: {
            Authorization: `Bearer ${tokenPlaceholder}`,
          },
        },
      },
    },
    null,
    2
  )

  return (
    <div className="space-y-6">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">MCP & Scoped Tokens</h1>
          <p className="text-sm text-muted-foreground">
            Buat token dengan scope chat tertentu, lalu tempel config MCP (stdio atau Streamable HTTP) ke klien AI Anda.
          </p>
        </div>
        <Button size="sm" onClick={() => setCreateOpen(true)}>
          <Plus className="h-4 w-4" /> Buat Token Baru
        </Button>
      </div>

      {/* Tokens Table */}
      <Card>
        <CardHeader>
          <CardTitle className="text-base flex items-center gap-2">
            <KeyRound className="h-4 w-4 text-primary" /> Daftar Bearer Token
          </CardTitle>
          <CardDescription>Hanya hash SHA-256 yang disimpan di SQLite.</CardDescription>
        </CardHeader>
        <CardContent className="p-0">
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead>
                <tr className="border-y bg-muted/40 text-left text-xs font-medium text-muted-foreground">
                  <th className="p-3">Nama</th>
                  <th className="p-3">Scope Chat</th>
                  <th className="p-3">Max Age</th>
                  <th className="p-3">Dibuat</th>
                  <th className="p-3">Terakhir Dipakai</th>
                  <th className="p-3 text-right">Aksi</th>
                </tr>
              </thead>
              <tbody className="divide-y">
                {loading ? (
                  <tr>
                    <td colSpan={6} className="p-6 text-center text-muted-foreground">
                      Memuat token…
                    </td>
                  </tr>
                ) : tokens.length === 0 ? (
                  <tr>
                    <td colSpan={6} className="p-6 text-center text-muted-foreground">
                      Belum ada token. Klik <strong>Buat Token Baru</strong> untuk mulai menghubungkan MCP.
                    </td>
                  </tr>
                ) : (
                  tokens.map((t) => (
                    <tr key={t.name}>
                      <td className="p-3 font-medium">{t.name}</td>
                      <td className="p-3">
                        <div className="flex flex-wrap gap-1">
                          {t.chats.map((c) => (
                            <Badge key={c} variant="secondary" className="text-xs">
                              {c === "*" ? "Semua Chat (*)" : c}
                            </Badge>
                          ))}
                        </div>
                      </td>
                      <td className="p-3 text-xs">{t.max_age_days} hari</td>
                      <td className="p-3 text-xs text-muted-foreground">
                        {formatUnixDate(t.created_at)}
                      </td>
                      <td className="p-3 text-xs text-muted-foreground">
                        {t.last_used_at ? formatRelativeTime(t.last_used_at) : "Belum pernah"}
                      </td>
                      <td className="p-3 text-right">
                        <Button
                          variant="ghost"
                          size="sm"
                          className="text-destructive hover:text-destructive"
                          onClick={() => handleRevoke(t.name)}
                        >
                          <Trash2 className="h-3.5 w-3.5" /> Cabut
                        </Button>
                      </td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          </div>
        </CardContent>
      </Card>

      {/* MCP Config Snippets */}
      <Card>
        <CardHeader>
          <CardTitle className="text-base">Integrasi Klien MCP (Antigravity / Claude Desktop / Cursor)</CardTitle>
          <CardDescription>
            Mendukung <code>stdio</code> (<code>reed mcp</code>) maupun{" "}
            <code>Streamable HTTP</code> (<code>{originUrl}/mcp</code>).
          </CardDescription>
        </CardHeader>
        <CardContent>
          <Tabs defaultValue="http">
            <TabsList>
              <TabsTrigger value="http" className="gap-1.5">
                <Webhook className="h-3.5 w-3.5" /> Streamable HTTP (/mcp)
              </TabsTrigger>
              <TabsTrigger value="stdio" className="gap-1.5">
                <Terminal className="h-3.5 w-3.5" /> Stdio (reed mcp)
              </TabsTrigger>
            </TabsList>

            <TabsContent value="http" className="mt-3">
              <div className="relative">
                <pre className="rounded-lg border bg-muted/50 p-4 text-xs overflow-x-auto font-mono">
                  {httpConfigJSON}
                </pre>
                <Button
                  size="sm"
                  variant="secondary"
                  className="absolute right-3 top-3 h-7 text-xs"
                  onClick={() => copyText("http", httpConfigJSON)}
                >
                  {copiedKey === "http" ? <Check className="h-3.5 w-3.5" /> : <Copy className="h-3.5 w-3.5" />}
                  Copy
                </Button>
              </div>
            </TabsContent>

            <TabsContent value="stdio" className="mt-3">
              <div className="relative">
                <pre className="rounded-lg border bg-muted/50 p-4 text-xs overflow-x-auto font-mono">
                  {stdioConfigJSON}
                </pre>
                <Button
                  size="sm"
                  variant="secondary"
                  className="absolute right-3 top-3 h-7 text-xs"
                  onClick={() => copyText("stdio", stdioConfigJSON)}
                >
                  {copiedKey === "stdio" ? <Check className="h-3.5 w-3.5" /> : <Copy className="h-3.5 w-3.5" />}
                  Copy
                </Button>
              </div>
            </TabsContent>
          </Tabs>
        </CardContent>
      </Card>

      {/* MCP Tools Catalog */}
      <Card>
        <CardHeader>
          <CardTitle className="text-base">Katalog MCP Tools (6 Read-Only Tools)</CardTitle>
        </CardHeader>
        <CardContent className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          {mcpTools.map((tool) => (
            <div key={tool.name} className="rounded-lg border p-3.5 space-y-1">
              <div className="font-mono text-xs font-semibold text-primary">{tool.name}</div>
              <p className="text-xs text-muted-foreground">{tool.desc}</p>
            </div>
          ))}
        </CardContent>
      </Card>

      {/* Create Token Dialog */}
      <Dialog open={createOpen} onOpenChange={setCreateOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Buat Bearer Token Baru</DialogTitle>
            <DialogDescription>
              Token mentah hanya ditampilkan satu kali setelah dibuat.
            </DialogDescription>
          </DialogHeader>
          <form onSubmit={handleCreate} className="space-y-4">
            <div className="space-y-1.5">
              <Label>Nama Token</Label>
              <Input
                placeholder="mis. antigravity-local atau claude-kerja"
                value={newName}
                onChange={(e) => setNewName(e.target.value)}
                required
              />
            </div>

            <div className="space-y-1.5">
              <Label>Batas Umur Pesan (hari)</Label>
              <Input
                type="number"
                min={1}
                value={maxAgeDays}
                onChange={(e) => setMaxAgeDays(e.target.value)}
              />
            </div>

            <div className="space-y-2">
              <Label>Scope Chat yang Diizinkan</Label>
              <label className="flex items-center gap-2 text-sm cursor-pointer">
                <Checkbox
                  checked={allChats}
                  onCheckedChange={(v) => setAllChats(Boolean(v))}
                />
                <span>Semua Chat Whitelisted (*)</span>
              </label>

              {!allChats && (
                <div className="max-h-40 overflow-y-auto rounded-md border p-2.5 space-y-2">
                  {whitelisted.length === 0 ? (
                    <div className="text-xs text-muted-foreground">Belum ada chat whitelisted.</div>
                  ) : (
                    whitelisted.map((c) => {
                      const lbl = c.label || c.jid
                      const checked = selectedChats.includes(lbl)
                      return (
                        <label key={c.jid} className="flex items-center gap-2 text-xs cursor-pointer">
                          <Checkbox
                            checked={checked}
                            onCheckedChange={(v) => {
                              setSelectedChats((prev) =>
                                v ? [...prev, lbl] : prev.filter((x) => x !== lbl)
                              )
                            }}
                          />
                          <span>{lbl}</span>
                        </label>
                      )
                    })
                  )}
                </div>
              )}
            </div>

            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setCreateOpen(false)}>
                Batal
              </Button>
              <Button type="submit" disabled={creating}>
                {creating ? "Membuat…" : "Generate Token"}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      {/* Reveal Token Dialog */}
      <Dialog open={revealedToken !== null} onOpenChange={(open) => !open && setRevealedToken(null)}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Token Berhasil Dibuat</DialogTitle>
            <DialogDescription>
              Salin token di bawah ini sekarang — token mentah tidak disimpan dan tidak akan ditampilkan lagi.
            </DialogDescription>
          </DialogHeader>
          <div className="rounded-md border bg-muted p-3 font-mono text-xs break-all">
            {revealedToken}
          </div>
          <DialogFooter>
            <Button onClick={() => revealedToken && copyText("raw", revealedToken)}>
              <Copy className="h-4 w-4" /> Salin Token Mentah
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}

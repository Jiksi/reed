import React, { useEffect, useState } from "react"
import { Check, Copy, KeyRound, Plus, Terminal, Trash2, Webhook } from "lucide-react"
import { toast } from "sonner"
import { api, DirectoryEntry, TokenRecord } from "@/lib/api"
import { TranslationKey } from "@/lib/i18n"
import { formatRelativeTime, formatUnixDate } from "@/lib/utils"
import { useLanguage } from "@/components/LanguageProvider"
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

const mcpTools: { name: string; descKey: TranslationKey }[] = [
  { name: "list_chats", descKey: "mcp.toolListChats" },
  { name: "search_messages", descKey: "mcp.toolSearchMessages" },
  { name: "get_chat_messages", descKey: "mcp.toolGetChatMessages" },
  { name: "get_message_context", descKey: "mcp.toolGetMessageContext" },
  { name: "get_chat_stats", descKey: "mcp.toolGetChatStats" },
  { name: "list_shared_links", descKey: "mcp.toolListSharedLinks" },
  { name: "get_message_media", descKey: "mcp.toolGetMessageMedia" },
]

export function McpPage() {
  const { language, t } = useLanguage()
  const [tokens, setTokens] = useState<TokenRecord[]>([])
  const [whitelisted, setWhitelisted] = useState<DirectoryEntry[]>([])
  const [loading, setLoading] = useState(true)

  const [createOpen, setCreateOpen] = useState(false)
  const [newName, setNewName] = useState("")
  const [allChats, setAllChats] = useState(true)
  const [selectedChats, setSelectedChats] = useState<string[]>([])
  const [maxAgeDays, setMaxAgeDays] = useState("90")
  const [creating, setCreating] = useState(false)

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
      toast.success(t("common.copied"))
      setTimeout(() => setCopiedKey(null), 2000)
    } catch {
      toast.error(t("common.copyError"))
    }
  }

  const handleCreate = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!newName.trim()) return
    const chats = allChats ? ["*"] : selectedChats
    if (chats.length === 0) {
      toast.error(t("mcp.minOneChatError"))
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
    if (!confirm(t("mcp.revokeConfirm", { name }))) {
      return
    }
    try {
      await api.revokeToken(name)
      toast.success(t("mcp.revokeSuccess", { name }))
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
          <h1 className="text-xl sm:text-2xl font-bold tracking-tight">{t("mcp.title")}</h1>
          <p className="text-sm text-muted-foreground">{t("mcp.subtitle")}</p>
        </div>
        <Button size="sm" className="w-full sm:w-auto" onClick={() => setCreateOpen(true)}>
          <Plus className="h-4 w-4" /> {t("mcp.createTokenBtn")}
        </Button>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-base flex items-center gap-2">
            <KeyRound className="h-4 w-4 text-primary" /> {t("mcp.tokensCardTitle")}
          </CardTitle>
          <CardDescription>{t("mcp.tokensCardDesc")}</CardDescription>
        </CardHeader>
        <CardContent className="p-0">
          <div className="md:hidden divide-y border-t">
            {loading ? (
              <div className="p-6 text-center text-sm text-muted-foreground">
                {t("mcp.loadingTokens")}
              </div>
            ) : tokens.length === 0 ? (
              <div className="p-6 text-center text-sm text-muted-foreground">
                {t("mcp.noTokensBefore")}
                <strong>{t("mcp.noTokensStrong")}</strong>
                {t("mcp.noTokensAfter")}
              </div>
            ) : (
              tokens.map((tok) => (
                <div key={tok.name} className="p-3.5 space-y-2.5">
                  <div className="flex items-center justify-between gap-2">
                    <span className="font-medium text-sm truncate">{tok.name}</span>
                    <Button
                      variant="ghost"
                      size="sm"
                      className="h-8 px-2 text-destructive hover:text-destructive shrink-0"
                      onClick={() => handleRevoke(tok.name)}
                    >
                      <Trash2 className="h-3.5 w-3.5" /> {t("mcp.revokeBtn")}
                    </Button>
                  </div>
                  <div className="flex flex-wrap gap-1">
                    {tok.chats.map((c) => (
                      <Badge key={c} variant="secondary" className="text-xs">
                        {c === "*" ? t("mcp.allChatsScope") : c}
                      </Badge>
                    ))}
                  </div>
                  <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground">
                    <span>
                      {t("mcp.colMaxAge")}: {t("mcp.daysUnit", { days: tok.max_age_days })}
                    </span>
                    <span>
                      {t("mcp.colCreated")}: {formatUnixDate(tok.created_at, language)}
                    </span>
                    <span>
                      {t("mcp.colLastUsed")}:{" "}
                      {tok.last_used_at
                        ? formatRelativeTime(tok.last_used_at, language)
                        : t("mcp.neverUsed")}
                    </span>
                  </div>
                </div>
              ))
            )}
          </div>

          <div className="hidden md:block overflow-x-auto">
            <table className="w-full text-sm">
              <thead>
                <tr className="border-y bg-muted/40 text-left text-xs font-medium text-muted-foreground">
                  <th className="p-3">{t("mcp.colName")}</th>
                  <th className="p-3">{t("mcp.colChatScope")}</th>
                  <th className="p-3">{t("mcp.colMaxAge")}</th>
                  <th className="p-3">{t("mcp.colCreated")}</th>
                  <th className="p-3">{t("mcp.colLastUsed")}</th>
                  <th className="p-3 text-right">{t("mcp.colAction")}</th>
                </tr>
              </thead>
              <tbody className="divide-y">
                {loading ? (
                  <tr>
                    <td colSpan={6} className="p-6 text-center text-muted-foreground">
                      {t("mcp.loadingTokens")}
                    </td>
                  </tr>
                ) : tokens.length === 0 ? (
                  <tr>
                    <td colSpan={6} className="p-6 text-center text-muted-foreground">
                      {t("mcp.noTokensBefore")}
                      <strong>{t("mcp.noTokensStrong")}</strong>
                      {t("mcp.noTokensAfter")}
                    </td>
                  </tr>
                ) : (
                  tokens.map((tok) => (
                    <tr key={tok.name}>
                      <td className="p-3 font-medium">{tok.name}</td>
                      <td className="p-3">
                        <div className="flex flex-wrap gap-1">
                          {tok.chats.map((c) => (
                            <Badge key={c} variant="secondary" className="text-xs">
                              {c === "*" ? t("mcp.allChatsScope") : c}
                            </Badge>
                          ))}
                        </div>
                      </td>
                      <td className="p-3 text-xs">
                        {t("mcp.daysUnit", { days: tok.max_age_days })}
                      </td>
                      <td className="p-3 text-xs text-muted-foreground">
                        {formatUnixDate(tok.created_at, language)}
                      </td>
                      <td className="p-3 text-xs text-muted-foreground">
                        {tok.last_used_at
                          ? formatRelativeTime(tok.last_used_at, language)
                          : t("mcp.neverUsed")}
                      </td>
                      <td className="p-3 text-right">
                        <Button
                          variant="ghost"
                          size="sm"
                          className="text-destructive hover:text-destructive"
                          onClick={() => handleRevoke(tok.name)}
                        >
                          <Trash2 className="h-3.5 w-3.5" /> {t("mcp.revokeBtn")}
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

      <Card>
        <CardHeader>
          <CardTitle className="text-base">{t("mcp.integrationTitle")}</CardTitle>
          <CardDescription>
            {t("mcp.integrationDescPrefix")}
            <code>stdio</code> (<code>reed mcp</code>){t("mcp.integrationDescMid")}
            <code>Streamable HTTP</code> (<code className="break-all">{originUrl}/mcp</code>).
          </CardDescription>
        </CardHeader>
        <CardContent>
          <Tabs defaultValue="http">
            <TabsList className="grid grid-cols-2 w-full sm:inline-flex sm:w-auto">
              <TabsTrigger value="http" className="gap-1.5">
                <Webhook className="h-3.5 w-3.5" /> {t("mcp.httpTab")}
              </TabsTrigger>
              <TabsTrigger value="stdio" className="gap-1.5">
                <Terminal className="h-3.5 w-3.5" /> {t("mcp.stdioTab")}
              </TabsTrigger>
            </TabsList>

            <TabsContent value="http" className="mt-3">
              <div className="relative">
                <pre className="rounded-lg border bg-muted/50 p-4 pt-12 sm:pt-4 sm:pr-24 text-xs overflow-x-auto font-mono">
                  {httpConfigJSON}
                </pre>
                <Button
                  size="sm"
                  variant="secondary"
                  className="absolute right-3 top-3 h-7 text-xs"
                  onClick={() => copyText("http", httpConfigJSON)}
                >
                  {copiedKey === "http" ? (
                    <Check className="h-3.5 w-3.5" />
                  ) : (
                    <Copy className="h-3.5 w-3.5" />
                  )}
                  {t("common.copy")}
                </Button>
              </div>
            </TabsContent>

            <TabsContent value="stdio" className="mt-3">
              <div className="relative">
                <pre className="rounded-lg border bg-muted/50 p-4 pt-12 sm:pt-4 sm:pr-24 text-xs overflow-x-auto font-mono">
                  {stdioConfigJSON}
                </pre>
                <Button
                  size="sm"
                  variant="secondary"
                  className="absolute right-3 top-3 h-7 text-xs"
                  onClick={() => copyText("stdio", stdioConfigJSON)}
                >
                  {copiedKey === "stdio" ? (
                    <Check className="h-3.5 w-3.5" />
                  ) : (
                    <Copy className="h-3.5 w-3.5" />
                  )}
                  {t("common.copy")}
                </Button>
              </div>
            </TabsContent>
          </Tabs>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle className="text-base">{t("mcp.catalogTitle")}</CardTitle>
        </CardHeader>
        <CardContent className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          {mcpTools.map((tool) => (
            <div key={tool.name} className="rounded-lg border p-3.5 space-y-1">
              <div className="font-mono text-xs font-semibold text-primary">{tool.name}</div>
              <p className="text-xs text-muted-foreground">{t(tool.descKey)}</p>
            </div>
          ))}
        </CardContent>
      </Card>

      <Dialog open={createOpen} onOpenChange={setCreateOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{t("mcp.createDialogTitle")}</DialogTitle>
            <DialogDescription>{t("mcp.createDialogDesc")}</DialogDescription>
          </DialogHeader>
          <form onSubmit={handleCreate} className="space-y-4">
            <div className="space-y-1.5">
              <Label>{t("mcp.tokenNameLabel")}</Label>
              <Input
                placeholder={t("mcp.tokenNamePlaceholder")}
                value={newName}
                onChange={(e) => setNewName(e.target.value)}
                required
              />
            </div>

            <div className="space-y-1.5">
              <Label>{t("mcp.maxAgeLabel")}</Label>
              <Input
                type="number"
                min={1}
                value={maxAgeDays}
                onChange={(e) => setMaxAgeDays(e.target.value)}
              />
            </div>

            <div className="space-y-2">
              <Label>{t("mcp.allowedScopeLabel")}</Label>
              <label className="flex items-center gap-2 text-sm cursor-pointer">
                <Checkbox
                  checked={allChats}
                  onCheckedChange={(v) => setAllChats(Boolean(v))}
                />
                <span>{t("mcp.allWhitelistedOption")}</span>
              </label>

              {!allChats && (
                <div className="max-h-40 overflow-y-auto rounded-md border p-2.5 space-y-2">
                  {whitelisted.length === 0 ? (
                    <div className="text-xs text-muted-foreground">
                      {t("mcp.noWhitelistedHint")}
                    </div>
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
                {t("common.cancel")}
              </Button>
              <Button type="submit" disabled={creating}>
                {creating ? t("mcp.creating") : t("mcp.generateToken")}
              </Button>
            </DialogFooter>
          </form>
        </DialogContent>
      </Dialog>

      <Dialog open={revealedToken !== null} onOpenChange={(open) => !open && setRevealedToken(null)}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{t("mcp.revealDialogTitle")}</DialogTitle>
            <DialogDescription>{t("mcp.revealDialogDesc")}</DialogDescription>
          </DialogHeader>
          <div className="rounded-md border bg-muted p-3 font-mono text-xs break-all">
            {revealedToken}
          </div>
          <DialogFooter>
            <Button onClick={() => revealedToken && copyText("raw", revealedToken)}>
              <Copy className="h-4 w-4" /> {t("mcp.copyRawToken")}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}

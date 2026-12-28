import React, { useEffect, useState } from "react"
import {
  Check,
  Copy,
  Folder,
  KeyRound,
  Pencil,
  Plus,
  Smartphone,
  Terminal,
  Trash2,
  Webhook,
} from "lucide-react"
import { toast } from "sonner"
import {
  api,
  type AccountWithStatus,
  type ChatGroup,
  type DirectoryEntry,
  type TokenRecord,
} from "@/lib/api"
import { getGroupColorStyle } from "@/lib/groups"
import type { TranslationKey } from "@/lib/i18n"
import { cn, formatRelativeTime, formatUnixDate } from "@/lib/utils"
import { useLanguage } from "@/components/LanguageProvider"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card"
import { Checkbox } from "@/components/ui/checkbox"
import { ConfirmDialog } from "@/components/ui/confirm-dialog"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog"
import { EmptyState } from "@/components/ui/empty-state"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { PageHeader } from "@/components/ui/page-header"
import { Skeleton } from "@/components/ui/skeleton"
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

type TranslateFn = (key: TranslationKey, vars?: Record<string, string | number>) => string

function TokenScopeBadges({ tok, t }: { tok: TokenRecord; t: TranslateFn }) {
  const isAll = tok.chats.includes("*")
  if (isAll) {
    return (
      <Badge variant="secondary" className="text-xs">
        {t("mcp.allChatsScope")}
      </Badge>
    )
  }

  const accountRefs = tok.account_refs ?? []
  const fallbackAccountIds = accountRefs.length === 0 ? tok.accounts ?? [] : []
  const groupRefs = tok.group_refs ?? []
  const fallbackGroupIds = groupRefs.length === 0 ? tok.groups ?? [] : []
  const hasAny =
    accountRefs.length > 0 ||
    fallbackAccountIds.length > 0 ||
    groupRefs.length > 0 ||
    fallbackGroupIds.length > 0 ||
    tok.chats.length > 0

  if (!hasAny) {
    return (
      <Badge variant="warning" className="text-xs">
        {t("mcp.emptyScopeBadge")}
      </Badge>
    )
  }

  return (
    <div className="flex flex-wrap gap-1">
      {accountRefs.map((a) => {
        const style = getGroupColorStyle(a.color)
        return (
          <span
            key={`acc:${a.id}`}
            className={cn(
              "inline-flex items-center gap-1 rounded-full border px-2 py-0.5 text-xs font-medium leading-none",
              style.pill
            )}
          >
            <Smartphone className="h-3 w-3 shrink-0" />
            <span>{a.name}</span>
          </span>
        )
      })}
      {fallbackAccountIds.map((aid) => (
        <Badge key={`aid:${aid}`} variant="outline" className="text-xs gap-1">
          <Smartphone className="h-3 w-3" />
          {aid}
        </Badge>
      ))}
      {groupRefs.map((g) => {
        const style = getGroupColorStyle(g.color)
        return (
          <span
            key={`grp:${g.id}`}
            className={cn(
              "inline-flex items-center gap-1 rounded-full border px-2 py-0.5 text-xs font-medium leading-none",
              style.pill
            )}
          >
            <Folder className="h-3 w-3 shrink-0" />
            <span>{g.name}</span>
          </span>
        )
      })}
      {fallbackGroupIds.map((gid) => (
        <Badge key={`gid:${gid}`} variant="outline" className="text-xs gap-1">
          <Folder className="h-3 w-3" />
          {gid}
        </Badge>
      ))}
      {tok.chats.map((c) => (
        <Badge key={`chat:${c}`} variant="secondary" className="text-xs">
          {c}
        </Badge>
      ))}
    </div>
  )
}

function TokenScopePicker({
  allChats,
  onAllChatsChange,
  accounts,
  selectedAccounts,
  onToggleAccount,
  groups,
  selectedGroups,
  onToggleGroup,
  whitelisted,
  selectedChats,
  onToggleChat,
  t,
}: {
  allChats: boolean
  onAllChatsChange: (v: boolean) => void
  accounts: AccountWithStatus[]
  selectedAccounts: string[]
  onToggleAccount: (accountId: string, checked: boolean) => void
  groups: ChatGroup[]
  selectedGroups: string[]
  onToggleGroup: (groupId: string, checked: boolean) => void
  whitelisted: DirectoryEntry[]
  selectedChats: string[]
  onToggleChat: (value: string, checked: boolean) => void
  t: TranslateFn
}) {
  const multiAccount = accounts.length > 1
  return (
    <div className="space-y-2.5">
      <Label>{t("mcp.allowedScopeLabel")}</Label>
      <label className="flex items-center gap-2 text-sm cursor-pointer">
        <Checkbox checked={allChats} onCheckedChange={(v) => onAllChatsChange(Boolean(v))} />
        <span>{t("mcp.allWhitelistedOption")}</span>
      </label>

      {!allChats && (
        <div className="space-y-3">
          {accounts.length > 0 && (
            <div className="space-y-1.5">
              <span className="text-xs font-medium text-foreground">
                {t("mcp.accountsScopeSection")}
              </span>
              <p className="text-[11px] text-muted-foreground">{t("mcp.accountsScopeHint")}</p>
              <div className="max-h-28 overflow-y-auto rounded-md border p-2.5 space-y-2">
                {accounts.map((acc) => {
                  const style = getGroupColorStyle(acc.color)
                  const checked = selectedAccounts.includes(acc.id)
                  return (
                    <label
                      key={acc.id}
                      className="flex items-center justify-between gap-2 text-xs cursor-pointer"
                    >
                      <span className="flex items-center gap-2 min-w-0">
                        <Checkbox
                          checked={checked}
                          onCheckedChange={(v) => onToggleAccount(acc.id, Boolean(v))}
                        />
                        <span className={cn("h-2 w-2 rounded-full shrink-0", style.dot)} />
                        <span className="truncate font-medium">{acc.name}</span>
                        {acc.phone && (
                          <span className="text-[11px] text-muted-foreground truncate">
                            +{acc.phone}
                          </span>
                        )}
                      </span>
                      <span className="text-[11px] text-muted-foreground shrink-0">
                        {t("whitelist.groupChatCount", { count: acc.chat_count })}
                      </span>
                    </label>
                  )
                })}
              </div>
            </div>
          )}

          <div className="space-y-1.5">
            <div className="flex items-center justify-between gap-2">
              <span className="text-xs font-medium text-foreground">
                {t("mcp.groupsScopeSection")}
              </span>
            </div>
            <p className="text-[11px] text-muted-foreground">{t("mcp.groupsScopeHint")}</p>
            <div className="max-h-32 overflow-y-auto rounded-md border p-2.5 space-y-2">
              {groups.length === 0 ? (
                <div className="text-xs text-muted-foreground">{t("mcp.noGroupsHint")}</div>
              ) : (
                groups.map((g) => {
                  const style = getGroupColorStyle(g.color)
                  const checked = selectedGroups.includes(g.id)
                  return (
                    <label
                      key={g.id}
                      className="flex items-center justify-between gap-2 text-xs cursor-pointer"
                    >
                      <span className="flex items-center gap-2 min-w-0">
                        <Checkbox
                          checked={checked}
                          onCheckedChange={(v) => onToggleGroup(g.id, Boolean(v))}
                        />
                        <span className={cn("h-2 w-2 rounded-full shrink-0", style.dot)} />
                        <span className="truncate font-medium">{g.name}</span>
                      </span>
                      <span className="text-[11px] text-muted-foreground shrink-0">
                        {t("whitelist.groupChatCount", { count: g.chat_count })}
                      </span>
                    </label>
                  )
                })
              )}
            </div>
          </div>

          <div className="space-y-1.5">
            <span className="text-xs font-medium text-foreground">
              {t("mcp.individualChatsSection")}
            </span>
            <div className="max-h-36 overflow-y-auto rounded-md border p-2.5 space-y-2">
              {whitelisted.length === 0 ? (
                <div className="text-xs text-muted-foreground">{t("mcp.noWhitelistedHint")}</div>
              ) : (
                whitelisted.map((c) => {
                  const accId = c.account_id || "default"
                  const lbl = c.label || c.jid
                  const qualified = `${accId}::${lbl}`
                  const qualifiedJID = `${accId}::${c.jid}`
                  const targetValue = multiAccount ? qualified : lbl
                  const checked =
                    selectedChats.includes(qualified) ||
                    selectedChats.includes(qualifiedJID) ||
                    (!multiAccount &&
                      (selectedChats.includes(lbl) || selectedChats.includes(c.jid)))
                  return (
                    <label
                      key={`${accId}::${c.jid}`}
                      className="flex items-center justify-between gap-2 text-xs cursor-pointer"
                    >
                      <span className="flex items-center gap-2 min-w-0">
                        <Checkbox
                          checked={checked}
                          onCheckedChange={(v) => onToggleChat(targetValue, Boolean(v))}
                        />
                        <span className="truncate">{lbl}</span>
                      </span>
                      {multiAccount && (c.account_name || c.account_id) && (
                        <span
                          className={cn(
                            "inline-flex items-center gap-1 rounded-full border px-1.5 py-0.5 text-[10px] font-medium leading-none shrink-0",
                            getGroupColorStyle(c.account_color).pill
                          )}
                        >
                          {c.account_name || c.account_id}
                        </span>
                      )}
                    </label>
                  )
                })
              )}
            </div>
          </div>
        </div>
      )}
    </div>
  )
}

export function McpPage() {
  const { language, t } = useLanguage()
  const [tokens, setTokens] = useState<TokenRecord[]>([])
  const [accounts, setAccounts] = useState<AccountWithStatus[]>([])
  const [groups, setGroups] = useState<ChatGroup[]>([])
  const [whitelisted, setWhitelisted] = useState<DirectoryEntry[]>([])
  const [loading, setLoading] = useState(true)

  const [createOpen, setCreateOpen] = useState(false)
  const [newName, setNewName] = useState("")
  const [allChats, setAllChats] = useState(true)
  const [selectedAccounts, setSelectedAccounts] = useState<string[]>([])
  const [selectedGroups, setSelectedGroups] = useState<string[]>([])
  const [selectedChats, setSelectedChats] = useState<string[]>([])
  const [maxAgeDays, setMaxAgeDays] = useState("90")
  const [creating, setCreating] = useState(false)

  const [editTarget, setEditTarget] = useState<TokenRecord | null>(null)
  const [editAllChats, setEditAllChats] = useState(true)
  const [editSelectedAccounts, setEditSelectedAccounts] = useState<string[]>([])
  const [editSelectedGroups, setEditSelectedGroups] = useState<string[]>([])
  const [editSelectedChats, setEditSelectedChats] = useState<string[]>([])
  const [editMaxAgeDays, setEditMaxAgeDays] = useState("90")
  const [savingEdit, setSavingEdit] = useState(false)

  const [revealedToken, setRevealedToken] = useState<string | null>(null)
  const [copiedKey, setCopiedKey] = useState<string | null>(null)
  const [revokeTarget, setRevokeTarget] = useState<string | null>(null)
  const [revoking, setRevoking] = useState(false)

  const load = async () => {
    try {
      const [tokRes, dirRes, grpRes, accRes] = await Promise.all([
        api.tokens(),
        api.directory({ whitelisted: "true" }),
        api.groups().catch(() => ({ count: 0, groups: [] })),
        api.accounts().catch(() => ({ count: 0, accounts: [] })),
      ])
      setTokens(tokRes.tokens)
      setWhitelisted(dirRes.entries)
      setGroups(grpRes.groups)
      setAccounts(accRes.accounts)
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
    const grpIds = allChats ? [] : selectedGroups
    const accIds = allChats ? [] : selectedAccounts
    if (chats.length === 0 && grpIds.length === 0 && accIds.length === 0) {
      toast.error(t("mcp.minOneChatError"))
      return
    }
    setCreating(true)
    try {
      const res = await api.createToken({
        name: newName.trim(),
        chats,
        groups: grpIds,
        accounts: accIds,
        max_age_days: Number(maxAgeDays) || 90,
      })
      setRevealedToken(res.token)
      setCreateOpen(false)
      setNewName("")
      setSelectedChats([])
      setSelectedGroups([])
      setSelectedAccounts([])
      setAllChats(true)
      await load()
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setCreating(false)
    }
  }

  const openEditDialog = (tok: TokenRecord) => {
    const isAll = tok.chats.includes("*")
    setEditTarget(tok)
    setEditAllChats(isAll)
    setEditSelectedChats(isAll ? [] : tok.chats)
    setEditSelectedGroups(isAll ? [] : tok.groups ?? [])
    setEditSelectedAccounts(isAll ? [] : tok.accounts ?? [])
    setEditMaxAgeDays(String(tok.max_age_days || 90))
  }

  const handleSaveEdit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!editTarget) return
    const chats = editAllChats ? ["*"] : editSelectedChats
    const grpIds = editAllChats ? [] : editSelectedGroups
    const accIds = editAllChats ? [] : editSelectedAccounts
    if (chats.length === 0 && grpIds.length === 0 && accIds.length === 0) {
      toast.error(t("mcp.minOneChatError"))
      return
    }
    setSavingEdit(true)
    try {
      await api.updateToken(editTarget.name, {
        chats,
        groups: grpIds,
        accounts: accIds,
        max_age_days: Math.max(1, Number(editMaxAgeDays) || 90),
      })
      toast.success(t("mcp.updatedToast", { name: editTarget.name }))
      setEditTarget(null)
      await load()
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setSavingEdit(false)
    }
  }

  const handleRevoke = (name: string) => {
    setRevokeTarget(name)
  }

  const confirmRevoke = async () => {
    if (!revokeTarget) return
    setRevoking(true)
    try {
      await api.revokeToken(revokeTarget)
      toast.success(t("mcp.revokeSuccess", { name: revokeTarget }))
      setRevokeTarget(null)
      await load()
    } catch (err: any) {
      toast.error(err.message)
    } finally {
      setRevoking(false)
    }
  }

  const tokenPlaceholder = revealedToken || "<PASTE_YOUR_TOKEN_HERE>"
  const originUrl =
    typeof window !== "undefined" ? window.location.origin : "http://127.0.0.1:8787"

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
      <PageHeader
        title={t("mcp.title")}
        description={t("mcp.subtitle")}
        actions={
          <Button size="sm" className="w-full sm:w-auto" onClick={() => setCreateOpen(true)}>
            <Plus className="h-3.5 w-3.5" /> {t("mcp.createTokenBtn")}
          </Button>
        }
      />

      <Card className="overflow-hidden">
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <KeyRound className="h-4 w-4 text-primary" /> {t("mcp.tokensCardTitle")}
          </CardTitle>
          <CardDescription>{t("mcp.tokensCardDesc")}</CardDescription>
        </CardHeader>
        <CardContent className="p-0">
          <div className="md:hidden divide-y divide-border-subtle border-t border-border">
            {loading ? (
              <div className="divide-y divide-border-subtle" aria-label={t("mcp.loadingTokens")}>
                {[0, 1, 2].map((i) => (
                  <div key={i} className="p-4 space-y-2.5">
                    <div className="flex items-center justify-between gap-2">
                      <Skeleton className="h-4 w-32" />
                      <div className="flex gap-1.5">
                        <Skeleton className="h-7 w-14" />
                        <Skeleton className="h-7 w-16" />
                      </div>
                    </div>
                    <div className="flex gap-1.5">
                      <Skeleton className="h-5 w-24 rounded-full" />
                      <Skeleton className="h-5 w-20 rounded-md" />
                    </div>
                    <Skeleton className="h-3.5 w-56 max-w-full" />
                  </div>
                ))}
              </div>
            ) : tokens.length === 0 ? (
              <EmptyState
                icon={KeyRound}
                description={
                  <>
                    {t("mcp.noTokensBefore")}
                    <strong className="font-semibold text-foreground">{t("mcp.noTokensStrong")}</strong>
                    {t("mcp.noTokensAfter")}
                  </>
                }
                action={
                  <Button size="sm" onClick={() => setCreateOpen(true)}>
                    <Plus className="h-3.5 w-3.5" /> {t("mcp.createTokenBtn")}
                  </Button>
                }
              />
            ) : (
              tokens.map((tok) => (
                <div key={tok.name} className="p-4 space-y-2.5">
                  <div className="flex items-center justify-between gap-2">
                    <span className="font-medium text-sm truncate">{tok.name}</span>
                    <div className="flex items-center gap-1 shrink-0">
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={() => openEditDialog(tok)}
                      >
                        <Pencil className="h-3.5 w-3.5" /> {t("mcp.editBtn")}
                      </Button>
                      <Button
                        variant="ghost"
                        size="sm"
                        className="text-destructive hover:text-destructive"
                        onClick={() => handleRevoke(tok.name)}
                      >
                        <Trash2 className="h-3.5 w-3.5" /> {t("mcp.revokeBtn")}
                      </Button>
                    </div>
                  </div>
                  <TokenScopeBadges tok={tok} t={t} />
                  <div className="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground tabular-nums">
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
                <tr className="border-y border-border bg-surface-subtle text-left text-xs font-medium text-muted-foreground">
                  <th className="px-4 py-3 first:pl-5">{t("mcp.colName")}</th>
                  <th className="px-4 py-3">{t("mcp.colChatScope")}</th>
                  <th className="px-4 py-3">{t("mcp.colMaxAge")}</th>
                  <th className="px-4 py-3">{t("mcp.colCreated")}</th>
                  <th className="px-4 py-3">{t("mcp.colLastUsed")}</th>
                  <th className="px-4 py-3 last:pr-5 text-right">{t("mcp.colAction")}</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-border-subtle">
                {loading ? (
                  [0, 1, 2].map((i) => (
                    <tr key={i}>
                      <td className="px-4 py-3 first:pl-5"><Skeleton className="h-4 w-28" /></td>
                      <td className="px-4 py-3"><Skeleton className="h-5 w-36 rounded-full" /></td>
                      <td className="px-4 py-3"><Skeleton className="h-4 w-16" /></td>
                      <td className="px-4 py-3"><Skeleton className="h-4 w-28" /></td>
                      <td className="px-4 py-3"><Skeleton className="h-4 w-20" /></td>
                      <td className="px-4 py-3 last:pr-5 text-right">
                        <div className="inline-flex gap-1.5">
                          <Skeleton className="h-8 w-14" />
                          <Skeleton className="h-8 w-16" />
                        </div>
                      </td>
                    </tr>
                  ))
                ) : tokens.length === 0 ? (
                  <tr>
                    <td colSpan={6} className="p-4">
                      <EmptyState
                        icon={KeyRound}
                        description={
                          <>
                            {t("mcp.noTokensBefore")}
                            <strong className="font-semibold text-foreground">{t("mcp.noTokensStrong")}</strong>
                            {t("mcp.noTokensAfter")}
                          </>
                        }
                        action={
                          <Button size="sm" onClick={() => setCreateOpen(true)}>
                            <Plus className="h-3.5 w-3.5" /> {t("mcp.createTokenBtn")}
                          </Button>
                        }
                      />
                    </td>
                  </tr>
                ) : (
                  tokens.map((tok) => (
                    <tr key={tok.name} className="hover:bg-surface-subtle/50 transition-colors">
                      <td className="px-4 py-3 first:pl-5 font-medium">{tok.name}</td>
                      <td className="px-4 py-3">
                        <TokenScopeBadges tok={tok} t={t} />
                      </td>
                      <td className="px-4 py-3 text-xs tabular-nums">
                        {t("mcp.daysUnit", { days: tok.max_age_days })}
                      </td>
                      <td className="px-4 py-3 text-xs text-muted-foreground tabular-nums">
                        {formatUnixDate(tok.created_at, language)}
                      </td>
                      <td className="px-4 py-3 text-xs text-muted-foreground">
                        {tok.last_used_at
                          ? formatRelativeTime(tok.last_used_at, language)
                          : t("mcp.neverUsed")}
                      </td>
                      <td className="px-4 py-3 last:pr-5 text-right">
                        <div className="inline-flex items-center justify-end gap-1">
                          <Button
                            variant="ghost"
                            size="sm"
                            onClick={() => openEditDialog(tok)}
                          >
                            <Pencil className="h-3.5 w-3.5" /> {t("mcp.editBtn")}
                          </Button>
                          <Button
                            variant="ghost"
                            size="sm"
                            className="text-destructive hover:text-destructive"
                            onClick={() => handleRevoke(tok.name)}
                          >
                            <Trash2 className="h-3.5 w-3.5" /> {t("mcp.revokeBtn")}
                          </Button>
                        </div>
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
          <CardTitle>{t("mcp.integrationTitle")}</CardTitle>
          <CardDescription>
            {t("mcp.integrationDescPrefix")}
            <code className="rounded-sm bg-surface-subtle px-1 py-0.5 text-xs text-foreground">stdio</code> (
            <code className="rounded-sm bg-surface-subtle px-1 py-0.5 text-xs text-foreground">reed mcp</code>)
            {t("mcp.integrationDescMid")}
            <code className="rounded-sm bg-surface-subtle px-1 py-0.5 text-xs text-foreground">Streamable HTTP</code> (
            <code className="rounded-sm bg-surface-subtle px-1 py-0.5 text-xs text-foreground break-all">{originUrl}/mcp</code>).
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
                <pre className="rounded-xl border border-border bg-surface-code p-4 pt-12 sm:pt-4 sm:pr-24 text-xs leading-relaxed text-surface-code-foreground overflow-x-auto font-mono">
                  {httpConfigJSON}
                </pre>
                <Button
                  size="sm"
                  variant="secondary"
                  className="absolute right-3 top-3"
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
                <pre className="rounded-xl border border-border bg-surface-code p-4 pt-12 sm:pt-4 sm:pr-24 text-xs leading-relaxed text-surface-code-foreground overflow-x-auto font-mono">
                  {stdioConfigJSON}
                </pre>
                <Button
                  size="sm"
                  variant="secondary"
                  className="absolute right-3 top-3"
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
          <CardTitle>{t("mcp.catalogTitle")}</CardTitle>
        </CardHeader>
        <CardContent className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
          {mcpTools.map((tool) => (
            <div key={tool.name} className="rounded-lg border border-border bg-surface-subtle/50 p-4 space-y-1.5">
              <div className="font-mono text-xs font-semibold text-primary">{tool.name}</div>
              <p className="text-xs leading-relaxed text-muted-foreground">{t(tool.descKey)}</p>
            </div>
          ))}
        </CardContent>
      </Card>

      <Dialog open={createOpen} onOpenChange={setCreateOpen}>
        <DialogContent className="sm:max-w-lg">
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

            <TokenScopePicker
              allChats={allChats}
              onAllChatsChange={setAllChats}
              accounts={accounts}
              selectedAccounts={selectedAccounts}
              onToggleAccount={(aid, checked) =>
                setSelectedAccounts((prev) =>
                  checked ? [...prev, aid] : prev.filter((x) => x !== aid)
                )
              }
              groups={groups}
              selectedGroups={selectedGroups}
              onToggleGroup={(gid, checked) =>
                setSelectedGroups((prev) =>
                  checked ? [...prev, gid] : prev.filter((x) => x !== gid)
                )
              }
              whitelisted={whitelisted}
              selectedChats={selectedChats}
              onToggleChat={(lbl, checked) =>
                setSelectedChats((prev) =>
                  checked ? [...prev, lbl] : prev.filter((x) => x !== lbl)
                )
              }
              t={t}
            />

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

      <Dialog open={editTarget !== null} onOpenChange={(open) => !open && setEditTarget(null)}>
        <DialogContent className="sm:max-w-lg">
          <DialogHeader>
            <DialogTitle>
              {t("mcp.editDialogTitle", { name: editTarget?.name ?? "" })}
            </DialogTitle>
            <DialogDescription>{t("mcp.editDialogDesc")}</DialogDescription>
          </DialogHeader>
          <form onSubmit={handleSaveEdit} className="space-y-4">
            <div className="space-y-1.5">
              <Label>{t("mcp.maxAgeLabel")}</Label>
              <Input
                type="number"
                min={1}
                value={editMaxAgeDays}
                onChange={(e) => setEditMaxAgeDays(e.target.value)}
                required
              />
            </div>

            <TokenScopePicker
              allChats={editAllChats}
              onAllChatsChange={setEditAllChats}
              accounts={accounts}
              selectedAccounts={editSelectedAccounts}
              onToggleAccount={(aid, checked) =>
                setEditSelectedAccounts((prev) =>
                  checked ? [...prev, aid] : prev.filter((x) => x !== aid)
                )
              }
              groups={groups}
              selectedGroups={editSelectedGroups}
              onToggleGroup={(gid, checked) =>
                setEditSelectedGroups((prev) =>
                  checked ? [...prev, gid] : prev.filter((x) => x !== gid)
                )
              }
              whitelisted={whitelisted}
              selectedChats={editSelectedChats}
              onToggleChat={(lbl, checked) =>
                setEditSelectedChats((prev) =>
                  checked ? [...prev, lbl] : prev.filter((x) => x !== lbl)
                )
              }
              t={t}
            />

            <DialogFooter>
              <Button type="button" variant="outline" onClick={() => setEditTarget(null)}>
                {t("common.cancel")}
              </Button>
              <Button type="submit" disabled={savingEdit}>
                {savingEdit ? t("mcp.saving") : t("mcp.saveChanges")}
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

      <ConfirmDialog
        open={revokeTarget !== null}
        onOpenChange={(open) => {
          if (!open && !revoking) setRevokeTarget(null)
        }}
        title={t("mcp.revokeBtn")}
        description={t("mcp.revokeConfirm", { name: revokeTarget ?? "" })}
        confirmLabel={t("mcp.revokeBtn")}
        cancelLabel={t("common.cancel")}
        destructive
        busy={revoking}
        onConfirm={confirmRevoke}
      />
    </div>
  )
}

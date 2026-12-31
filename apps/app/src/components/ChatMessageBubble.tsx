import React, { memo } from "react"
import {
  Calendar,
  Contact,
  ExternalLink,
  FileText,
  Forward,
  Image as ImageIcon,
  ListChecks,
  MapPin,
  Mic,
  Pencil,
  Phone,
  Pin,
  ShieldAlert,
  ShoppingBag,
  Smile,
  UserPlus,
  Video,
} from "lucide-react"
import type { AdminMessage, MessageReaction } from "@/lib/api"
import type { Language, TranslationKey } from "@/lib/i18n"
import { cn, formatBytes, formatUnixDate } from "@/lib/utils"
import { Badge } from "@/components/ui/badge"

type TranslateFn = (key: TranslationKey, vars?: Record<string, string | number>) => string

export interface ChatMessageBubbleProps {
  message: AdminMessage
  replyTarget?: AdminMessage
  aiView: boolean
  isGroup: boolean
  isFirstInGroup: boolean
  highlighted?: boolean
  language: Language
  t: TranslateFn
  onOpenImage?: (message: AdminMessage) => void
}

export function buildMessageMediaUrl(m: AdminMessage): string {
  return `/api/admin/media/${encodeURIComponent(m.chat_jid)}/${encodeURIComponent(m.id)}${
    m.account_id ? `?account=${encodeURIComponent(m.account_id)}` : ""
  }`
}

const SENDER_COLOR_CLASSES = [
  "text-emerald-700 dark:text-[#8CF5BE]",
  "text-sky-700 dark:text-sky-300",
  "text-amber-700 dark:text-amber-300",
  "text-violet-700 dark:text-violet-300",
  "text-rose-700 dark:text-rose-300",
  "text-cyan-700 dark:text-cyan-300",
  "text-orange-700 dark:text-orange-300",
  "text-pink-700 dark:text-pink-300",
]

function getSenderColorClass(sender: string): string {
  let hash = 0
  for (let i = 0; i < sender.length; i++) {
    hash = (hash * 31 + sender.charCodeAt(i)) | 0
  }
  return SENDER_COLOR_CLASSES[Math.abs(hash) % SENDER_COLOR_CLASSES.length]
}

function formatTimeHM(ts: number, lang: "id" | "en") {
  return new Date(ts * 1000).toLocaleTimeString(lang === "en" ? "en-US" : "id-ID", {
    hour: "2-digit",
    minute: "2-digit",
  })
}

function groupReactions(reactions?: MessageReaction[]) {
  if (!reactions || reactions.length === 0) return []
  const map = new Map<string, string[]>()
  for (const r of reactions) {
    if (!r.emoji) continue
    const list = map.get(r.emoji) ?? []
    list.push(r.sender || r.sender_jid || "")
    map.set(r.emoji, list)
  }
  return Array.from(map.entries()).map(([emoji, senders]) => ({
    emoji,
    count: senders.length,
    senders: senders.filter(Boolean).join(", "),
  }))
}

function renderTypeIcon(type: string, className = "h-3.5 w-3.5 shrink-0") {
  switch (type) {
    case "image":
      return <ImageIcon className={className} />
    case "video":
      return <Video className={className} />
    case "audio":
      return <Mic className={className} />
    case "sticker":
      return <Smile className={className} />
    case "location":
      return <MapPin className={className} />
    case "contact":
      return <Contact className={className} />
    case "poll":
      return <ListChecks className={className} />
    case "event":
      return <Calendar className={className} />
    case "call":
      return <Phone className={className} />
    case "pin":
      return <Pin className={className} />
    case "invite":
      return <UserPlus className={className} />
    case "product":
    case "order":
      return <ShoppingBag className={className} />
    default:
      return <FileText className={className} />
  }
}

export function formatMsgTypeLabel(type: string, t: TranslateFn) {
  switch (type) {
    case "text":
      return t("chats.typeText")
    case "image":
      return t("chats.typeImage")
    case "video":
      return t("chats.typeVideo")
    case "document":
      return t("chats.typeDocument")
    case "audio":
      return t("chats.typeAudio")
    case "sticker":
      return t("chats.typeSticker")
    case "location":
      return t("chats.typeLocation")
    case "contact":
      return t("chats.typeContact")
    case "poll":
      return t("chats.typePoll")
    case "event":
      return t("chats.typeEvent")
    case "call":
      return t("chats.typeCall")
    case "pin":
      return t("chats.typePin")
    case "invite":
      return t("chats.typeInvite")
    case "product":
      return t("chats.typeProduct")
    case "order":
      return t("chats.typeOrder")
    case "other":
      return t("chats.typeOther")
    case "link":
      return t("chats.typeLink")
    default:
      return type
  }
}

const TOKEN_RE =
  /(\[REDACTED-(?:CARD|OTP|SENSITIVE)\]|https?:\/\/(?:(?!\[REDACTED-(?:CARD|OTP|SENSITIVE)\])[^\s<>"'\)\]])+|(?<![A-Za-z0-9_.])@[A-Za-z0-9_.\-\u00C0-\u024F]{2,32})/g

function renderFormattedText(text: string): React.ReactNode {
  const parts = text.split(TOKEN_RE)
  if (parts.length === 1) return text
  return parts.map((part, i) => {
    if (!part) return null
    if (
      part === "[REDACTED-CARD]" ||
      part === "[REDACTED-OTP]" ||
      part === "[REDACTED-SENSITIVE]"
    ) {
      return (
        <span
          key={i}
          className="mx-0.5 inline-flex items-center rounded-sm border border-warning-border bg-warning-subtle px-1 py-0.5 font-mono text-[11px] font-medium text-warning-foreground"
        >
          {part}
        </span>
      )
    }
    if (part.startsWith("http://") || part.startsWith("https://")) {
      const m = part.match(/[.,;:!?)]+$/)
      const trailing = m ? m[0] : ""
      const href = trailing ? part.slice(0, -trailing.length) : part
      if (href.length > 8) {
        return (
          <React.Fragment key={i}>
            <a
              href={href}
              target="_blank"
              rel="noreferrer"
              className="text-primary underline decoration-primary/70 underline-offset-2 hover:opacity-80 break-all"
            >
              {href}
            </a>
            {trailing}
          </React.Fragment>
        )
      }
      return <React.Fragment key={i}>{part}</React.Fragment>
    }
    if (part.startsWith("@")) {
      return (
        <span key={i} className="font-medium text-primary">
          {part}
        </span>
      )
    }
    return <React.Fragment key={i}>{part}</React.Fragment>
  })
}

export const ChatMessageBubble = memo(function ChatMessageBubble({
  message: m,
  replyTarget,
  aiView,
  isGroup,
  isFirstInGroup,
  highlighted = false,
  language,
  t,
  onOpenImage,
}: ChatMessageBubbleProps) {
  const displayText = aiView ? m.redacted_text : m.text
  const groupedReactions = groupReactions(m.reactions)
  const inlineTimestamp = Boolean(displayText)
  const isForwarded = Boolean(m.forwarded || (m.forwarding_score && m.forwarding_score > 0))
  const isForwardedManyTimes = Boolean(m.forwarding_score && m.forwarding_score >= 5)

  const mediaUrl = buildMessageMediaUrl(m)
  const showSenderHeader = isGroup && !m.from_me && isFirstInGroup
  const showTopBadges = Boolean(m.pinned || m.is_redacted)

  const replyPreviewText = replyTarget
    ? (aiView ? replyTarget.redacted_text : replyTarget.text) ||
      (replyTarget.media_filename
        ? `${formatMsgTypeLabel(replyTarget.type, t)} · ${replyTarget.media_filename}`
        : formatMsgTypeLabel(replyTarget.type, t))
    : ""

  const timestampMeta = (
    <span
      title={formatUnixDate(m.ts, language)}
      className="inline-flex items-center gap-1 text-[10px] leading-none text-muted-foreground/85 tabular-nums select-none whitespace-nowrap"
    >
      {m.edited && (
        <span
          title={
            m.edited_at
              ? `${t("chats.editedBadge")} · ${formatUnixDate(m.edited_at, language)}`
              : t("chats.editedBadge")
          }
          className="inline-flex items-center gap-0.5 italic"
        >
          <Pencil className="h-2.5 w-2.5" />
          {t("chats.editedBadge")}
        </span>
      )}
      <span>{formatTimeHM(m.ts, language)}</span>
    </span>
  )

  return (
    <div
      data-message-id={m.id}
      className={cn(
        "flex w-full rounded-2xl transition-colors duration-500",
        m.from_me ? "justify-end" : "justify-start",
        isFirstInGroup ? "pt-2.5" : "pt-0.5",
        groupedReactions.length > 0 && "pb-2.5",
        highlighted && "bg-primary/10 dark:bg-primary/15 px-1.5 -mx-1.5 pb-1.5"
      )}
    >
      <div
        className={cn(
          "flex flex-col max-w-[86%] sm:max-w-[74%] lg:max-w-[66%]",
          m.from_me ? "items-end" : "items-start"
        )}
      >
        <div
          className={cn(
            "relative w-fit min-w-[88px] max-w-full rounded-2xl px-3 py-1.5 text-[13.5px] shadow-[0_1px_2px_rgba(0,0,0,0.06)] transition-[box-shadow,border-color] duration-500",
            m.from_me
              ? "rounded-tr-[4px] bg-[hsl(var(--chat-outgoing))] border border-[hsl(var(--chat-outgoing-border))] text-foreground"
              : "rounded-tl-[4px] bg-card border border-border/70 text-card-foreground",
            highlighted &&
              "ring-2 ring-primary ring-offset-2 ring-offset-[hsl(var(--chat-canvas))] shadow-md"
          )}
        >
          {(showSenderHeader || showTopBadges || isForwarded) && (
            <div className="flex flex-wrap items-center justify-between gap-x-2 gap-y-1 mb-1 text-xs">
              {showSenderHeader && (
                <span className={cn("font-semibold truncate max-w-[240px]", getSenderColorClass(m.sender))}>
                  {m.sender}
                </span>
              )}

              {(isForwarded || showTopBadges) && (
                <div className={cn("flex flex-wrap items-center gap-1", showSenderHeader && "ml-auto")}>
                  {isForwarded && (
                    <span className="inline-flex items-center gap-1 text-[11px] italic text-muted-foreground select-none mr-0.5">
                      <Forward className="h-3 w-3 shrink-0" />
                      <span>
                        {isForwardedManyTimes
                          ? t("chats.forwardedManyTimesBadge")
                          : t("chats.forwardedBadge")}
                      </span>
                    </span>
                  )}
                  {m.pinned && (
                    <Badge variant="secondary" className="text-[10px] py-0 px-1.5 gap-0.5">
                      <Pin className="h-2.5 w-2.5" />
                      {t("chats.pinnedBadge")}
                    </Badge>
                  )}
                  {m.is_redacted && (
                    <Badge variant="warning" className="text-[10px] py-0 px-1.5 gap-0.5">
                      <ShieldAlert className="h-2.5 w-2.5" />
                      {aiView ? t("chats.redactedForAi") : t("chats.containsRedactedData")}
                    </Badge>
                  )}
                </div>
              )}
            </div>
          )}

          {m.reply_to_id && (
            <div className="mb-1.5 max-w-full rounded-lg border-l-[3px] border-primary/70 bg-black/[0.045] dark:bg-white/[0.06] px-2.5 py-1.5 text-xs">
              {replyTarget ? (
                <>
                  <div className="font-semibold text-primary truncate">
                    {replyTarget.from_me ? t("chats.meSender") : replyTarget.sender}
                  </div>
                  <div className="line-clamp-2 text-[11.5px] text-muted-foreground break-words">
                    {replyPreviewText}
                  </div>
                </>
              ) : (
                <div className="text-[11.5px] italic text-muted-foreground">
                  {t("chats.replyToEarlier")}
                </div>
              )}
            </div>
          )}

          {m.has_media && m.type === "image" && (
            <div className="my-1 space-y-1">
              <button
                type="button"
                onClick={() => onOpenImage?.(m)}
                className="block max-w-full rounded-xl overflow-hidden border border-border/50 bg-black/5 focus:outline-none focus:ring-2 focus:ring-primary/50"
              >
                <img
                  src={mediaUrl}
                  alt={m.media_filename || "image"}
                  className="max-h-64 max-w-full object-contain"
                  loading="lazy"
                />
              </button>
              <div className="flex flex-wrap items-center justify-between gap-2 text-[11px] text-muted-foreground">
                <span className="truncate max-w-[200px]">
                  {m.media_filename || formatMsgTypeLabel(m.type, t)}
                  {m.media_size ? ` · ${formatBytes(m.media_size)}` : ""}
                </span>
                <div className="flex items-center gap-1.5">
                  {m.media_storage && (
                    <Badge variant="outline" className="text-[10px] px-1.5 py-0">
                      {m.media_storage === "crate" ? t("chats.storageCrate") : t("chats.storageLocal")}
                    </Badge>
                  )}
                  <a
                    href={mediaUrl}
                    target="_blank"
                    rel="noreferrer"
                    className="inline-flex items-center gap-0.5 font-medium text-primary hover:underline"
                  >
                    {t("chats.openMedia")} <ExternalLink className="h-3 w-3" />
                  </a>
                </div>
              </div>
            </div>
          )}

          {m.has_media && m.type === "video" && (
            <div className="my-1 space-y-1">
              <video
                src={mediaUrl}
                controls
                preload="metadata"
                className="max-h-64 w-full max-w-sm rounded-xl border border-border/50 bg-black"
              />
              <div className="flex flex-wrap items-center justify-between gap-2 text-[11px] text-muted-foreground">
                <span className="truncate max-w-[200px]">
                  {m.media_filename || formatMsgTypeLabel(m.type, t)}
                  {m.media_size ? ` · ${formatBytes(m.media_size)}` : ""}
                </span>
                <div className="flex items-center gap-1.5">
                  {m.media_storage && (
                    <Badge variant="outline" className="text-[10px] px-1.5 py-0">
                      {m.media_storage === "crate" ? t("chats.storageCrate") : t("chats.storageLocal")}
                    </Badge>
                  )}
                  <a
                    href={mediaUrl}
                    target="_blank"
                    rel="noreferrer"
                    className="inline-flex items-center gap-0.5 font-medium text-primary hover:underline"
                  >
                    {t("chats.openMedia")} <ExternalLink className="h-3 w-3" />
                  </a>
                </div>
              </div>
            </div>
          )}

          {m.has_media && m.type === "audio" && (
            <div className="my-1 rounded-xl border border-border/60 bg-background/60 dark:bg-black/20 p-2 space-y-1.5">
              <div className="flex items-center gap-2 text-xs text-muted-foreground">
                <span className="flex size-7 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary">
                  <Mic className="h-3.5 w-3.5" />
                </span>
                <span className="truncate font-medium text-foreground">
                  {m.media_filename || formatMsgTypeLabel(m.type, t)}
                </span>
                {m.media_size ? <span className="shrink-0 text-[11px]">({formatBytes(m.media_size)})</span> : null}
                <div className="ml-auto flex items-center gap-1.5 shrink-0">
                  {m.media_storage && (
                    <Badge variant="outline" className="text-[10px] px-1.5 py-0">
                      {m.media_storage === "crate" ? t("chats.storageCrate") : t("chats.storageLocal")}
                    </Badge>
                  )}
                  <a
                    href={mediaUrl}
                    target="_blank"
                    rel="noreferrer"
                    className="inline-flex items-center gap-0.5 text-[11px] font-medium text-primary hover:underline"
                  >
                    {t("chats.openMedia")} <ExternalLink className="h-3 w-3" />
                  </a>
                </div>
              </div>
              <audio src={mediaUrl} controls preload="metadata" className="w-64 max-w-full h-8" />
            </div>
          )}

          {m.type !== "text" &&
            !(m.has_media && (m.type === "image" || m.type === "video" || m.type === "audio")) && (
              <div className="my-1 flex items-center gap-2.5 rounded-xl border border-border/60 bg-background/60 dark:bg-black/20 px-2.5 py-2 text-xs">
                <span className="flex size-8 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary">
                  {renderTypeIcon(m.type, "h-4 w-4")}
                </span>
                <div className="min-w-0 flex-1">
                  <div className="font-medium text-foreground truncate">
                    {m.media_filename || formatMsgTypeLabel(m.type, t)}
                  </div>
                  <div className="flex flex-wrap items-center gap-1.5 text-[11px] text-muted-foreground">
                    <span className="uppercase">{formatMsgTypeLabel(m.type, t)}</span>
                    {m.media_size ? <span>· {formatBytes(m.media_size)}</span> : null}
                  </div>
                </div>
                {m.has_media && (
                  <div className="flex items-center gap-1.5 shrink-0">
                    {m.media_storage && (
                      <Badge variant="outline" className="text-[10px] px-1.5 py-0">
                        {m.media_storage === "crate"
                          ? t("chats.storageCrate")
                          : t("chats.storageLocal")}
                      </Badge>
                    )}
                    <a
                      href={mediaUrl}
                      target="_blank"
                      rel="noreferrer"
                      className="inline-flex items-center gap-0.5 font-medium text-primary hover:underline"
                    >
                      {t("chats.openMedia")} <ExternalLink className="h-3 w-3" />
                    </a>
                  </div>
                )}
              </div>
            )}

          {displayText && (
            <div className="whitespace-pre-wrap [overflow-wrap:anywhere] leading-[1.42]">
              {renderFormattedText(displayText)}
              {inlineTimestamp && (
                <>
                  <span className="float-right ml-3 mt-1.5 inline-flex items-center">
                    {timestampMeta}
                  </span>
                  <span className="block clear-both h-0" aria-hidden="true" />
                </>
              )}
            </div>
          )}

          {!inlineTimestamp && (
            <div className="mt-1 flex justify-end">{timestampMeta}</div>
          )}
        </div>

        {groupedReactions.length > 0 && (
          <div
            className={cn(
              "relative z-10 -mt-2 flex flex-wrap gap-1",
              m.from_me ? "mr-2 justify-end" : "ml-2 justify-start"
            )}
          >
            {groupedReactions.map((gr) => (
              <span
                key={gr.emoji}
                title={gr.senders}
                className="inline-flex items-center gap-1 rounded-full border border-border/80 bg-card px-1.5 py-0.5 text-[11px] shadow-sm"
              >
                <span>{gr.emoji}</span>
                {gr.count > 1 && (
                  <span className="text-[10px] font-medium text-muted-foreground">{gr.count}</span>
                )}
              </span>
            ))}
          </div>
        )}
      </div>
    </div>
  )
})

export interface ChatImageAlbumBubbleProps {
  messages: AdminMessage[]
  aiView: boolean
  isGroup: boolean
  isFirstInGroup: boolean
  highlighted?: boolean
  language: Language
  t: TranslateFn
  onOpenGallery: (messages: AdminMessage[], initialIndex: number) => void
}

export const ChatImageAlbumBubble = memo(function ChatImageAlbumBubble({
  messages,
  aiView,
  isGroup,
  isFirstInGroup,
  highlighted = false,
  language,
  t,
  onOpenGallery,
}: ChatImageAlbumBubbleProps) {
  const first = messages[0]
  const last = messages[messages.length - 1]
  const showSenderHeader = isGroup && !first.from_me && isFirstInGroup
  const anyRedacted = messages.some((m) => m.is_redacted)
  const anyPinned = messages.some((m) => m.pinned)
  const anyForwarded = messages.some((m) => m.forwarded || (m.forwarding_score && m.forwarding_score > 0))
  const anyForwardedMany = messages.some((m) => m.forwarding_score && m.forwarding_score >= 5)
  const showTopBadges = anyPinned || anyRedacted

  const previewItems = messages.slice(0, 4)
  const extraCount = Math.max(0, messages.length - 4)
  const captionMsg = messages.find((m) => Boolean(aiView ? m.redacted_text : m.text))
  const captionText = captionMsg ? (aiView ? captionMsg.redacted_text : captionMsg.text) : ""

  return (
    <div
      data-message-id={first.id}
      className={cn(
        "flex w-full rounded-2xl transition-colors duration-500",
        first.from_me ? "justify-end" : "justify-start",
        isFirstInGroup ? "pt-2.5" : "pt-0.5",
        highlighted && "bg-primary/10 dark:bg-primary/15 px-1.5 -mx-1.5 pb-1.5"
      )}
    >
      <div
        className={cn(
          "flex flex-col max-w-[86%] sm:max-w-[74%] lg:max-w-[66%]",
          first.from_me ? "items-end" : "items-start"
        )}
      >
        <div
          className={cn(
            "relative w-fit min-w-[220px] max-w-[320px] sm:max-w-[360px] rounded-2xl px-2.5 py-2 text-[13.5px] shadow-[0_1px_2px_rgba(0,0,0,0.06)] transition-[box-shadow,border-color] duration-500",
            first.from_me
              ? "rounded-tr-[4px] bg-[hsl(var(--chat-outgoing))] border border-[hsl(var(--chat-outgoing-border))] text-foreground"
              : "rounded-tl-[4px] bg-card border border-border/70 text-card-foreground",
            highlighted &&
              "ring-2 ring-primary ring-offset-2 ring-offset-[hsl(var(--chat-canvas))] shadow-md"
          )}
        >
          {(showSenderHeader || showTopBadges || anyForwarded) && (
            <div className="flex flex-wrap items-center justify-between gap-x-2 gap-y-1 mb-1.5 px-0.5 text-xs">
              {showSenderHeader && (
                <span className={cn("font-semibold truncate max-w-[240px]", getSenderColorClass(first.sender))}>
                  {first.sender}
                </span>
              )}
              {(anyForwarded || showTopBadges) && (
                <div className={cn("flex flex-wrap items-center gap-1", showSenderHeader && "ml-auto")}>
                  {anyForwarded && (
                    <span className="inline-flex items-center gap-1 text-[11px] italic text-muted-foreground select-none mr-0.5">
                      <Forward className="h-3 w-3 shrink-0" />
                      <span>
                        {anyForwardedMany
                          ? t("chats.forwardedManyTimesBadge")
                          : t("chats.forwardedBadge")}
                      </span>
                    </span>
                  )}
                  {anyPinned && (
                    <Badge variant="secondary" className="text-[10px] py-0 px-1.5 gap-0.5">
                      <Pin className="h-2.5 w-2.5" />
                      {t("chats.pinnedBadge")}
                    </Badge>
                  )}
                  {anyRedacted && (
                    <Badge variant="warning" className="text-[10px] py-0 px-1.5 gap-0.5">
                      <ShieldAlert className="h-2.5 w-2.5" />
                      {aiView ? t("chats.redactedForAi") : t("chats.containsRedactedData")}
                    </Badge>
                  )}
                </div>
              )}
            </div>
          )}

          <div
            className={cn(
              "grid gap-1 overflow-hidden rounded-xl",
              previewItems.length === 2 ? "grid-cols-2" : "grid-cols-2"
            )}
          >
            {previewItems.map((imgMsg, idx) => {
              const isFourthWithExtra = idx === 3 && extraCount > 0
              const url = buildMessageMediaUrl(imgMsg)
              return (
                <button
                  key={imgMsg.id}
                  type="button"
                  onClick={() => onOpenGallery(messages, idx)}
                  className={cn(
                    "relative overflow-hidden bg-black/10 focus:outline-none focus:ring-2 focus:ring-primary/50",
                    previewItems.length === 3 && idx === 0 && "row-span-2 h-full",
                    previewItems.length === 2 ? "aspect-square" : previewItems.length === 3 && idx === 0 ? "min-h-[160px]" : "aspect-square"
                  )}
                >
                  <img
                    src={url}
                    alt={imgMsg.media_filename || `image-${idx + 1}`}
                    className="h-full w-full object-cover transition-transform duration-150 hover:scale-[1.03]"
                    loading="lazy"
                  />
                  {isFourthWithExtra && (
                    <div className="absolute inset-0 flex items-center justify-center bg-black/55 text-lg font-semibold text-white">
                      +{extraCount}
                    </div>
                  )}
                </button>
              )
            })}
          </div>

          {captionText && (
            <div className="mt-1.5 px-0.5 whitespace-pre-wrap break-words leading-[1.45]">
              {renderFormattedText(captionText)}
            </div>
          )}

          <div className="mt-1.5 flex items-center justify-between gap-2 px-0.5 text-[10px] text-muted-foreground/85">
            <span>{t("chats.albumCount", { count: messages.length })}</span>
            <span title={formatUnixDate(last.ts, language)} className="whitespace-nowrap">
              {formatTimeHM(last.ts, language)}
            </span>
          </div>
        </div>
      </div>
    </div>
  )
})

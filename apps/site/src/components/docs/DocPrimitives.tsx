import React, { useState } from "react"
import { AlertTriangle, Check, Copy, Info, ShieldCheck, Sparkles } from "lucide-react"

export function SectionHeading({
  id,
  children,
}: {
  id: string
  children: React.ReactNode
}) {
  return (
    <h2
      id={id}
      className="mt-10 mb-3 scroll-mt-24 border-b border-border/70 pb-2 font-brand text-2xl font-bold tracking-tight text-foreground first:mt-0"
    >
      <a href={`#${id}`} className="group inline-flex items-center gap-2 hover:text-primary">
        <span>{children}</span>
        <span className="text-sm font-normal text-muted-foreground opacity-0 transition-opacity group-hover:opacity-100">
          #
        </span>
      </a>
    </h2>
  )
}

export function SubHeading({
  id,
  children,
}: {
  id?: string
  children: React.ReactNode
}) {
  return (
    <h3
      id={id}
      className="mt-6 mb-2 scroll-mt-24 font-brand text-lg font-semibold text-foreground"
    >
      {children}
    </h3>
  )
}

export function CodeBlock({
  code,
  language = "bash",
  filename,
}: {
  code: string
  language?: string
  filename?: string
}) {
  const [copied, setCopied] = useState(false)

  const handleCopy = async () => {
    try {
      await navigator.clipboard.writeText(code)
      setCopied(true)
      setTimeout(() => setCopied(false), 1800)
    } catch {
      // ignore clipboard errors
    }
  }

  return (
    <div className="my-4 overflow-hidden rounded-xl border border-border bg-[#081512] text-[#E7F4EC] shadow-sm">
      <div className="flex items-center justify-between border-b border-white/10 bg-white/5 px-3.5 py-2 text-xs">
        <span className="font-mono text-white/70">{filename || language}</span>
        <button
          type="button"
          onClick={handleCopy}
          className="inline-flex items-center gap-1 rounded-md border border-white/15 bg-white/5 px-2 py-0.5 text-[11px] font-medium text-white/90 hover:bg-white/10"
        >
          {copied ? <Check className="h-3 w-3 text-[#8CF5BE]" /> : <Copy className="h-3 w-3" />}
          {copied ? "Copied" : "Copy"}
        </button>
      </div>
      <pre className="overflow-x-auto p-4 text-xs leading-relaxed sm:text-[13px]">
        <code>{code}</code>
      </pre>
    </div>
  )
}

export function Callout({
  type = "note",
  title,
  children,
}: {
  type?: "note" | "tip" | "warning" | "security"
  title?: string
  children: React.ReactNode
}) {
  const styles = {
    note: {
      box: "border-sky-500/30 bg-sky-500/10 text-sky-950 dark:text-sky-100",
      icon: Info,
      defaultTitle: "Note",
    },
    tip: {
      box: "border-emerald-500/30 bg-emerald-500/10 text-emerald-950 dark:text-emerald-100",
      icon: Sparkles,
      defaultTitle: "Tip",
    },
    warning: {
      box: "border-amber-500/35 bg-amber-500/10 text-amber-950 dark:text-amber-100",
      icon: AlertTriangle,
      defaultTitle: "Important",
    },
    security: {
      box: "border-primary/35 bg-primary/10 text-foreground",
      icon: ShieldCheck,
      defaultTitle: "Security",
    },
  }[type]

  const Icon = styles.icon

  return (
    <div className={`my-5 rounded-xl border p-4 text-sm leading-relaxed ${styles.box}`}>
      <div className="mb-1 flex items-center gap-2 font-semibold">
        <Icon className="h-4 w-4 shrink-0" />
        <span>{title || styles.defaultTitle}</span>
      </div>
      <div className="text-[13px] opacity-90">{children}</div>
    </div>
  )
}

export function DocTable({
  headers,
  rows,
}: {
  headers: string[]
  rows: (React.ReactNode[])[]
}) {
  return (
    <div className="my-4 overflow-x-auto rounded-xl border border-border bg-card">
      <table className="w-full border-collapse text-left text-xs sm:text-sm">
        <thead>
          <tr className="border-b border-border bg-secondary/60 text-foreground">
            {headers.map((h) => (
              <th key={h} className="px-4 py-2.5 font-semibold">
                {h}
              </th>
            ))}
          </tr>
        </thead>
        <tbody className="divide-y divide-border">
          {rows.map((row, idx) => (
            <tr key={idx} className="hover:bg-secondary/25">
              {row.map((cell, cIdx) => (
                <td key={cIdx} className="px-4 py-2.5 align-top text-muted-foreground">
                  {cell}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

export function ScreenshotFigure({
  src,
  lightSrc,
  darkSrc,
  alt,
  caption,
}: {
  src?: string
  lightSrc?: string
  darkSrc?: string
  alt: string
  caption: string
}) {
  const hasThemeVariants = Boolean(lightSrc && darkSrc && lightSrc !== darkSrc)

  return (
    <figure className="my-6 overflow-hidden rounded-2xl border border-border bg-card shadow-md">
      {hasThemeVariants ? (
        <>
          <img src={lightSrc} alt={alt} className="block w-full bg-background dark:hidden" />
          <img src={darkSrc} alt={alt} className="hidden w-full bg-background dark:block" />
        </>
      ) : (
        <img src={lightSrc ?? src ?? ""} alt={alt} className="block w-full bg-background" />
      )}
      <figcaption className="border-t border-border px-4 py-2.5 text-xs text-muted-foreground">
        {caption}
      </figcaption>
    </figure>
  )
}

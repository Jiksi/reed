import type { AdminMessage, AppSettings, DirectoryCounts, DirectoryEntry } from "@/lib/api"

const cache = new Map<string, unknown>()

export function getCached<T>(key: string): T | undefined {
  return cache.get(key) as T | undefined
}

export function setCached<T>(key: string, value: T): void {
  cache.set(key, value)
}

export function invalidateCache(prefix: string): void {
  for (const k of cache.keys()) {
    if (k.startsWith(prefix)) {
      cache.delete(k)
    }
  }
}

export interface DirectoryPageCache {
  entries: DirectoryEntry[]
  total: number
  counts: DirectoryCounts
}

export function getDirectoryPageCacheKey(
  tab: string,
  query: string,
  page: number,
  pageSize: number,
  group = "all",
  account = "all"
): string {
  return `directory:page:${account}:${tab}:${group}:${query}:${page}:${pageSize}`
}

export function getDirectoryPageCache(
  tab: string,
  query: string,
  page: number,
  pageSize: number,
  group = "all",
  account = "all"
): DirectoryPageCache | undefined {
  return getCached<DirectoryPageCache>(
    getDirectoryPageCacheKey(tab, query, page, pageSize, group, account)
  )
}

export function setDirectoryPageCache(
  tab: string,
  query: string,
  page: number,
  pageSize: number,
  value: DirectoryPageCache,
  group = "all",
  account = "all"
): void {
  setCached(getDirectoryPageCacheKey(tab, query, page, pageSize, group, account), value)
}

export function invalidateDirectoryCache(): void {
  invalidateCache("directory:")
}

export function setDirectoryCache(entries: DirectoryEntry[]): void {
  setCached("directory:all", entries)
  setCached(
    "directory:whitelisted",
    entries.filter((e) => e.whitelisted)
  )
}

export function getDirectoryAllCache(): DirectoryEntry[] | undefined {
  return getCached<DirectoryEntry[]>("directory:all")
}

export function getDirectoryWhitelistedCache(): DirectoryEntry[] | undefined {
  return getCached<DirectoryEntry[]>("directory:whitelisted")
}

export function getSettingsCache(): AppSettings | undefined {
  return getCached<AppSettings>("settings")
}

export function setSettingsCache(settings: AppSettings): void {
  setCached("settings", settings)
}

export function getMessagesCacheKey(chat: string, msgType: string, account = "all"): string {
  return `messages:${account}:${chat}:${msgType}`
}

export function getMessagesCache(chat: string, msgType: string, account = "all"): AdminMessage[] | undefined {
  return getCached<AdminMessage[]>(getMessagesCacheKey(chat, msgType, account))
}

export function setMessagesCache(
  chat: string,
  msgType: string,
  msgs: AdminMessage[],
  account = "all"
): void {
  setCached(getMessagesCacheKey(chat, msgType, account), msgs)
}

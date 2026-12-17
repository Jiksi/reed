import React, { createContext, useCallback, useContext, useEffect, useState } from "react"
import { type Language, translate, type TranslationKey } from "@/lib/i18n"

const LANG_STORAGE_KEY = "reed-lang"

interface LanguageContextValue {
  language: Language
  locale: string
  setLanguage: (lang: Language) => void
  toggleLanguage: () => void
  t: (key: TranslationKey, vars?: Record<string, string | number>) => string
}

const LanguageContext = createContext<LanguageContextValue>({
  language: "id",
  locale: "id-ID",
  setLanguage: () => {},
  toggleLanguage: () => {},
  t: (key, vars) => translate("id", key, vars),
})

export function LanguageProvider({ children }: { children: React.ReactNode }) {
  const [language, setLanguageState] = useState<Language>("id")
  const [hydrated, setHydrated] = useState(false)

  useEffect(() => {
    try {
      const saved = localStorage.getItem(LANG_STORAGE_KEY)
      if (saved === "en" || saved === "id") {
        setLanguageState(saved)
      }
    } catch {
      // ignore storage errors
    } finally {
      setHydrated(true)
    }
  }, [])

  useEffect(() => {
    if (!hydrated) return
    if (typeof document !== "undefined") {
      document.documentElement.lang = language
    }
    try {
      localStorage.setItem(LANG_STORAGE_KEY, language)
    } catch {
      // ignore storage errors
    }
  }, [language, hydrated])

  const setLanguage = useCallback((lang: Language) => {
    setLanguageState(lang)
  }, [])

  const toggleLanguage = useCallback(() => {
    setLanguageState((prev) => (prev === "id" ? "en" : "id"))
  }, [])

  const t = useCallback(
    (key: TranslationKey, vars?: Record<string, string | number>) =>
      translate(language, key, vars),
    [language]
  )

  const locale = language === "en" ? "en-US" : "id-ID"

  return (
    <LanguageContext.Provider
      value={{ language, locale, setLanguage, toggleLanguage, t }}
    >
      {children}
    </LanguageContext.Provider>
  )
}

export function useLanguage() {
  return useContext(LanguageContext)
}

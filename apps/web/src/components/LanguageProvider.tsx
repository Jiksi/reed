import React, { createContext, useCallback, useContext, useEffect, useState } from "react"
import { Language, translate, TranslationKey } from "@/lib/i18n"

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
  const [language, setLanguageState] = useState<Language>(() => {
    try {
      const saved = localStorage.getItem(LANG_STORAGE_KEY)
      return saved === "en" || saved === "id" ? saved : "id"
    } catch {
      return "id"
    }
  })

  useEffect(() => {
    document.documentElement.lang = language
    try {
      localStorage.setItem(LANG_STORAGE_KEY, language)
    } catch {
      // ignore storage errors
    }
  }, [language])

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

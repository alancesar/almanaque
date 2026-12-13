import { useCallback, useEffect, useState } from 'react'

type Theme = 'light' | 'dark'

const KEY = 'theme'
const query = () => window.matchMedia('(prefers-color-scheme: dark)')

function stored(): Theme | null {
  try {
    const v = localStorage.getItem(KEY)
    return v === 'light' || v === 'dark' ? v : null
  } catch {
    return null
  }
}

function apply(theme: Theme) {
  document.documentElement.classList.toggle('dark', theme === 'dark')
}

// Light/dark with the OS preference as the default; an explicit choice is
// stored and wins. index.html applies the same rule before first paint.
export function useTheme() {
  const [theme, setTheme] = useState<Theme>(() => stored() ?? (query().matches ? 'dark' : 'light'))

  useEffect(() => {
    apply(theme)
  }, [theme])

  useEffect(() => {
    const mq = query()
    const onChange = (e: MediaQueryListEvent) => {
      if (!stored()) setTheme(e.matches ? 'dark' : 'light')
    }
    mq.addEventListener('change', onChange)
    return () => mq.removeEventListener('change', onChange)
  }, [])

  const toggle = useCallback(() => {
    const next: Theme = theme === 'dark' ? 'light' : 'dark'
    try {
      localStorage.setItem(KEY, next)
    } catch {
      // storage unavailable: the choice lasts for this session only
    }
    setTheme(next)
  }, [theme])

  return { dark: theme === 'dark', toggle }
}

// Pilihan tema disimpan di localStorage; bawaannya terang, seperti desain lama.
const THEME_KEY = 'theme'
const META_COLOR = { light: '#fafafa', dark: '#18181b' }

export const savedTheme = () => (localStorage.getItem(THEME_KEY) === 'dark' ? 'dark' : 'light')

export function applyTheme(theme) {
  document.documentElement.classList.toggle('dark', theme === 'dark')
  document.querySelector('meta[name="theme-color"]')?.setAttribute('content', META_COLOR[theme])
}

export function saveTheme(theme) {
  localStorage.setItem(THEME_KEY, theme)
  applyTheme(theme)
}

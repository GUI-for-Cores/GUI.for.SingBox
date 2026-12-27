import { Browser, Clipboard } from '@wailsio/runtime'

import { Service as Files } from '@bindings/guiforcores/internal/files'

import { call } from '../compat'

const isLocalPath = (target: string) => /^(?:[a-zA-Z]:[\\/]|\/|\\\\)/.test(target)

// Wails v3 Browser.OpenURL rejects local paths, while plugins historically pass AbsolutePath() to it.
export const BrowserOpenURL = (url: string) => {
  return isLocalPath(url) ? call(Files.OpenURI(url)) : Browser.OpenURL(url)
}
export const ClipboardGetText = Clipboard.Text
export async function ClipboardSetText(text: string) {
  try {
    await Clipboard.SetText(text)
    return true
  } catch {
    return false
  }
}

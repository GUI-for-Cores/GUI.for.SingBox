import { Window } from '@wailsio/runtime'

import { Service as Desktop } from '@bindings/guiforcores/internal/desktop'

export async function WindowReloadApp() {
  await Desktop.PrepareReload()
  location.replace('/')
}

export const WindowSetAlwaysOnTop = Window.SetAlwaysOnTop
export const WindowIsFullscreen = Window.IsFullscreen
export const WindowSetSize = Window.SetSize
export const WindowGetPosition = Window.Position
export const WindowSetPosition = Window.SetPosition
export const WindowHide = Window.Hide
export const WindowShow = Window.Show
export const WindowToggleMaximise = Window.ToggleMaximise
export const WindowIsMaximised = Window.IsMaximised
export const WindowMinimise = Window.Minimise
export const WindowIsMinimised = Window.IsMinimised

export async function WindowGetSize() {
  const { width, height } = await Window.Size()
  return { w: width, h: height }
}

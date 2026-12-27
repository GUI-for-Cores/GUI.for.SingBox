import { Service as Desktop } from '@bindings/guiforcores/internal/desktop'

import { call } from '../compat'

export { ExitApp, IsStartup, ShowMainWindow } from '@bindings/guiforcores/internal/desktop/service'
export {
  Update as UpdateTray,
  UpdateMenus as UpdateTrayMenus,
  UpdateAndMenus as UpdateTrayAndMenus,
} from '@bindings/guiforcores/internal/tray/service'

export const RestartApp = (admin = false) => call(Desktop.RestartApp(admin))

export function GetEnv(key?: undefined | ''): Promise<App.AppEnv>
export function GetEnv(key: string): Promise<string>
export async function GetEnv(key?: string) {
  if (key) return Desktop.Getenv(key)
  const env = await Desktop.Environment()
  return { ...env, os: env.os as App.OS, args: env.args ?? [], launchArgs: env.launchArgs ?? [] }
}

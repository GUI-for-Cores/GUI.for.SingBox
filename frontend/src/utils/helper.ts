import { deleteConnection, getConnections, useProxy } from '@/api/kernel'
import {
  AbsolutePath,
  Exec,
  ExitApp,
  FileExists,
  GetEnv,
  GetSystemProxy,
  ReadFile,
  RemoveFile,
  WindowReloadApp,
  WriteFile,
} from '@/bridge'
import { CoreWorkingDirectory } from '@/constant/kernel'
import { OS, RequestProxyMode } from '@/enums/app'
import { RulesetFormat } from '@/enums/kernel'
import i18n from '@/lang'
import {
  useAppSettingsStore,
  useAppStore,
  useEnvStore,
  useKernelApiStore,
  usePluginsStore,
  useRulesetsStore,
} from '@/stores'
import {
  formatProxyHost,
  ignoredError,
  normalizeRequestProxy,
  message,
  confirm,
  APP_TITLE,
  getAutoStartConfiguration,
  quoteWindowsArg,
  utf16leBase64Encode,
} from '@/utils'

// Permissions Helper
export const SwitchPermissions = async (enable: boolean) => {
  const { appPath } = useEnvStore().env
  const args = enable
    ? [
        'add',
        'HKEY_CURRENT_USER\\Software\\Microsoft\\Windows NT\\CurrentVersion\\AppCompatFlags\\Layers',
        '/v',
        appPath,
        '/t',
        'REG_SZ',
        '/d',
        'RunAsAdmin',
        '/f',
      ]
    : [
        'delete',
        'HKEY_CURRENT_USER\\Software\\Microsoft\\Windows NT\\CurrentVersion\\AppCompatFlags\\Layers',
        '/v',
        appPath,
        '/f',
      ]
  await Exec('reg', args)
}

export const CheckPermissions = async () => {
  const { appPath } = useEnvStore().env
  try {
    const out = await Exec('reg', [
      'query',
      'HKEY_CURRENT_USER\\Software\\Microsoft\\Windows NT\\CurrentVersion\\AppCompatFlags\\Layers',
      '/v',
      appPath,
      '/t',
      'REG_SZ',
    ])
    return out.includes('RunAsAdmin')
  } catch {
    return false
  }
}

export const GrantTUNPermission = async (path: string) => {
  const { os } = useEnvStore().env
  const absPath = await AbsolutePath(path)
  if (os === OS.Darwin) {
    const command = `chown root:admin "${absPath}"; chmod +sx "${absPath}"`
    await RunWithOsaScript(command, [], { admin: true, wait: true })
  } else if (os === OS.Linux) {
    await Exec('pkexec', ['setcap', 'cap_net_admin,cap_net_raw,cap_net_bind_service=ep', absPath])
  }
}

export const PreserveCorePermissions = async (source: string, target: string) => {
  if (useEnvStore().env.os !== OS.Darwin || !(await FileExists(source))) return

  const metadata = await Exec('stat', ['-f', '%u %Op', await AbsolutePath(source)])
  const [owner = '', mode = ''] = metadata.trim().split(/\s+/)
  if (!/^\d+$/.test(owner) || !/^[0-7]+$/.test(mode)) {
    throw new Error('Unable to read core permissions: ' + metadata)
  }
  // macOS can reject port reuse while root-owned sockets are in TIME_WAIT if the
  // replacement core loses setuid and starts as the current user instead.
  if (owner === '0' && (parseInt(mode, 8) & 0o4000) !== 0) {
    await GrantTUNPermission(target).catch(() => {})
  }
}

export const RunWithOsaScript = async (
  path: string,
  args: string[] = [],
  options: { admin?: boolean; wait?: boolean } = {},
) => {
  const { admin = false, wait = true, ...others } = options
  const escapedArgs = args.map((arg) => `'${arg.replace(/'/g, "'\\''")}'`).join(' ')
  let shellCmd = `${path} ${escapedArgs}`.trim()
  if (!wait) {
    shellCmd += ' > /dev/null 2>&1 &'
  }
  const escapedShellCmd = shellCmd.replace(/\\/g, '\\\\').replace(/"/g, '\\"')
  let appleScript = `do shell script "${escapedShellCmd}"`
  if (admin) {
    appleScript += ' with administrator privileges'
  }
  const osaArgs = ['-e', appleScript]
  return await Exec('osascript', osaArgs, others)
}

export const RunWithPowerShell = async (
  path: string,
  args: string[] = [],
  options: { admin?: boolean; hidden?: boolean; wait?: boolean } = {},
) => {
  const { admin = false, hidden = false, wait = true, ...others } = options
  const psArgs: string[] = []
  const literal = (s: string) => `'${s.replace(/'/g, "''")}'`
  let command = `Start-Process -FilePath ${literal(path)}`
  if (args.length > 0) {
    command += ` -ArgumentList ${literal(args.map(quoteWindowsArg).join(' '))}`
  }
  if (admin) {
    command += ' -Verb RunAs'
  }
  if (hidden) {
    command += ' -WindowStyle Hidden'
  }
  if (wait) {
    command += ' -Wait'
  }
  psArgs.push('-NoProfile', '-Command', command)
  return await Exec('powershell', psArgs, others)
}

const requestProxyCache: { proxyPromise: Promise<string> | null; lastAccessTime: number } = {
  proxyPromise: null,
  lastAccessTime: 0,
}

export const GetRequestProxy = async (mode?: App.RequestProxyMode, customProxy?: string) => {
  const appSettings = useAppSettingsStore()
  const requestProxyMode = mode ?? appSettings.app.requestProxyMode

  if (requestProxyMode === RequestProxyMode.None) {
    return ''
  }

  if (requestProxyMode === RequestProxyMode.Kernel) {
    const kernelProxy = useKernelApiStore().getProxyEndpoint()
    if (!kernelProxy) return ''

    const { schema, host, port, username, password } = kernelProxy
    const formattedHost = formatProxyHost(host)
    const encodedUsername = encodeURIComponent(username)
    const encodedPassword = password ? `:${encodeURIComponent(password)}` : ''
    const auth = username || password ? `${encodedUsername}${encodedPassword}@` : ''

    return `${schema}://${auth}${formattedHost}:${port}`
  }

  if (requestProxyMode === RequestProxyMode.Custom) {
    return normalizeRequestProxy(customProxy ?? appSettings.app.customProxy)
  }

  if (requestProxyCache.proxyPromise && Date.now() - requestProxyCache.lastAccessTime < 1000) {
    return requestProxyCache.proxyPromise
  }

  requestProxyCache.lastAccessTime = Date.now()
  requestProxyCache.proxyPromise = GetSystemProxy().catch(() => '')
  return requestProxyCache.proxyPromise
}

// Auto-start
const getPlistPath = async () => {
  const home = await GetEnv('HOME')
  return `${home}/Library/LaunchAgents/${APP_TITLE}.plist`
}

const getDesktopPath = async () => {
  const home = await GetEnv('HOME')
  return `${home}/.config/autostart/${APP_TITLE}.desktop`
}

export const IsAutoStartEnabled = async () => {
  const { os } = useEnvStore().env
  let isAutoStart = false
  if (os === OS.Windows) {
    isAutoStart = await Exec('Schtasks', ['/Query', '/TN', APP_TITLE, '/XML'])
      .then(() => true)
      .catch(() => false)
  } else if (os === OS.Darwin) {
    const plistPath = await getPlistPath()
    isAutoStart = await FileExists(plistPath)
  } else if (os === OS.Linux) {
    const desktopPath = await getDesktopPath()
    isAutoStart = await FileExists(desktopPath)
  }
  return isAutoStart
}

export const EnableAutoStart = async () => {
  const { os, appPath, args, isPrivileged } = useEnvStore().env
  const { startupDelay, windowStartState } = useAppSettingsStore().app
  const configuration = getAutoStartConfiguration(
    os,
    appPath,
    [`--window-start-state=${windowStartState}`, ...args],
    startupDelay,
  )
  if (os === OS.Windows) {
    const xmlPath = await AbsolutePath('data/.cache/tasksch.xml')
    await WriteFile(xmlPath, utf16leBase64Encode(configuration), { Mode: 'Binary' })
    const fn = isPrivileged ? Exec : RunWithPowerShell
    await fn('SchTasks', ['/Create', '/F', '/TN', APP_TITLE, '/XML', xmlPath], {
      admin: true,
      hidden: true,
    })
  } else if (os === OS.Darwin) {
    const plistPath = await getPlistPath()
    await WriteFile(plistPath, configuration)
    await Exec('launchctl', ['load', plistPath])
  } else if (os === OS.Linux) {
    const desktopPath = await getDesktopPath()
    await WriteFile(desktopPath, configuration)
  }
}

export const DisableAutoStart = async () => {
  const { os, isPrivileged } = useEnvStore().env
  if (os === OS.Windows) {
    const fn = isPrivileged ? Exec : RunWithPowerShell
    await fn('SchTasks', ['/Delete', '/F', '/TN', APP_TITLE], { admin: true, hidden: true })
  } else if (os === OS.Darwin) {
    const plistPath = await getPlistPath()
    await Exec('launchctl', ['unload', plistPath])
    await RemoveFile(plistPath)
  } else if (os === OS.Linux) {
    const desktopPath = await getDesktopPath()
    await RemoveFile(desktopPath)
  }
}

// Others
export const handleUseProxy = async (group: any, proxy: any) => {
  if (group.type !== 'Selector' || group.now === proxy.name) return
  const promises: Promise<null>[] = []
  const appSettings = useAppSettingsStore()
  const kernelApiStore = useKernelApiStore()
  if (appSettings.app.kernel.autoClose) {
    const { connections } = await getConnections()
    promises.push(
      ...(connections || [])
        .filter((v) => v.chains.includes(group.name))
        .map((v) => deleteConnection(v.id)),
    )
  }
  await useProxy(encodeURIComponent(group.name), proxy.name)
  await Promise.all(promises)
  await kernelApiStore.refreshProviderProxies()
}

export const handleChangeMode = async (mode: 'direct' | 'global' | 'rule') => {
  const kernelApiStore = useKernelApiStore()

  if (mode === kernelApiStore.config.mode) return

  kernelApiStore.updateConfig('mode', mode)

  const { connections } = await getConnections()
  const promises = (connections || []).map((v) => deleteConnection(v.id))
  await Promise.all(promises)
}

export const addToRuleSet = async (
  id: 'direct' | 'reject' | 'proxy',
  payloads: Record<string, any>[],
) => {
  const path = `data/rulesets/${id}.json`

  const rulesetsStoe = useRulesetsStore()
  let ruleset = rulesetsStoe.getRulesetById(id)
  if (!ruleset) {
    ruleset = {
      id,
      name: id,
      updateTime: 0,
      type: 'Manual',
      format: RulesetFormat.Source,
      url: '',
      path,
      count: 0,
      disabled: false,
    }
    await rulesetsStoe.addRuleset(ruleset)
  }

  const content = (await ignoredError(ReadFile, path)) || '{ "version": 1, "rules": [] }'
  const { rules = [] } = JSON.parse(content)
  rules[0] = rules[0] || {}
  payloads.forEach((payload) => {
    if (payload.domain) {
      rules[0].domain = [...new Set((rules[0].domain || []).concat(payload.domain))]
    } else if (payload.ip_cidr) {
      rules[0].ip_cidr = [...new Set((rules[0].ip_cidr || []).concat(payload.ip_cidr))]
    } else if (payload.process_path) {
      rules[0].process_path = [
        ...new Set((rules[0].process_path || []).concat(payload.process_path)),
      ]
    } else if (payload.domain_suffix) {
      rules[0].domain_suffix = [
        ...new Set((rules[0].domain_suffix || []).concat(payload.domain_suffix)),
      ]
    }
  })
  await WriteFile(path, JSON.stringify({ version: 1, rules }, null, 2))
  await rulesetsStoe.updateRuleset(id)
}

export const reloadApp = async () => {
  const { t } = i18n.global
  const appStore = useAppStore()
  const pluginsStore = usePluginsStore()

  appStore.isAppReloading = true

  let timedout = false
  const { destroy } = message.info('titlebar.reloadPending', 10 * 60 * 1000)

  const timeoutId = setTimeout(async () => {
    timedout = true
    appStore.isAppReloading = false
    destroy()
    confirm('Warning', t('titlebar.reloadTimeout')).then(WindowReloadApp)
  }, 10_000)

  try {
    await pluginsStore.onReloadTrigger()
    if (!timedout) {
      clearTimeout(timeoutId)
      await WindowReloadApp()
    }
  } catch (err: any) {
    clearTimeout(timeoutId)
    confirm('Error', t('titlebar.reloadError', { reason: err })).then(WindowReloadApp)
  }

  appStore.isAppReloading = false
  destroy()
}

export const exitApp = async () => {
  const { t } = i18n.global
  const appStore = useAppStore()
  if (appStore.isAppExiting) return
  const envStore = useEnvStore()
  const pluginsStore = usePluginsStore()
  const appSettings = useAppSettingsStore()
  const kernelApiStore = useKernelApiStore()

  appStore.isAppExiting = true

  let timedout = false
  const { destroy } = message.info('titlebar.exitPending', 10 * 60 * 1000)

  const timeoutId = setTimeout(async () => {
    timedout = true
    appStore.isAppExiting = false
    destroy()
    confirm('Warning', t('titlebar.exitTimeout')).then(ExitApp)
  }, 10_000)

  try {
    if (kernelApiStore.running && appSettings.app.closeKernelOnExit) {
      await kernelApiStore.stopCore()
      if (appSettings.app.autoSetSystemProxy) {
        await envStore.clearSystemProxy()
      }
    }
    await pluginsStore.onShutdownTrigger()
    if (!timedout) {
      clearTimeout(timeoutId)
      ExitApp()
    }
  } catch (err: any) {
    clearTimeout(timeoutId)
    confirm('Error', t('titlebar.exitError', { reason: err })).then(ExitApp)
  }

  appStore.isAppExiting = false
  destroy()
}

export const getKernelFileName = (isAlpha = false) => {
  const envStore = useEnvStore()
  const { os } = envStore.env
  const fileSuffix = { windows: '.exe', linux: '', darwin: '' }[os]
  const latest = isAlpha ? '-latest' : ''
  return `sing-box${latest}${fileSuffix}`
}

export const getKernelAssetFileName = (version: string) => {
  const envStore = useEnvStore()
  const { os, arch } = envStore.env
  const suffix = { windows: '.zip', linux: '.tar.gz', darwin: '.tar.gz' }[os]
  return `sing-box-${version}-${os}-${arch}${suffix}`
}

export const getCronetLibFileName = () => {
  const envStore = useEnvStore()
  const { os } = envStore.env
  // macOS builds link cronet statically; no external library is shipped
  return { windows: 'libcronet.dll', linux: 'libcronet.so', darwin: '' }[os]
}

export const processMagicVariables = (str: string) => {
  const { env } = useEnvStore()
  let result = str
  Object.entries({
    $APP_BASE_PATH: env.basePath,
    $APP_DATA_PATH: env.dataDir,
    $CORE_BASE_PATH: CoreWorkingDirectory,
  }).forEach(([source, target]) => {
    result = result.replaceAll(source, target)
  })
  return result
}

export const getKernelRuntimeEnv = (isAlpha = false) => {
  const appSettings = useAppSettingsStore()
  const { env } = isAlpha ? appSettings.app.kernel.alpha : appSettings.app.kernel.main
  return Object.entries(env).reduce((p, [key, value]) => {
    p[key] = processMagicVariables(value)
    return p
  }, {} as Recordable)
}

export const getKernelRuntimeArgs = (isAlpha = false) => {
  const appSettings = useAppSettingsStore()
  const { args } = isAlpha ? appSettings.app.kernel.alpha : appSettings.app.kernel.main
  return args.map((arg) => processMagicVariables(arg))
}

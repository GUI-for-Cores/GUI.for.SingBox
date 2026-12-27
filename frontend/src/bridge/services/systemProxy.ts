import { Service as SystemProxy } from '@bindings/guiforcores/internal/systemproxy'

import { call, operation } from '../compat'

export const GetSystemProxy = () => call(SystemProxy.Get())

export const SetSystemProxy = (
  enable: boolean,
  server: string,
  proxyType: 'mixed' | 'http' | 'socks' = 'mixed',
  bypass = '',
  services: string[] = [],
) => {
  return operation(SystemProxy.SetProxy(enable, server, proxyType, bypass, services))
}

export const SetSystemDNS = (servers: string, services: string[] = []) => {
  return operation(SystemProxy.SetDNS(servers, services))
}

export const GetSystemProxyBypass = () => call(SystemProxy.Bypass())

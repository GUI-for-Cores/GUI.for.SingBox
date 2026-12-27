import { Registry } from '@bindings/guiforcores/internal/geoip'

import { call, operation } from '../compat'

type QueryType =
  | 'ASN'
  | 'AnonymousIP'
  | 'City'
  | 'ConnectionType'
  | 'Country'
  | 'Domain'
  | 'Enterprise'

export const OpenMMDB = async (path: string, id: string) => {
  await call(Registry.Open(path, id))
  return {
    close: () => CloseMMDB(path, id),
    query: (ip: string, type?: QueryType) => QueryMMDB(path, ip, type),
  }
}

export const CloseMMDB = (path: string, id: string) => operation(Registry.Close(path, id))

export const QueryMMDB = (path: string, ip: string, type: QueryType = 'Country') => {
  return call(Registry.Query(path, ip, type))
}

import { Client, type SocketOptions } from '@bindings/guiforcores/internal/network'

import { call, type DataMode } from '../compat'

type Options = Partial<SocketOptions> & { Mode?: DataMode }

const socketOptions = (options: Options = {}): SocketOptions => {
  return {
    Mode: 'Text',
    Timeout: 15,
    ...options,
  }
}

export const GetInterfaces = () => call(Client.Interfaces()).then((items) => items ?? [])
export const GetInterfaceAddresses = () => {
  return call(Client.InterfaceAddresses()).then((items) => items ?? [])
}

export const TcpPing = (address: string, options?: Options) => {
  return call(Client.TCPPing(address, socketOptions(options)))
}

export const TcpRequest = (address: string, payload = '', options?: Options) => {
  return call(Client.TCPRequest(address, payload, socketOptions(options)))
}

export const UdpRequest = (address: string, payload = '', options?: Options) => {
  return call(Client.UDPRequest(address, payload, socketOptions(options)))
}

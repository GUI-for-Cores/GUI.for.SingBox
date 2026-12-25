import * as Bridge from '@wails/go/bridge/App'
import { EventsOn, EventsEmit, EventsOff } from '@wails/runtime/runtime'

import { base64Decode } from '@/utils'
import { GetRequestProxy } from '@/utils/helper'

interface Request {
  id: string
  method: string
  url: string
  headers: Record<string, string>
  body: string
  readonly text: string
}

interface Response {
  status: number
  headers: Record<string, string>
  body: string
  options: { mode: 'Binary' | 'Text' }
}

interface ServerOptions {
  Cert?: string
  Key?: string
  StaticPath?: string
  StaticRoute?: string
  StaticHeaders?: Recordable
  UploadPath?: string
  UploadRoute?: string
  UploadHeaders?: Recordable
  MaxUploadSize?: number
}

type HttpServerHandler = (
  req: Request,
  res: {
    end: (
      status: Response['status'],
      headers: Response['headers'],
      body: Response['body'],
      options: Response['options'],
    ) => void
    file: (path: string, headers?: Record<string, string>) => void
    proxy: (
      url: string,
      headers?: Record<string, string>,
      options?: {
        Proxy?: string
        Insecure?: boolean
        Redirect?: boolean
        Timeout?: number
        responseHeaders?: Record<string, string>
      },
    ) => Promise<void>
  },
) => Promise<void>

export const StartServer = async (
  address: string,
  id: string,
  handler: HttpServerHandler,
  options: ServerOptions = {},
) => {
  const _options: Required<ServerOptions> = {
    Cert: '',
    Key: '',
    StaticPath: '', // default: /static
    StaticRoute: '/static/',
    StaticHeaders: {},
    UploadPath: '', // default: /upload
    UploadRoute: '/upload',
    UploadHeaders: {},
    MaxUploadSize: 50 * 1024 * 1024, // 50MB
    ...options,
  }
  const { flag, data } = await Bridge.StartServer(address, id, _options)
  if (!flag) {
    throw data
  }

  EventsOn(id, async (...args) => {
    const [id, method, url, headers, body] = args
    try {
      await handler(
        {
          id,
          method,
          url,
          headers: Object.entries(headers).reduce((p, c: any) => ({ ...p, [c[0]]: c[1][0] }), {}),
          body,
          get text() {
            return body ? base64Decode(body) : ''
          },
        },
        {
          end: (status, headers, body, options = { mode: 'Text' }) => {
            EventsEmit(id, status, JSON.stringify(headers), body, JSON.stringify(options))
          },
          file: (path, headers = {}) => {
            EventsEmit(id, 200, JSON.stringify(headers), path, JSON.stringify({ Mode: 'File' }))
          },
          proxy: async (url, headers = {}, options = {}) => {
            const { responseHeaders = {}, ...rest } = options
            const _options = {
              Proxy: await GetRequestProxy(),
              Insecure: false,
              Redirect: true,
              Timeout: 15,
              ...rest,
              Mode: 'Proxy',
            }
            EventsEmit(
              id,
              200,
              JSON.stringify(responseHeaders),
              url,
              JSON.stringify(_options),
              JSON.stringify(headers),
            )
          },
        },
      )
    } catch (err: any) {
      console.log('Server handler err:', err, id)
      EventsEmit(
        id,
        500,
        JSON.stringify({ 'Content-Type': 'text/plain; charset=utf-8' }),
        err.message || err,
        JSON.stringify({ Mode: 'Text' }),
      )
    }
  })
  return { close: () => StopServer(id) }
}

export const StopServer = async (serverID: string) => {
  const { flag, data } = await Bridge.StopServer(serverID)
  if (!flag) {
    throw data
  }
  EventsOff(serverID)
  return data
}

export const ListServer = async () => {
  const { flag, data } = await Bridge.ListServer()
  if (!flag) {
    throw data
  }
  return data.split('|').filter((id) => id.length)
}

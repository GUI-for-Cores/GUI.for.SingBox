import { Events } from '@wailsio/runtime'

import { Registry, type Options, type Response } from '@bindings/guiforcores/internal/server'

import { GetRequestProxy } from '@/utils/helper'
import { base64Decode } from '@/utils/others'

import { call, type DataMode } from '../compat'

type Headers = Record<string, string>
type BodyOptions = { mode?: DataMode; Mode?: DataMode }
type ProxyOptions = Partial<NonNullable<Response['proxy']>> & { responseHeaders?: Headers }

interface IncomingRequest {
  id: string
  method: string
  url: string
  headers: Record<string, string[]>
  body: string
}

interface ServerRequest {
  id: string
  method: string
  url: string
  headers: Headers
  body: string
  readonly text: string
}

interface ServerResponse {
  end(status: number, headers: Headers, body: string, options?: BodyOptions): void
  file(path: string, headers?: Headers): void
  proxy(url: string, headers?: Headers, options?: ProxyOptions): Promise<void>
}

type Handler = (request: ServerRequest, response: ServerResponse) => void | Promise<void>

const defaults: Options = {
  Cert: '',
  Key: '',
  StaticPath: '',
  StaticRoute: '/static/',
  StaticHeaders: {},
  UploadPath: '',
  UploadRoute: '/upload',
  UploadHeaders: {},
  MaxUploadSize: 50 * 1024 * 1024,
}

function createResponse(id: string): ServerResponse {
  let replied = false
  const respond = (response: Response) => {
    if (replied) return
    replied = true
    return Registry.Respond(id, response)
  }

  return {
    end(status, headers, body, options = {}) {
      void respond({ status, headers, body, mode: options.mode ?? options.Mode ?? 'Text' })
    },
    file(path, headers = {}) {
      void respond({ status: 200, headers, body: path, mode: 'File' })
    },
    async proxy(url, requestHeaders = {}, options = {}) {
      const { responseHeaders = {}, ...proxy } = options
      await respond({
        status: 200,
        headers: responseHeaders,
        body: url,
        mode: 'Proxy',
        requestHeaders,
        proxy: {
          Insecure: false,
          Redirect: true,
          Timeout: 15,
          ...proxy,
          Proxy: proxy.Proxy ?? (await GetRequestProxy()),
        },
      })
    },
  }
}

function requestListener(handler: Handler) {
  return async ({ data }: { data: IncomingRequest }) => {
    const { id, method, url, headers, body } = data
    const response = createResponse(id)
    try {
      await handler(
        {
          id,
          method,
          url,
          body,
          headers: Object.fromEntries(
            Object.entries(headers ?? {}).map(([key, values]) => [key, values[0] ?? '']),
          ),
          get text() {
            return body ? base64Decode(body) : ''
          },
        },
        response,
      )
    } catch (error) {
      const message = error instanceof Error ? error.message : String(error)
      response.end(500, { 'Content-Type': 'text/plain; charset=utf-8' }, message)
    }
  }
}

// Only unsubscribe the listener installed by this server.
const listeners = new Map<string, () => void>()

export async function StartServer(
  address: string,
  id: string,
  handler: Handler,
  options: Partial<Options> = {},
) {
  if (listeners.has(id)) throw 'server already exists'
  const off = Events.On(id, requestListener(handler))
  listeners.set(id, off)
  try {
    await call(Registry.Start(address, id, { ...defaults, ...options }))
    return { close: () => StopServer(id) }
  } catch (error) {
    off()
    listeners.delete(id)
    throw error
  }
}

export async function StopServer(id: string) {
  try {
    await call(Registry.Stop(id))
  } finally {
    listeners.get(id)?.()
    listeners.delete(id)
  }
  return 'Success'
}

export const ListServer = () => call(Registry.List()).then((items) => items ?? [])

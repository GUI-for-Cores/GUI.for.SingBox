import { CancellablePromise, Events } from '@wailsio/runtime'

import {
  Client,
  type RequestOptions,
  type Response as HttpResponse,
} from '@bindings/guiforcores/internal/network'

import { RequestMethod } from '@/enums/app'
import { GetRequestProxy } from '@/utils/helper'
import { getUserAgent, sampleID, transformRequestUrl } from '@/utils/others'

import { call, type DataMode } from '../compat'

type Headers = Record<string, string>
type ResponseHeaders = Record<string, string | string[]>
type Options = Partial<RequestOptions> & { Mode?: DataMode; CancelId?: string }
type TransferOptions = Options & { Method?: App.RequestMethod }

type StreamEvent =
  | { type: 'response'; status: number; headers: ResponseHeaders }
  | { type: 'message'; event: string; data: string; id?: string; retry?: number }
  | { type: 'done' }
  | { type: 'error'; error: string }

interface HttpRequest {
  method?: App.RequestMethod
  url: string
  headers?: Headers
  body?: unknown
  options?: Options
  autoTransformBody?: boolean
  onStream?: (event: StreamEvent) => void
}

const cancellableRequests = new Map<string, Set<CancellablePromise<any>>>()

function trackCancel<T>(cancelId: string | undefined, promise: CancellablePromise<T>) {
  if (!cancelId) return promise
  let group = cancellableRequests.get(cancelId)
  if (!group) {
    group = new Set()
    cancellableRequests.set(cancelId, group)
  }
  const tracked: CancellablePromise<T> = promise.finally(() => {
    group.delete(tracked)
    if (group.size === 0 && cancellableRequests.get(cancelId) === group) {
      cancellableRequests.delete(cancelId)
    }
  })
  group.add(tracked)
  return tracked
}

async function requestOptions(options: Options, timeout = 15): Promise<RequestOptions> {
  const { CancelId: _cancelId, ...rest } = options
  return {
    Insecure: false,
    Redirect: true,
    Timeout: timeout,
    FileField: 'file',
    Sha256: '',
    Mode: 'Text',
    ...rest,
    Proxy: rest.Proxy ?? (await GetRequestProxy()),
    Stream: '',
  }
}

const requestHeaders = (headers: Headers) => ({ 'User-Agent': getUserAgent(), ...headers })

function headerValue(headers: Headers, name: string): string {
  const target = name.toLowerCase()
  for (const [key, value] of Object.entries(headers)) {
    if (key.toLowerCase() === target) return value
  }
  return ''
}

function encodeBody(body: unknown, headers: Headers): string {
  const contentType = headerValue(headers, 'content-type').toLowerCase()
  if (body === '' || body == null) return ''
  if (contentType.includes('application/json')) return JSON.stringify(body)
  if (contentType.includes('application/x-www-form-urlencoded')) {
    return new URLSearchParams(body as Record<string, string>).toString()
  }
  if (typeof body === 'object') return JSON.stringify(body)
  return String(body)
}

function responseHeaders(headers: HttpResponse['headers'] | ResponseHeaders): ResponseHeaders {
  return Object.fromEntries(
    Object.entries(headers ?? {}).map(([name, value]) => {
      if (Array.isArray(value)) return [name, value.length > 1 ? value : (value[0] ?? '')]
      return [name, value ?? '']
    }),
  )
}

function transformResponse<T = any>(response: HttpResponse, parseJSON: boolean) {
  const headers = responseHeaders(response.headers)
  let body: unknown = response.body
  if (parseJSON && headers['Content-Type']?.includes('application/json')) {
    try {
      body = JSON.parse(response.body)
    } catch {
      console.warn('Failed to parse response body as JSON:', response.body)
    }
  }
  return { ...response, headers, body: body as T }
}

function listenToStream(name: string, onStream: (event: StreamEvent) => void) {
  let started = false
  let closed = false
  let timer: ReturnType<typeof setTimeout> | undefined

  const cleanup = () => {
    if (closed) return
    closed = true
    if (timer !== undefined) {
      clearTimeout(timer)
      timer = undefined
    }
    off()
  }

  const off = Events.On(name, ({ data }: { data: StreamEvent }) => {
    if (!data) return
    if (data.type === 'response') started = true
    if (data.type === 'done' || data.type === 'error') cleanup()
    onStream(data.type === 'response' ? { ...data, headers: responseHeaders(data.headers) } : data)
  })

  return {
    cleanup,
    finish(expectTerminalEvent: boolean) {
      if (closed) return
      if (!expectTerminalEvent && !started) {
        cleanup()
        return
      }
      // SSE terminal events (done/error) may arrive shortly after the RPC settles.
      timer = setTimeout(cleanup, 2000)
    },
  }
}

export function Requests<T = any>({
  method = 'GET',
  url,
  headers = {},
  body = '',
  options = {},
  autoTransformBody = true,
  onStream,
}: HttpRequest) {
  const promise = CancellablePromise.resolve(requestOptions(options)).then((config) => {
    if (onStream) config.Stream = sampleID()
    const request = Client.Request(
      method.toUpperCase(),
      transformRequestUrl(url),
      requestHeaders(headers),
      encodeBody(body, headers),
      config,
    )
    const stream = onStream ? listenToStream(config.Stream, onStream) : undefined
    return call(request).then(
      (response) => {
        const contentType = response.headers?.['Content-Type']?.[0] ?? ''
        stream?.finish(contentType.toLowerCase().includes('text/event-stream'))
        return transformResponse<T>(response, autoTransformBody && config.Mode !== 'Binary')
      },
      (error) => {
        stream?.finish(false)
        throw error
      },
    )
  })
  return trackCancel(options.CancelId, promise)
}

const requestWithBody = (method: App.RequestMethod) => {
  return <T = any>(
    url: string,
    headers: Headers = {},
    body: unknown = '',
    options: Options = {},
  ) => {
    return Requests<T>({ method, url, headers, body, options })
  }
}

const requestWithoutBody = (method: App.RequestMethod) => {
  return <T = any>(url: string, headers: Headers = {}, options: Options = {}) => {
    return Requests<T>({ method, url, headers, options })
  }
}

export const HttpGet = requestWithoutBody(RequestMethod.Get)
export const HttpHead = requestWithoutBody(RequestMethod.Head)
export const HttpDelete = requestWithoutBody(RequestMethod.Delete)
export const HttpPut = requestWithBody(RequestMethod.Put)
export const HttpPost = requestWithBody(RequestMethod.Post)
export const HttpPatch = requestWithBody(RequestMethod.Patch)

export const HttpCancel = async (cancelId: string) => {
  const group = cancellableRequests.get(cancelId)
  if (!group) return
  cancellableRequests.delete(cancelId)
  await Promise.all([...group].map((promise) => promise.cancel()))
}

function transfer(action: 'Download' | 'Upload', defaultMethod: App.RequestMethod) {
  return (
    url: string,
    path: string,
    headers: Headers = {},
    progress?: (progress: number, total: number) => void,
    { Method = defaultMethod, ...options }: TransferOptions = {},
  ) => {
    const promise = CancellablePromise.resolve(requestOptions(options, 20 * 60)).then((config) => {
      const event = progress ? sampleID() : ''
      const request = Client[action](
        Method,
        transformRequestUrl(url),
        path,
        requestHeaders(headers),
        event,
        config,
      )
      const off =
        progress && Events.On(event, ({ data }: { data: [number, number] }) => progress(...data))
      return call(request)
        .then((response) => {
          if (action === 'Download')
            return transformResponse({ ...response, body: 'Success' }, false)
          return transformResponse(response, config.Mode !== 'Binary')
        })
        .finally(off)
    })
    return trackCancel(options.CancelId, promise)
  }
}

export const Download = transfer('Download', RequestMethod.Get)
export const Upload = transfer('Upload', RequestMethod.Post)

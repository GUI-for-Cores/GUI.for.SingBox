import type { CancellablePromise } from '@wailsio/runtime'

export type DataMode = 'Binary' | 'Text'

// Keep Wails cancellation on the promise chain. Plugins expect Go errors as strings.
export function call<T>(promise: CancellablePromise<T>) {
  return promise.catch((error: unknown) => {
    if (error instanceof Error && error.name === 'RuntimeError') throw error.message
    throw error
  })
}

export function operation(promise: CancellablePromise<void>) {
  return call(promise).then(() => 'Success')
}

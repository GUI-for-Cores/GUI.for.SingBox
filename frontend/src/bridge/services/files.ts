import { Service as Files, type Options } from '@bindings/guiforcores/internal/files'

import { call, operation, type DataMode } from '../compat'

type IOOptions = Partial<Options> & { Mode?: DataMode }

const fileOptions = (options: IOOptions = {}): Options => ({ Mode: 'Text', Range: '', ...options })

export const WriteFile = (path: string, content: string, options?: IOOptions) => {
  return operation(Files.WriteFile(path, content, fileOptions(options)))
}

export const ReadFile = (path: string, options?: IOOptions) => {
  return call(Files.ReadFile(path, fileOptions(options)))
}

export const MoveFile = (source: string, target: string) => {
  return operation(Files.MoveFile(source, target))
}

export const RemoveFile = (path: string) => operation(Files.RemoveFile(path))

export const CopyFile = (source: string, target: string) => {
  return operation(Files.CopyFile(source, target))
}

export const FileExists = (path: string) => call(Files.FileExists(path))
export const FileSHA256 = (path: string) => call(Files.FileSHA256(path))
export const AbsolutePath = (path: string) => call(Files.AbsolutePath(path))

export const Chmod = async (path: string, mode: number | string) => {
  const value = typeof mode === 'string' ? parseInt(mode.replace(/^0o/i, ''), 8) : mode
  if (!Number.isInteger(value) || value < 0) {
    throw new Error(`Invalid mode: ${mode}`)
  }
  return operation(Files.Chmod(path, value))
}

export const MakeDir = (path: string) => operation(Files.MakeDir(path))

export const ReadDir = (path: string) => call(Files.ReadDir(path)).then((items) => items ?? [])

export const OpenDir = (path: string) => operation(Files.OpenDir(path))
export const OpenURI = (uri: string) => operation(Files.OpenURI(uri))

export const UnzipZIPFile = (path: string, output: string) => {
  return operation(Files.UnzipZIPFile(path, output))
}

export const UnzipGZFile = (path: string, output: string) => {
  return operation(Files.UnzipGZFile(path, output))
}

export const UnzipTarGZFile = (path: string, output: string) => {
  return operation(Files.UnzipTarGZFile(path, output))
}

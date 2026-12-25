import * as Bridge from '@wails/go/bridge/App'

interface IOOptions {
  Mode?: 'Binary' | 'Text'
  Range?: string
}

export const WriteFile = async (path: string, content: string, options: IOOptions = {}) => {
  const { flag, data } = await Bridge.WriteFile(path, content, {
    Mode: 'Text',
    Range: '',
    ...options,
  })
  if (!flag) {
    throw data
  }
  return data
}

export const ReadFile = async (path: string, options: IOOptions = {}) => {
  const { flag, data } = await Bridge.ReadFile(path, { Mode: 'Text', Range: '', ...options })
  if (!flag) {
    throw data
  }
  return data
}

export const MoveFile = async (source: string, target: string) => {
  const { flag, data } = await Bridge.MoveFile(source, target)
  if (!flag) {
    throw data
  }
  return data
}

export const RemoveFile = async (path: string) => {
  const { flag, data } = await Bridge.RemoveFile(path)
  if (!flag) {
    throw data
  }
  return data
}

export const CopyFile = async (source: string, target: string) => {
  const { flag, data } = await Bridge.CopyFile(source, target)
  if (!flag) {
    throw data
  }
  return data
}

export const FileExists = async (path: string) => {
  const { flag, data } = await Bridge.FileExists(path)
  if (!flag) {
    throw data
  }
  return data === 'true'
}

export const FileSHA256 = async (path: string) => {
  const { flag, data } = await Bridge.FileSHA256(path)
  if (!flag) {
    throw data
  }
  return data
}

export const AbsolutePath = async (path: string) => {
  const { flag, data } = await Bridge.AbsolutePath(path)
  if (!flag) {
    throw data
  }
  return data
}

export const Chmod = async (path: string, mode: number | string) => {
  const _mode = typeof mode === 'string' ? parseInt(mode.replace(/^0o/i, ''), 8) : mode
  if (!Number.isInteger(_mode) || _mode < 0) {
    throw new Error(`Invalid mode: ${mode}`)
  }
  const { flag, data } = await Bridge.Chmod(path, _mode)
  if (!flag) {
    throw data
  }
  return data
}

export const MakeDir = async (path: string) => {
  const { flag, data } = await Bridge.MakeDir(path)
  if (!flag) {
    throw data
  }
  return data
}

export const ReadDir = async (path: string) => {
  const { flag, data } = await Bridge.ReadDir(path)
  if (!flag) {
    throw data
  }
  return data
    .split('|')
    .filter((v) => v)
    .map((v) => {
      const [name, size, isDir] = v.split(',') as [string, string, string]
      return { name, size: Number(size), isDir: isDir === 'true' }
    })
}

export const OpenDir = async (path: string) => {
  const { flag, data } = await Bridge.OpenDir(path)
  if (!flag) {
    throw data
  }
  return data
}

export const OpenURI = async (uri: string) => {
  const { flag, data } = await Bridge.OpenURI(uri)
  if (!flag) {
    throw data
  }
  return data
}

export const UnzipZIPFile = async (path: string, output: string) => {
  const { flag, data } = await Bridge.UnzipZIPFile(path, output)
  if (!flag) {
    throw data
  }
  return data
}

export const UnzipGZFile = async (path: string, output: string) => {
  const { flag, data } = await Bridge.UnzipGZFile(path, output)
  if (!flag) {
    throw data
  }
  return data
}

export const UnzipTarGZFile = async (path: string, output: string) => {
  const { flag, data } = await Bridge.UnzipTarGZFile(path, output)
  if (!flag) {
    throw data
  }
  return data
}

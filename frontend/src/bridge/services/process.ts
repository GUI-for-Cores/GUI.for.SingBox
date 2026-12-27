import { Events } from '@wailsio/runtime'

import { Runner, type Options } from '@bindings/guiforcores/internal/process'

import { sampleID } from '@/utils/others'

import { call, operation } from '../compat'

// Plugins also use the lower-case option names.
type ExecOptions = Partial<Options> & {
  env?: Options['Env']
  stopOutputKeyword?: string
}

const processOptions = (options: ExecOptions): Options => {
  return {
    PidFile: options.PidFile ?? '',
    LogFile: options.LogFile ?? '',
    Env: options.Env ?? options.env ?? {},
    StopOutputKeyword: options.StopOutputKeyword ?? options.stopOutputKeyword ?? '',
    WorkingDirectory: options.WorkingDirectory ?? '',
  }
}

export const Exec = (path: string, args: string[] = [], options: ExecOptions = {}) => {
  return call(Runner.Run(path, args, processOptions(options)))
}

export const ExecBackground = async (
  path: string,
  args: string[] = [],
  onOut?: (out: string) => void,
  onEnd?: (out: string) => void,
  options: ExecOptions = {},
) => {
  const outEvent = onOut ? sampleID() : ''
  const endEvent = onEnd || onOut ? sampleID() : ''

  // A short-lived process can finish before Start resolves.
  const offOut = onOut && Events.On(outEvent, ({ data }: { data: string }) => onOut(data))
  const offEnd = endEvent
    ? Events.Once(endEvent, ({ data }: { data: string | null }) => {
        offOut?.()
        onEnd?.(data ?? '')
      })
    : undefined
  try {
    return await call(Runner.Start(path, args, outEvent, endEvent, processOptions(options)))
  } catch (error) {
    offOut?.()
    offEnd?.()
    throw error
  }
}

export const ProcessInfo = (pid: number) => call(Runner.ProcessInfo(pid))
export const ProcessMemory = (pid: number) => call(Runner.ProcessMemory(pid))

export const KillProcess = (pid: number, timeout = 10) => {
  return operation(Runner.KillProcess(pid, timeout))
}

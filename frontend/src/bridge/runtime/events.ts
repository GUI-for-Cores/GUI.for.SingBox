import { Events } from '@wailsio/runtime'

export const EventsOn = (name: string, callback: (...args: any[]) => void) => {
  return Events.On(name, ({ data }) => (data == null ? callback() : callback(data)))
}

export const EventsOnce = (name: string, callback: (...args: any[]) => void) => {
  return Events.Once(name, ({ data }) => (data == null ? callback() : callback(data)))
}

export const EventsOff = Events.Off
export const EventsOffAll = Events.OffAll

export const EventsEmit = (name: string, ...data: any[]) => {
  if (data.length === 0) return Events.Emit(name)
  return Events.Emit(name, data.length === 1 ? data[0] : data)
}

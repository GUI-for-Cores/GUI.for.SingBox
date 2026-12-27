import type {
  NotificationCategory,
  NotificationOptions,
} from '@bindings/github.com/wailsapp/wails/v3/pkg/services/notifications'
import { Service as Notifications } from '@bindings/guiforcores/internal/notifications'

import { sampleID } from '@/utils/others'

import { call } from '../compat'

export type {
  NotificationAction,
  NotificationCategory,
  NotificationOptions,
} from '@bindings/github.com/wailsapp/wails/v3/pkg/services/notifications'

export const InitializeNotifications = () => call(Notifications.InitializeNotifications())
export const CleanupNotifications = () => call(Notifications.CleanupNotifications())
export const IsNotificationAvailable = () => call(Notifications.IsNotificationAvailable())

export const RequestNotificationAuthorization = () => {
  return call(Notifications.RequestNotificationAuthorization())
}

export const CheckNotificationAuthorization = () => {
  return call(Notifications.CheckNotificationAuthorization())
}

export const SendNotification = (options: NotificationOptions) => {
  return call(Notifications.SendNotification(options))
}

export const SendNotificationWithActions = (options: NotificationOptions) => {
  return call(Notifications.SendNotificationWithActions(options))
}

export const UpdateNotification = (options: NotificationOptions) => {
  return call(Notifications.UpdateNotification(options))
}

export const RegisterNotificationCategory = (category: NotificationCategory) => {
  return call(Notifications.RegisterNotificationCategory(category))
}

export const RemoveNotificationCategory = (categoryID: string) => {
  return call(Notifications.RemoveNotificationCategory(categoryID))
}

export const RemoveAllPendingNotifications = () => {
  return call(Notifications.RemoveAllPendingNotifications())
}

export const RemovePendingNotification = (identifier: string) => {
  return call(Notifications.RemovePendingNotification(identifier))
}

export const RemoveAllDeliveredNotifications = () => {
  return call(Notifications.RemoveAllDeliveredNotifications())
}

export const RemoveDeliveredNotification = (identifier: string) => {
  return call(Notifications.RemoveDeliveredNotification(identifier))
}

export const RemoveNotification = (identifier: string) => {
  return call(Notifications.RemoveNotification(identifier))
}

export const Notify = async (title: string, body: string) => {
  if (!(await IsNotificationAvailable())) {
    throw new Error('Notifications not available on this platform')
  }
  const authorized = await RequestNotificationAuthorization()
  if (!authorized) {
    throw new Error('Notification authorization denied')
  }
  await SendNotification({ id: sampleID(), title, body })
}

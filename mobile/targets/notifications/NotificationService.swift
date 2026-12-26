import PushEnvelope
import UserNotifications

/// Opens a push before the phone shows it. One it can't open, or not in
/// time, shows the plain line it came with.
class NotificationService: UNNotificationServiceExtension {
  private var deliver: ((UNNotificationContent) -> Void)?
  private var plain: UNNotificationContent?

  override func didReceive(
    _ request: UNNotificationRequest, withContentHandler contentHandler: @escaping (UNNotificationContent) -> Void
  ) {
    deliver = contentHandler
    plain = request.content
    guard let content = request.content.mutableCopy() as? UNMutableNotificationContent,
      let notice = PushKeys.open(request.content.userInfo, for: .notifications),
      let title = notice["title"] as? String
    else {
      contentHandler(request.content)
      return
    }
    content.title = title
    content.body = notice["body"] as? String ?? ""
    // expo-notifications hands "body" to the app when the person taps.
    content.userInfo = ["body": ["url": notice["url"] as? String ?? ""]]
    contentHandler(content)
  }

  override func serviceExtensionTimeWillExpire() {
    if let deliver, let plain {
      deliver(plain)
    }
  }
}

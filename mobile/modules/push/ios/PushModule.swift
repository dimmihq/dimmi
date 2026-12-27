import ExpoCallKitTelecom
import ExpoModulesCore
import PushEnvelope

/// The phone's push keys, for JavaScript to register with a server.
public class PushModule: Module {
  public func definition() -> ModuleDefinition {
    Name("DimmiPush")

    // The simulator has no call screen of its own.
    Constant("rings") {
      #if targetEnvironment(simulator)
        return false
      #else
        return true
      #endif
    }

    AsyncFunction("keys") { (purpose: String) -> [String: String] in
      let keys = try PushKeys.findOrMake(PushKeys.Purpose(rawValue: purpose) ?? .notifications)
      return ["p256dh": keys.p256dh, "auth": keys.auth]
    }

    AsyncFunction("forget") {
      PushKeys.forget()
    }
  }
}

/// Opens a call's push before the phone rings for it. This has to be in
/// place before the app has finished launching: a push can be what
/// launched it.
public class PushAppDelegate: ExpoAppDelegateSubscriber {
  public func application(
    _ application: UIApplication,
    didFinishLaunchingWithOptions launchOptions: [UIApplication.LaunchOptionsKey: Any]? = nil
  ) -> Bool {
    IncomingCallPayload.open = { payload in
      PushKeys.open(payload, for: .calls).flatMap(Self.incoming) ?? payload
    }
    return true
  }

  /// The call as the phone's call screen takes it.
  private static func incoming(_ call: [String: Any]) -> [AnyHashable: Any]? {
    guard let id = call["call_id"] as? String, let conversation = call["conversation_id"] as? String else {
      return nil
    }
    let visitor = call["visitor"] as? String ?? ""
    return [
      "incomingCall": [
        "eventId": id,
        "serverCallId": id,
        "caller": ["id": conversation, "displayName": visitor.isEmpty ? "A visitor" : visitor],
        "supportsHolding": false,
        "supportsDTMF": false,
        "metadata": call,
      ] as [String: Any]
    ]
  }
}

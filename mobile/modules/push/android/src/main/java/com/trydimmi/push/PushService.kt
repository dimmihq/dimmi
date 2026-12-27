package com.trydimmi.push

import android.os.Handler
import android.os.Looper
import android.util.Base64
import android.util.Log
import com.google.firebase.messaging.RemoteMessage
import expo.modules.callkittelecom.managers.CallManager
import expo.modules.callkittelecom.managers.VoIPPushManager
import expo.modules.callkittelecom.models.IncomingCallEvent
import expo.modules.notifications.service.ExpoFirebaseMessagingService
import org.json.JSONObject

/**
 * Takes the pushes dimmi's relay passes on. Which keys open one says what it is: a call rings the
 * phone, anything else becomes a notification.
 */
class PushService : ExpoFirebaseMessagingService() {
  override fun onMessageReceived(remoteMessage: RemoteMessage) {
    val sealed = remoteMessage.data["dimmi"] ?: return super.onMessageReceived(remoteMessage)
    val message = runCatching { Base64.decode(sealed, Base64.DEFAULT) }.getOrNull() ?: return
    val call = open("calls", message)
    if (call != null) {
      Handler(Looper.getMainLooper()).post { ring(call) }
      return
    }
    open("notifications", message)?.let { super.onMessageReceived(notice(it)) }
  }

  override fun onNewToken(token: String) {
    VoIPPushManager.updateToken(token)
    super.onNewToken(token)
  }

  private fun open(purpose: String, message: ByteArray): JSONObject? = runCatching {
    PushKeys.find(this, purpose)?.open(message)?.let { JSONObject(String(it)) }
  }.getOrNull()

  /** The notification in the fields expo-notifications shows. */
  private fun notice(push: JSONObject): RemoteMessage =
    RemoteMessage.Builder("dimmi")
      .addData("title", push.optString("title"))
      .addData("message", push.optString("body"))
      .addData("channelId", "inbox")
      .addData("body", JSONObject().put("url", push.optString("url")).toString())
      .apply { push.optString("tag").takeIf { it.isNotEmpty() }?.let { addData("tag", it) } }
      .build()

  private fun ring(call: JSONObject) {
    val id = call.optString("call_id")
    val event = IncomingCallEvent.fromPayload(
      mapOf(
        "incomingCall" to mapOf(
          "eventId" to id,
          "serverCallId" to id,
          "caller" to mapOf(
            "id" to call.optString("conversation_id"),
            "displayName" to call.optString("visitor").ifEmpty { "A visitor" },
          ),
          "supportsHolding" to false,
          "supportsDTMF" to false,
          "metadata" to call.keys().asSequence().associateWith { call.optString(it) },
        ),
      ),
    ) ?: return
    try {
      CallManager.shared.initialize(applicationContext)
      CallManager.shared.reportIncomingCall(event)
    } catch (error: IllegalStateException) {
      Log.d("DimmiPush", "The call rings already: ${error.message}")
    }
  }
}

package com.trydimmi.push

import expo.modules.kotlin.exception.Exceptions
import expo.modules.kotlin.modules.Module
import expo.modules.kotlin.modules.ModuleDefinition

/** The phone's push keys, for JavaScript to register with a server. */
class PushModule : Module() {
  private val context get() = appContext.reactContext ?: throw Exceptions.ReactContextLost()

  override fun definition() = ModuleDefinition {
    Name("DimmiPush")

    Constant("rings") { true }

    AsyncFunction("keys") { purpose: String ->
      val keys = PushKeys.findOrMake(context, purpose)
      mapOf("p256dh" to keys.p256dh, "auth" to keys.auth)
    }

    AsyncFunction("forget") { PushKeys.forget(context) }
  }
}

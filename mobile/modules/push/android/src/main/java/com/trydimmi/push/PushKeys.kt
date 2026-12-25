package com.trydimmi.push

import android.content.Context
import android.util.Base64
import java.math.BigInteger
import java.security.KeyFactory
import java.security.KeyPairGenerator
import java.security.SecureRandom
import java.security.interfaces.ECPrivateKey
import java.security.interfaces.ECPublicKey
import java.security.spec.ECGenParameterSpec
import java.security.spec.ECPoint
import java.security.spec.ECPublicKeySpec
import java.security.spec.PKCS8EncodedKeySpec
import javax.crypto.Cipher
import javax.crypto.KeyAgreement
import javax.crypto.Mac
import javax.crypto.spec.GCMParameterSpec
import javax.crypto.spec.SecretKeySpec

/**
 * The keys a server encrypts this phone's pushes for, and opening what comes. A push is a web push
 * message (RFC 8291): one record, sealed with AES-128-GCM for a P-256 key only this phone has. The
 * app has one pair for each purpose: notifications and calls.
 */
class PushKeys private constructor(
  private val key: ECPrivateKey,
  private val point: ByteArray,
  private val secret: ByteArray,
) {
  val p256dh: String get() = encode(point)
  val auth: String get() = encode(secret)

  /** Opens a push sealed for these keys, or gives null for any other. */
  fun open(message: ByteArray): ByteArray? = runCatching {
    require(message.size >= HEADER + 17 && message[20].toInt() == POINT)
    val salt = message.copyOfRange(0, 16)
    val sender = message.copyOfRange(21, HEADER)
    val theirs = KeyFactory.getInstance("EC").generatePublic(
      ECPublicKeySpec(
        ECPoint(BigInteger(1, sender.copyOfRange(1, 33)), BigInteger(1, sender.copyOfRange(33, POINT))),
        key.params,
      ),
    )
    val shared = KeyAgreement.getInstance("ECDH").run {
      init(key)
      doPhase(theirs, true)
      generateSecret()
    }
    val agreed = derive(secret, shared, "WebPush: info\u0000".toByteArray() + point + sender, 32)
    val content = derive(salt, agreed, "Content-Encoding: aes128gcm\u0000".toByteArray(), 16)
    val nonce = derive(salt, agreed, "Content-Encoding: nonce\u0000".toByteArray(), 12)
    val padded = Cipher.getInstance("AES/GCM/NoPadding").run {
      init(Cipher.DECRYPT_MODE, SecretKeySpec(content, "AES"), GCMParameterSpec(128, nonce))
      doFinal(message, HEADER, message.size - HEADER)
    }
    val end = padded.indexOfLast { it.toInt() != 0 }
    require(end >= 0 && padded[end].toInt() == 2)
    padded.copyOf(end)
  }.getOrNull()

  companion object {
    private const val POINT = 65
    private const val HEADER = 21 + POINT
    private const val FLAGS = Base64.URL_SAFE or Base64.NO_PADDING or Base64.NO_WRAP

    private fun store(context: Context) = context.getSharedPreferences("dimmi.push", Context.MODE_PRIVATE)

    fun find(context: Context, purpose: String): PushKeys? = runCatching {
      val (key, point, secret) = store(context).getString(purpose, null)?.split(".")?.map(::decode) ?: return null
      val private = KeyFactory.getInstance("EC").generatePrivate(PKCS8EncodedKeySpec(key)) as ECPrivateKey
      PushKeys(private, point, secret)
    }.getOrNull()

    fun findOrMake(context: Context, purpose: String): PushKeys {
      find(context, purpose)?.let { return it }
      val pair = KeyPairGenerator.getInstance("EC").run {
        initialize(ECGenParameterSpec("secp256r1"))
        generateKeyPair()
      }
      val public = (pair.public as ECPublicKey).w
      val point = byteArrayOf(4) + fixed(public.affineX) + fixed(public.affineY)
      val secret = ByteArray(16).also(SecureRandom()::nextBytes)
      store(context).edit()
        .putString(purpose, listOf(pair.private.encoded, point, secret).joinToString(".", transform = ::encode))
        .commit()
      return PushKeys(pair.private as ECPrivateKey, point, secret)
    }

    fun forget(context: Context) {
      store(context).edit().clear().commit()
    }

    /** The number as exactly 32 bytes. */
    private fun fixed(number: BigInteger): ByteArray {
      val bytes = number.toByteArray().takeLast(32).toByteArray()
      return ByteArray(32 - bytes.size) + bytes
    }

    /** HKDF with SHA-256, for at most one block of output. */
    private fun derive(salt: ByteArray, input: ByteArray, info: ByteArray, size: Int): ByteArray =
      hmac(hmac(salt, input), info + 1).copyOf(size)

    private fun hmac(key: ByteArray, data: ByteArray): ByteArray = Mac.getInstance("HmacSHA256").run {
      init(SecretKeySpec(key, "HmacSHA256"))
      doFinal(data)
    }

    private fun encode(bytes: ByteArray): String = Base64.encodeToString(bytes, FLAGS)

    private fun decode(text: String): ByteArray = Base64.decode(text, FLAGS)
  }
}

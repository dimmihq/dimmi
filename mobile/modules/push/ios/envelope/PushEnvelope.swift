// The keys a server encrypts this phone's pushes for, and opening what
// comes. A push is a web push message (RFC 8291): one record, sealed with
// AES-128-GCM for a P-256 key only this phone has. The keys live in the
// keychain group the app and its notification extension share.

import CryptoKit
import Foundation
import Security

public struct PushKeys {
  /// One pair for each kind of push the phone takes.
  public enum Purpose: String, CaseIterable {
    case notifications
    case calls
  }

  public enum Trouble: Error {
    case keychain(OSStatus)
  }

  private static let group = "group.com.trydimmi.app"
  private static let service = "dimmi.push"

  private let key: P256.KeyAgreement.PrivateKey
  private let secret: Data

  /// The public key and the shared secret, as a browser gives them.
  public var p256dh: String { Self.base64url(key.publicKey.x963Representation) }
  public var auth: String { Self.base64url(secret) }

  private init() {
    key = P256.KeyAgreement.PrivateKey()
    secret = SymmetricKey(size: .bits128).withUnsafeBytes { Data($0) }
  }

  private init?(stored: Data) {
    guard stored.count == 48,
      let key = try? P256.KeyAgreement.PrivateKey(rawRepresentation: stored.prefix(32))
    else { return nil }
    self.key = key
    secret = Data(stored.suffix(16))
  }

  private static func item(_ purpose: Purpose) -> [CFString: Any] {
    [
      kSecClass: kSecClassGenericPassword,
      kSecAttrService: service,
      kSecAttrAccount: purpose.rawValue,
      kSecAttrAccessGroup: group,
    ]
  }

  public static func find(_ purpose: Purpose) -> PushKeys? {
    var query = item(purpose)
    query[kSecReturnData] = true
    var found: CFTypeRef?
    guard SecItemCopyMatching(query as CFDictionary, &found) == errSecSuccess, let stored = found as? Data else {
      return nil
    }
    return PushKeys(stored: stored)
  }

  public static func findOrMake(_ purpose: Purpose) throws -> PushKeys {
    if let known = find(purpose) {
      return known
    }
    let made = PushKeys()
    SecItemDelete(item(purpose) as CFDictionary)
    var attributes = item(purpose)
    attributes[kSecValueData] = made.key.rawRepresentation + made.secret
    // A push can come while the phone is locked.
    attributes[kSecAttrAccessible] = kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly
    let status = SecItemAdd(attributes as CFDictionary, nil)
    guard status == errSecSuccess else {
      throw Trouble.keychain(status)
    }
    return made
  }

  public static func forget() {
    for purpose in Purpose.allCases {
      SecItemDelete(item(purpose) as CFDictionary)
    }
  }

  /// Opens a push sealed for these keys: salt, record size, the sender's
  /// key and the record itself.
  public func open(_ message: Data) -> Data? {
    let bytes = [UInt8](message)
    guard bytes.count > 21, bytes[20] == 65, bytes.count >= 21 + 65 + 17 else {
      return nil
    }
    let salt = Data(bytes[0..<16])
    let sender = Data(bytes[21..<86])
    let record = Data(bytes[86...])
    guard let theirs = try? P256.KeyAgreement.PublicKey(x963Representation: sender),
      let shared = try? key.sharedSecretFromKeyAgreement(with: theirs)
    else { return nil }

    let agreed = shared.hkdfDerivedSymmetricKey(
      using: SHA256.self, salt: secret,
      sharedInfo: Data("WebPush: info\0".utf8) + key.publicKey.x963Representation + sender,
      outputByteCount: 32)
    let content = HKDF<SHA256>.deriveKey(
      inputKeyMaterial: agreed, salt: salt, info: Data("Content-Encoding: aes128gcm\0".utf8), outputByteCount: 16)
    let nonce = HKDF<SHA256>.deriveKey(
      inputKeyMaterial: agreed, salt: salt, info: Data("Content-Encoding: nonce\0".utf8), outputByteCount: 12
    ).withUnsafeBytes { Data($0) }

    guard let box = try? AES.GCM.SealedBox(combined: nonce + record),
      let padded = try? AES.GCM.open(box, using: content),
      let end = padded.lastIndex(where: { $0 != 0 }), padded[end] == 2
    else { return nil }
    return Data(padded[padded.startIndex..<end])
  }

  /// Opens what dimmi's relay put in a push, as the JSON object it holds.
  public static func open(_ userInfo: [AnyHashable: Any], for purpose: Purpose) -> [String: Any]? {
    guard let sealed = userInfo["dimmi"] as? String, let message = Data(base64Encoded: sealed),
      let plain = find(purpose)?.open(message)
    else { return nil }
    return (try? JSONSerialization.jsonObject(with: plain)) as? [String: Any]
  }

  private static func base64url(_ data: Data) -> String {
    data.base64EncodedString()
      .replacingOccurrences(of: "+", with: "-")
      .replacingOccurrences(of: "/", with: "_")
      .replacingOccurrences(of: "=", with: "")
  }
}

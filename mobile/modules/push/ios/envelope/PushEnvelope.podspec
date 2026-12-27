# On its own, so the notification extension can use it without React Native.
Pod::Spec.new do |s|
  s.name = "PushEnvelope"
  s.version = "1.0.0"
  s.summary = "Opens the pushes a dimmi server encrypts for this phone"
  s.homepage = "https://trydimmi.com"
  s.license = "MIT"
  s.author = "dimmi"
  s.source = { git: "https://github.com/dimmihq/dimmi.git" }
  s.platforms = { ios: "16.4" }
  s.swift_version = "5.9"
  s.static_framework = true
  s.source_files = "*.swift"
  s.frameworks = "CryptoKit", "Security"
  s.pod_target_xcconfig = { "DEFINES_MODULE" => "YES", "APPLICATION_EXTENSION_API_ONLY" => "YES" }
end

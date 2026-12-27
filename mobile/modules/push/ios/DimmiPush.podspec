Pod::Spec.new do |s|
  s.name = "DimmiPush"
  s.version = "1.0.0"
  s.summary = "The phone's push keys, and calls opened before they ring"
  s.homepage = "https://trydimmi.com"
  s.license = "MIT"
  s.author = "dimmi"
  s.source = { git: "https://github.com/dimmihq/dimmi.git" }
  s.platforms = { ios: "16.4" }
  s.swift_version = "5.9"
  s.static_framework = true
  s.source_files = "*.swift"
  s.dependency "ExpoModulesCore"
  s.dependency "ExpoCallKitTelecom"
  s.dependency "PushEnvelope"
  s.pod_target_xcconfig = { "DEFINES_MODULE" => "YES" }
end

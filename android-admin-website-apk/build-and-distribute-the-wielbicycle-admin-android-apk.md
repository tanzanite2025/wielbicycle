# Build and distribute the Wielbicycle admin Android APK

The Android app opens the existing Vue admin site at `https://admin.wielbicycle.com` through a Trusted Web Activity. The APK does not contain a second admin interface or business database.

The package name is `com.wielbicycle.admin`. Debug builds append `.preview`.

Build a local debug APK from this directory with `./gradlew.bat assembleDebug`.

The GitHub Actions release workflow is manual. It requires these repository secrets:

- `ANDROID_RELEASE_KEYSTORE_BASE64`
- `ANDROID_RELEASE_KEYSTORE_PASSWORD`
- `ANDROID_RELEASE_KEY_ALIAS`
- `ANDROID_RELEASE_KEY_PASSWORD`

Create and back up a Wielbicycle signing key before using the release workflow. The Android App Links file must be served from `https://admin.wielbicycle.com/.well-known/assetlinks.json` and contain the `com.wielbicycle.admin` package name and the release signing certificate fingerprint. The existing Learn.gripe signing key and Android package belong to its separate app. The local assetlinks.json contains an empty association list until the Wielbicycle release signing certificate fingerprint is configured.

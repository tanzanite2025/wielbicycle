# Wielbicycle 管理后台 APK 初始状态和发布步骤说明

APK 通过 Android Trusted Web Activity 打开现有 Vue 管理后台 `https://admin.wielbicycle.com`。业务页面、接口、权限和数据继续由 Wielbicycle 的 Web 后台负责。

正式包名为 `com.wielbicycle.admin`，调试包会追加 `.preview`。此仓库尚未配置 Wielbicycle 独立的正式签名密钥，也没有发布 Android App Links 文件。

在本目录运行 `./gradlew.bat assembleDebug` 可以构建本机调试包。GitHub Actions 正式发布工作流需要单独配置以下 repository secrets：

- `ANDROID_RELEASE_KEYSTORE_BASE64`
- `ANDROID_RELEASE_KEYSTORE_PASSWORD`
- `ANDROID_RELEASE_KEY_ALIAS`
- `ANDROID_RELEASE_KEY_PASSWORD`

启用全屏 Trusted Web Activity 前，`https://admin.wielbicycle.com/.well-known/assetlinks.json` 必须返回 `com.wielbicycle.admin` 和对应正式签名证书 SHA-256 指纹。Learn.gripe 的 APK 包名与签名密钥由其独立仓库管理。本地 assetlinks.json 当前为空关联列表，正式发布时需填入 Wielbicycle 的包名与正式签名证书指纹。

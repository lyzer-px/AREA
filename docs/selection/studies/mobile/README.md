# Mobile technology selection

| | |
|---|---|
| **Status** | Decided - evidence not collected, scoring not done |
| **Last updated** | 2026-12-01 |
| **Owner** | Edouard |
| **Constraints** | [constraints](../../../requirements/constraints.md) |
| **Criteria** | [mobile](../../criteria/mobile.md) |
| **Decision** | [ADR 0006](../../../decisions/0006-flutter-mobile-client.md) |

The mobile client is decided: Flutter, native for Android and iOS. iOS is built from day 1, alongside Android. This page records the choice and the evidence still to collect.

## Criteria

| Criterion | What we check |
| --- | --- |
| Performance | Start-up time, and scrolling in the workflow list and the run history. |
| Easy to write | How quickly the team builds the screens the subject requires. |
| Well documented | Quality of the official docs and of the packages the client needs. |
| Security | Required by the subject. Secure storage of the session token, and dependency scanning. |

## Scope

The mobile client lists, enables, disables, and monitors workflows. Building workflows is out of scope. The team builds the Android and iOS apps from the same code, from day 1.

## Options

Only Flutter has been discussed so far. The native alternative to compare is two separate apps.

| Option | Strength | Weakness |
| --- | --- | --- |
| Flutter (chosen) | One Dart code base builds native Android and iOS apps. Same language as the Flutter Web option. | iOS builds need macOS and Xcode (to verify in CI). |
| Two native apps: Kotlin for Android, Swift for iOS | Full access to each platform's tools. | Two code bases, and every screen is written twice. |

## Decision

Flutter, native for Android and iOS.

- **One code base:** the same screens and logic for both platforms.
- **Language:** Dart. The web client is React on Next.js, so the UI is written twice ([ADR 0008](../../../decisions/0008-react-web-client.md)).

Trade-off: iOS builds depend on macOS, which affects the CI setup.

## Evidence

Not done yet. The planned proof of concept builds the login screen and the workflow list on Android and iOS. It then:

1. Measures the start-up time on each platform.
2. Records the time to write the screens.
3. Checks that an iOS build runs in CI.

Results are added to the table above.

## Libraries

- **Session token:** platform secure storage, through `flutter_secure_storage` (Keychain on iOS, Keystore on Android).
- **State:** Riverpod.
- **Tests:** `flutter_test`, and `mocktail` for fakes.
- **Lint:** `flutter analyze`, and `dart format --set-exit-if-changed`.

## Other frameworks compared

Moved from the [front-end study](../front-end/README.md) on 2026-12-04. The criteria, in order: performance, relevance to the project, and fit with the project's needs. No benchmark was measured for this section.

### Frameworks

| Framework | 1. Performance | 2. Relevance to the project | 3. Fit with the needs |
| --- | --- | --- | --- |
| Flutter, chosen | Impeller precompiles its shaders at build time, so they do not compile at runtime. Flutter 3.47 was released on 12 August 2026. | About 46 % developer adoption (secondary source). Dart is a language the web client does not use. | The client is generated from OpenAPI with dart-dio ([ADR 0012](../../../decisions/0012-generated-api-clients.md)). |
| React Native | The New Architecture is the only one since 0.82. Hermes V1 is the default engine since 0.84. Version 0.88 was released on 19 October 2026, with no user-facing breaking changes. | Shares TypeScript with the web client. | A TypeScript client could reuse the web client's generated types (to verify). |
| Kotlin Multiplatform with Compose Multiplatform | Officially supported by Google and stable for production. Compose for iOS is stable since 1.8.0 (May 2025). | Kotlin is the Android standard. | Shares business logic. The OpenAPI client is to verify. |
| .NET MAUI | CoreCLR is the runtime, with ReadyToRun and Native AOT as options. | C# and XAML. Support for MAUI 10 ends on 11 May 2027. | Needs C# skills. The generated client is to verify. |
| Ionic with Capacitor | Depends on the web view (analysis, not measured). | Reuses the web code. Capacitor 8.5 was released on 31 July 2026. | One web codebase for web and mobile, but the interface is less native. |

Points to watch:

- Capacitor 9 is in preparation. CocoaPods trunk becomes read-only on 2 December 2026, which affects iOS dependencies.
- The constraints of this page are not checked for the frameworks in this section.

### Reading

Flutter stays relevant, since it is chosen and the client is generated. React Native is the only option that reuses the web client's TypeScript. MAUI and Kotlin Multiplatform need another language. Ionic reuses the web code, with a less native interface.

### Sources

- Impeller: https://docs.flutter.dev/perf/impeller
- Flutter 3.47 release date: https://docs.flutter.dev/release/whats-new.html
- Flutter adoption, secondary: https://wearearch.com/blog/cross-platform-app-development
- React Native 0.82, New Architecture only: https://reactnative.dev/blog/2025/10/08/react-native-0.82
- React Native 0.84, Hermes V1: https://reactnative.dev/blog/tags/announcement
- React Native 0.88: https://reactnative.dev/blog/2026/10/19/react-native-0.88
- Kotlin Multiplatform, officially supported by Google: https://developer.android.com/kotlin/multiplatform
- Compose Multiplatform 1.8.0, iOS stable: https://blog.jetbrains.com/kotlin/2025/05/compose-multiplatform-1-8-0-released-compose-multiplatform-for-ios-is-stable-and-production-ready/
- .NET MAUI overview: https://learn.microsoft.com/dotnet/maui/what-is-maui
- .NET MAUI runtime, CoreCLR and AOT: https://www.syncfusion.com/webinars/build-modern-net-maui-apps-with-net-11/
- MAUI 10 support end, vendor page: https://capgo.app/de/alternatives/dotnet-maui/
- Capacitor 8.5: https://ionic.io/blog/capacitor-8-5-released
- Capacitor 9 and CocoaPods: https://ionic.io/blog/?p=6904

## Open points

- Measured results for the proof of concept, not done yet.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-11-29 | First version. Open points resolved. | Liam |
| 2026-11-30 | Web client reference updated to Next.js. | Liam |
| 2026-12-01 | Moved from `docs/study/mobile.md`. | Jean-Marc |
| 2026-12-04 | Mobile frameworks compared, moved from the front-end study. | Liam |

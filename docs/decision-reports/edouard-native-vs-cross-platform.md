# Native or cross-platform for the mobile client

| | |
|---|---|
| **Status** | Draft |
| **Last updated** | 2026-12-29 |
| **Owner** | Edouard Silvestre |
| **Requirement** | [D-07](../requirements/coverage.md#d-07), roadmap task [D5](../planning/roadmap.md#task-d5) |
| **Decision** | [ADR 0006](../decisions/0006-flutter-mobile-client.md) |
| **Sources** | [Mobile study](../selection/studies/mobile/README.md), [mobile criteria](../selection/criteria/mobile.md), [constraints](../requirements/constraints.md#5-mobile-client) |

## 1. Question

Should AREA have two native mobile apps, one for Android and one for iOS, or one cross-platform app? And why Flutter?

### What the mobile client must do

| ID | Constraint |
|---|---|
| [MO1](../requirements/constraints.md#mo1) | An installable Android app. iOS is a bonus |
| [MO2](../requirements/constraints.md#mo2) | The user sets the address of the server |
| [MO3](../requirements/constraints.md#mo3) | List the workflows, switch them on and off, and show what they did. No workflow is built on the phone |
| [MO4](../requirements/constraints.md#mo4) | WCAG 2 level AA, and two languages |
| [MO5](../requirements/constraints.md#mo5) | Local and Google sign-in work on the phone |
| [G4](../requirements/constraints.md#g4) | Clients and server are built in parallel by different members; the OpenAPI description is the contract between them |

### What the team brings

- One member owns the mobile client, and nobody in the team has shipped a mobile app ([mobile criteria](../selection/criteria/mobile.md#why-this-layer-is-weighted-toward-risk)).
- The mobile owner has shipped with React and Next.js, not with a mobile framework ([team constraints](../requirements/constraints.md#8-team-constraints)).
- The web client is React with Next.js, built by another member ([ADR 0013](../decisions/0013-nextjs-web-client.md)). The two clients share no code: the OpenAPI description is their contract.
- The MVP was due about four weeks after the start, and any new technology had to pay for itself before it ([S2](../requirements/constraints.md#s2), [S3](../requirements/constraints.md#s3)).

The app shows lists and a few forms. It plays no video and draws no animation. Raw speed is not what separates the options; the time to build it and to make it work on both platforms is.

## 2. Options

### 2.1 Three ways to build a mobile app

| Kind | How it works | What it would look like for AREA |
|---|---|---|
| **Native** | One app per platform, in the platform's own language and interface toolkit: Kotlin and Jetpack Compose on Android, Swift and SwiftUI on iOS | Two projects. The workflow list is written once in Kotlin and once in Swift |
| **Cross-platform** | One code base, compiled into a native app for each platform. Some frameworks drive the platform's own widgets (React Native). Others draw their own widgets (Flutter, Compose Multiplatform) | One project. The workflow list is written once, and the build produces an Android app and an iOS app |
| **Embedded web app** | A web page shown in a WebView, the browser component of the phone, inside a thin native shell (Ionic with Capacitor) | The Next.js screens, packaged in an app. The interface is HTML and CSS |

### 2.2 The options compared

Five options were looked at. The [mobile study](../selection/studies/mobile/README.md#other-frameworks-compared) gives the versions and sources. Nothing in this table was measured: it is an analysis of the documentation.

| | Kotlin and Swift | React Native | Kotlin Multiplatform | Flutter | Ionic with Capacitor |
|---|---|---|---|---|---|
| **Language** | Kotlin, then Swift | TypeScript | Kotlin | Dart | TypeScript, HTML, CSS |
| **Interface** | The platform's widgets | The platform's widgets, driven from JavaScript | Native widgets per platform, or Compose Multiplatform for both | Flutter draws its own widgets | A web page in a WebView |
| **Performance** | The reference | JavaScript runs on the Hermes engine; the widgets are native | Kotlin is compiled for each platform | Dart is compiled to machine code; the renderer, Impeller, compiles its shaders at build time | Depends on the WebView |
| **Development time** | Every screen written twice, in two languages | One code base, in the language of the web client | Shared logic; the interface is shared only with Compose Multiplatform | One code base, one new language | One code base, the web skills of the team |
| **Phone features** | Direct | Native modules, in Kotlin and Swift | Direct, through `expect` and `actual` declarations | Plugins, which hold the Kotlin and Swift code, or our own platform code | Capacitor plugins |
| **Accessibility** | The platform's widgets are accessible as they are | Native widgets, so the platform's accessibility | With Compose Multiplatform, its own semantics | Flutter builds a semantics tree and hands it to TalkBack and VoiceOver | Web accessibility (ARIA), inside the WebView |
| **Maintenance** | Two code bases, two sets of dependencies, two skills | npm packages plus native modules on both platforms | One language; Compose Multiplatform for iOS is stable since 1.8.0 (May 2025) | One code base; Flutter and its plugins are upgraded together | One code base; depends on the WebView of each phone |

.NET MAUI was also listed in the study. It was left out early: it needs C# and XAML, which nobody in the team uses.

### 2.3 Strengths and limits

| Option | Strength | Limit for AREA |
|---|---|---|
| Kotlin and Swift | Full access to each platform, and its own tools | Two apps for one owner: every screen and every test written twice. The iOS app would be a second project |
| React Native | Same language as the web client, TypeScript; native widgets | The two clients are built by different members and share no code by design, so the shared language helps less than it seems. Native modules still need Kotlin and Swift |
| Kotlin Multiplatform | Kotlin is the Android standard, and the logic is shared | Kotlin is new to the team. Sharing the interface needs Compose Multiplatform on top |
| Flutter | One code base and one interface for both platforms; hot reload while developing | Dart is a language nobody in the team knew. The widgets are drawn by Flutter, not by the platform. The app carries the Flutter engine |
| Ionic with Capacitor | Reuses web skills, and possibly web code | The interface is a web page: less native, and accessibility depends on the WebView |

## 3. Choice

**Flutter: one Dart code base, built into a native Android app and a native iOS app.** The team decided it at the Plan milestone ([ADR 0006](../decisions/0006-flutter-mobile-client.md), 2026-11-29). The study page names me as its owner, but Liam and Jean-Marc wrote its content. My part is the mobile client: I built the app on this decision, and took the decisions inside it ([section 6](#6-my-contribution)).

### Why

| Reason | What it means in AREA |
|---|---|
| One owner, one code base | Each screen, each rule and each test is written once. The hand-written Dart of the app is 896 lines in `mobile/lib/`, with 1 265 lines of tests in `mobile/test/`, for both platforms |
| Sharing code with the web is not a goal | Web and mobile are built by different members, and stay consistent through OpenAPI. The criterion "code sharing with web" was withdrawn for this reason ([MC7](../selection/criteria/mobile.md#mc7)). It was React Native's main advantage |
| A generated API client | OpenAPI Generator has a `dart-dio` generator ([ADR 0012](../decisions/0012-generated-api-clients.md)). The client in `mobile/api/` is generated from `server/openapi.yaml` and used without any change by hand |
| Phone features through plugins | Secure storage of the session token in the Android Keystore and the iOS Keychain comes from one plugin, `flutter_secure_storage`, with no Kotlin or Swift written by us ([MC4](../selection/criteria/mobile.md#mc4-security-and-mobile-login-weight-3)) |
| Accessibility exposed to the platform | Flutter hands its semantics tree to Android: the labels of the app reach Android's accessibility services, which TalkBack uses ([MC3](../selection/criteria/mobile.md#mc3-accessibility-weight-3)) |
| iOS for a small extra cost | The iOS app is built from the same code. Only the build machine differs |

### Trade-offs accepted

| Trade-off | Consequence |
|---|---|
| Dart was new | Learned while building the first screens |
| Flutter draws its own widgets | The app looks like Material Design on both platforms, not like a native iOS app. Cupertino widgets exist, and are not used |
| The app carries the Flutter engine | The release APK is 50.9 MB, because it holds the engine and the compiled app for three processor types ([section 5](#5-evidence)) |
| iOS needs macOS | The iOS build runs on a macOS runner in CI. No member has a Mac, so the iOS app has never been run |

## 4. How it works

### 4.1 One code base, two apps

```mermaid
flowchart LR
    code["mobile/lib/<br/>Dart code, no platform code"] --> aot["Dart compiled ahead of time<br/>to machine code"]
    plugins["Plugins<br/>Kotlin and Swift code<br/>of each package"] --> apk
    plugins --> ipa
    aot --> apk["APK<br/>libapp.so: the app<br/>libflutter.so: the engine<br/>MainActivity: 5 lines of Kotlin"]
    aot --> ipa["iOS app<br/>App.framework: the app<br/>Flutter.framework: the engine<br/>AppDelegate: 16 lines of Swift"]
    apk --> ci1["CI: apk_job, Ubuntu"]
    ipa --> ci2["CI: ios_job, macOS"]
```

- `mobile/lib/` holds no code for one platform only: there is no `Platform.isAndroid` or `Platform.isIOS` in it.
- The platform code is the shell `flutter create` wrote: `MainActivity.kt` (5 lines) on Android, `AppDelegate.swift` and `SceneDelegate.swift` (22 lines) on iOS. It was never changed. The only platform file changed by hand is the Android manifest, for the Internet permission.
- While developing, `flutter run` runs the Dart code in a virtual machine, which allows hot reload. A release build compiles it to machine code: `libapp.so` in the APK.
- Both builds run in CI on every pull request ([mobile-build.yml](../../.github/workflows/mobile-build.yml)): the APK on Ubuntu, the iOS app on macOS, unsigned. Release [1.0.0](https://github.com/lyzer-px/AREA/releases/tag/1.0.0) carries both.

### 4.2 How Flutter draws the screens

| Step | Native app, or React Native | Flutter |
|---|---|---|
| A button on the screen | A view of the platform, such as an Android `Button` or an iOS `UIButton`. With React Native, it is created from JavaScript | A Flutter widget, drawn by Flutter |
| Drawing | The platform draws its widgets | Flutter's renderer, Impeller, draws every pixel on one surface the platform gives it |
| Look | The platform's | Flutter's (Material Design in AREA), the same on both platforms |
| Screen reader | Reads the platform's widgets | Reads the semantics tree Flutter hands to the platform |

Android sees one view, the `FlutterView`, and everything inside it is drawn by Flutter. The screen reader still finds each element: listing the elements of the workflow screen with `uiautomator` on the emulator shows each workflow as one node, labelled with its name and its trigger, as Flutter's semantics tree describes it.

### 4.3 Example: one line of Dart, two platforms

When the user saves the server address, or logs in, the app writes to the phone. The Dart code is the same on both platforms; the plugin chooses the native code.

```mermaid
sequenceDiagram
    participant S as ServerSettingsScreen
    participant N as ServerAddressNotifier
    participant P as shared_preferences
    participant A as Android, Jetpack DataStore
    participant I as iOS, UserDefaults
    S->>S: parseServerAddress(text)
    S->>N: save(address)
    N->>P: setString('server_address', address)
    alt on Android
        P->>A: shared_preferences_android
    else on iOS
        P->>I: shared_preferences_foundation
    end
    N-->>S: new state: every screen sees the address
```

| Step | File | What happens |
|---|---|---|
| 1 | `mobile/lib/screens/server_settings_screen.dart` | `_save()` checks the text with `parseServerAddress` |
| 2 | `mobile/lib/settings/server_address.dart` | Trims it, requires `http` or `https` and a host, removes a final `/` |
| 3 | `mobile/lib/settings/server_address_store.dart` | `ServerAddressNotifier.save` writes it with `SharedPreferencesWithCache.setString`, then shares it with every screen through Riverpod |
| 4 | Plugin `shared_preferences` | On Android, `shared_preferences_android` stores it with Jetpack DataStore, its default. On iOS, `shared_preferences_foundation` stores it in `UserDefaults` |

The session token follows the same path with another plugin. `mobile/lib/session/session_store.dart` calls `FlutterSecureStorage.write`. The plugin sends the call over a method channel to its native code. On Android, it encrypts the value with AES-GCM, under a key protected by the Android Keystore. On iOS, it stores the value in the Keychain.

## 5. Evidence

The study planned three checks: the start-up time on each platform, the time to write the screens, and an iOS build in CI ([mobile study](../selection/studies/mobile/README.md#evidence)). The proof of concept was not done ([PoC evidence](../planning/poc-evidence.md)). What exists now was collected on the real app, after the decision.

| Check | Result | How |
|---|---|---|
| iOS build in CI | Passed on the pull requests of the mobile client and on `dev`, unsigned | `ios_job` in [mobile-build.yml](../../.github/workflows/mobile-build.yml) |
| Start-up time, Android | Median 2.6 s over 6 cold starts (from 2.2 s to 3.4 s) | 2026-12-29. Release APK on the Android emulator, API 37, x86_64, with software rendering (`-gpu swiftshader_indirect`), on an Intel Core i7-8550U laptop with 15 GiB of RAM. `adb shell am start -W -n com.lyzerpx.area/.MainActivity`, `TotalTime` |
| Start-up time, iOS | Not measured | No Mac |
| Size of the release APK | 50.9 MB | `flutter build apk --release`. For each of the three processor types it holds, the engine `libflutter.so` is 8 to 12 MB and the app `libapp.so` is 6 to 7 MB, before compression (`unzip -l`) |
| Time to write the screens | Not measured | The history only gives dates: the five screens, the navigation, the saved server address and 49 tests were committed from 2026-12-01 to 2026-12-03 (AREA-24, AREA-25) |

None of these numbers compares Flutter with another option: no native or React Native app was built on the same machine. The start-up time is measured with software rendering on an emulator, which is slower than a phone; it shows the app starts in a few seconds, not how it compares.

## 6. My contribution

### What I built

| Ticket | Work | Main files | Pull request |
|---|---|---|---|
| AREA-24 | The Flutter project for Android and iOS, the navigation between five screens, the README | `mobile/lib/main.dart`, `mobile/lib/app.dart`, `mobile/lib/router.dart`, `mobile/README.md` | [#31](https://github.com/lyzer-px/AREA/pull/31), merged 2026-12-02 |
| AREA-25 | The landing, login, workflow and run screens, and the server address saved on the phone | `mobile/lib/screens/`, `mobile/lib/settings/` | [#32](https://github.com/lyzer-px/AREA/pull/32), merged 2026-12-03 |
| AREA-17 | The mobile skeleton merged into `dev` | | [#33](https://github.com/lyzer-px/AREA/pull/33), merged 2026-12-07 |
| AREA-313 | The server address from the build, the generated API client, one network client, the sign-in, the real workflow list | `mobile/lib/api/`, `mobile/lib/session/`, `mobile/lib/workflows/`, `mobile/api/`, `mobile/tool/generate_api.sh` | [#81](https://github.com/lyzer-px/AREA/pull/81), merged into `front_mobile` 2026-12-31 |

### Decisions I took inside the Flutter choice

| Need | Choice | Alternative left out | Why |
|---|---|---|---|
| Move between screens | `go_router` | Flutter's `Navigator` | All the routes in one file, and an address per screen. `go` empties the history after sign-in, so the back button does not return to the form |
| Share the server address and the session | Riverpod | `setState` alone, `provider`, `bloc` | The state does not belong to one screen, and tests replace the storage with a fake |
| Keep the server address | `shared_preferences` | A database, a file | One short value, not a secret |
| Keep the session token | `flutter_secure_storage` | `shared_preferences` | The token gives access to the account: it must be encrypted |
| Call the server | Client generated with `dart-dio` and `built_value` | `json_serializable`, a hand-written client | With `json_serializable`, the generated code did not compile without changes by hand. `built_value` compiled as generated |
| A new server address | The session is forgotten without calling either server | Calling `DELETE /sessions/current` | The client already points to the new address: the call would send the old token to the new server |

### Observed result

On the Android emulator, the release APK built with `--dart-define=AREA_SERVER_URL=http://10.0.2.2:8080` signs in to the server of `dev` run with Docker Compose, lists the workflows of the account, and shows a message, not a crash, when the server is stopped. The 96 tests of `mobile/test/` pass. The iOS app builds in CI, and has never been run.

## 7. Limits

### What does not work, or was not checked

| Limit | Detail |
|---|---|
| The decision came before the evidence | The proof of concept planned by the study was not built. The comparison of section 2 comes from documentation, and the numbers of section 5 were collected afterwards, on Flutter only |
| iOS never run | No member has a Mac. The iOS app builds in CI, unsigned, and nobody has opened it |
| Accessibility not audited | TalkBack was not tried, and the WCAG AA audit is not done ([MO4](../requirements/constraints.md#mo4)) |
| One language | The app is in English only. Two languages are required ([MO4](../requirements/constraints.md#mo4)) |
| No Google sign-in on the phone | Only the password sign-in works ([MO5](../requirements/constraints.md#mo5)) |
| Part of the screens use the server | The workflow switches show the state and cannot change it. The run history still shows sample data |
| Server address rules | [UC-A8](../architecture/use-cases/uc-a8-set-server-address.md) asks to accept `http://` only for local addresses and to check that a server answers. The app accepts any `http://` or `https://` address, and checks nothing |
| Size of the APK | 50.9 MB, because one APK holds three processor types. `flutter build apk --split-per-abi` would give one smaller APK per type; it is not used |
| The generated client | It lives in `mobile/api/`, not in `mobile/lib/api/` as [ADR 0012](../decisions/0012-generated-api-clients.md) says, because the generator makes a package of its own. Its support for OpenAPI 3.1 is still in beta |

### What I would do differently

- Build the proof of concept before deciding: the same login screen in Flutter and in one other option, with the start-up time measured on the same phone.
- Connect the app to the server earlier. The screens showed sample data from 2026-12-02 until AREA-313, almost four weeks later.
- Find a way to run iOS from the start, such as a Mac lent by the school or a cloud macOS machine, instead of trusting the CI build.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-29 | First version: the question and the options. | Edouard |
| 2026-12-29 | The choice, how it works, and the evidence. | Edouard |
| 2026-12-29 | My contribution, and the limits. | Edouard |

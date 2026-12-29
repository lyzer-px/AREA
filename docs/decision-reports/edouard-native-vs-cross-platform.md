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

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-29 | First version: the question and the options. | Edouard |

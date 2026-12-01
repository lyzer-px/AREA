# Mobile technology selection

| | |
|---|---|
| **Status** | Decided - evidence not collected, scoring not done |
| **Last updated** | 2026-12-01 |
| **Owner** | Edouard |
| **Constraints** | [constraints](../../requirements/constraints.md) |
| **Criteria** | [mobile](../criteria/mobile.md) |
| **Decision** | [ADR 0006](../../decisions/0006-flutter-mobile-client.md) |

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
- **Language:** Dart. The web client is React on Next.js, so the UI is written twice ([ADR 0008](../../decisions/0008-react-web-client.md)).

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

## Open points

- Measured results for the proof of concept, not done yet.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-11-29 | First version. Open points resolved. | Liam |
| 2026-11-30 | Web client reference updated to Next.js. | Liam |
| 2026-12-01 | Moved from `docs/study/` to `docs/selection/studies/`. | Jean-Marc |

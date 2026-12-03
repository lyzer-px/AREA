# AREA mobile client

The mobile client lists, enables, disables, and monitors workflows. It does not build them: workflows are built in the web client only. It is built with Flutter, for Android and iOS ([ADR 0006](../docs/decisions/0006-flutter-mobile-client.md)).

## Prerequisites

| Tool | Version | Needed for |
| --- | --- | --- |
| Flutter SDK | 3.50.1, stable channel | Every command below |
| Android SDK, with an emulator or a device | API 37 tested | Running and building the Android app |
| macOS with Xcode | | Running and building the iOS app |

Run `flutter doctor` to check the setup.

## Run

All commands run from the `mobile/` folder.

```bash
flutter pub get
flutter run
```

`flutter run` installs the app on the running emulator or the connected device. In the terminal, `r` reloads the code, `R` restarts the app, and `q` quits.

On the first launch, set the server address on the Server address screen. From the Android emulator, a server running on the computer is at `http://10.0.2.2:8080`.

## Test and lint

CI runs the same commands ([ADR 0007](../docs/decisions/0007-github-actions-ci.md)).

| Command | What it checks |
| --- | --- |
| `flutter test` | The tests in `test/` |
| `flutter analyze` | The lint rules in `analysis_options.yaml` |
| `dart format --set-exit-if-changed .` | The code format. It fails when a file is not formatted. |

The test rules are in [testing](../docs/development/testing.md).

## Build

```bash
flutter build apk --release
```

The APK is written to `build/app/outputs/flutter-apk/app-release.apk`. The iOS build needs macOS and Xcode.

## Layout

| Path | Content |
| --- | --- |
| `lib/main.dart` | Starts the app |
| `lib/app.dart` | The root widget, which holds the theme and the router |
| `lib/router.dart` | The path of each screen, and the screen it opens |
| `lib/screens/` | One file per screen |
| `lib/settings/` | The server address: its check, its storage on the device, and the Riverpod provider that shares it |
| `lib/api/` | The API client, generated from `server/internal/api/openapi.yaml`. Never edited by hand ([ADR 0012](../docs/decisions/0012-generated-api-clients.md)). Not created yet. |
| `test/` | The tests |

## Troubleshooting

| Problem | Fix |
| --- | --- |
| The emulator freezes the computer, or shows "System UI isn't responding" | Use software rendering: `emulator -avd <name> -gpu swiftshader_indirect -no-snapshot-load`. `flutter emulators` lists the names. In Android Studio, set Graphics acceleration to Software in the device settings. |
| `flutter doctor` says "Android license status unknown" | Build an APK. If the build passes, the licenses are accepted. |

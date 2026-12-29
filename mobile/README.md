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

### Server address

The app calls the server at one address. It takes, in order:

1. The address saved on the Server address screen.
2. The address given to the build in `AREA_SERVER_URL`. It also fills the field of the Server address screen.
3. Nothing: the user types the address on the Server address screen.

No address is written in the code. From the Android emulator, a server running on the computer is at `http://10.0.2.2:8080`:

```bash
flutter run --dart-define=AREA_SERVER_URL=http://10.0.2.2:8080
```

An address that does not start with `http://` or `https://` is ignored.

### Against a local server

1. From the root of the repository, start the server: `cp .env.example .env`, then `docker compose up -d --build`.
2. Create an account and confirm it. Mailpit catches the confirmation email at <http://localhost:8025>.

   ```bash
   curl -H 'Content-Type: application/json' \
     -d '{"username":"demo","email":"demo@area.test","password":"<password>"}' \
     http://localhost:8080/account
   ```

   The link in the email holds a `token`. Confirm with `POST /account/confirm` and the body `{"token":"<token>"}`.
3. Run the app with `--dart-define=AREA_SERVER_URL=http://10.0.2.2:8080`, and log in.

Stop the server with `docker compose down`.

## How the app talks to the server

| Step | What happens |
| --- | --- |
| Log in | `POST /sessions` with `client: mobile`. The server answers with a session token, valid 7 days |
| Session | The token and its end date are kept in `flutter_secure_storage`, encrypted by Android. Every later call sends `Authorization: Bearer <token>`. A valid session opens the app on the workflow list |
| Workflows | `GET /workflows`. The switches show whether each workflow is on, and cannot be changed yet |
| Log out | `DELETE /sessions/current`, then the token is removed from the phone |
| New server address | The session is removed from the phone, without calling either server: it belongs to the old server |
| Session refused | When the server answers 401, the app removes the session and goes back to the landing screen |

Every call goes through `apiProvider` in `lib/api/api_client.dart`. Network errors become a message, never a crash: no server answer, an answer that takes over 10 seconds, or an error from the server. The run history still shows sample data from `lib/placeholder_data.dart`.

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
flutter build apk --release --dart-define=AREA_SERVER_URL=https://<server address>
```

Without `--dart-define`, the app has no default address. The APK is written to `build/app/outputs/flutter-apk/app-release.apk`. The iOS build needs macOS and Xcode.

## API client

The client in `api/` is generated from `server/openapi.yaml` with OpenAPI Generator and its `dart-dio` generator ([ADR 0012](../docs/decisions/0012-generated-api-clients.md)). It is committed, and never edited by hand. After a change to `server/openapi.yaml`, regenerate it:

```bash
./tool/generate_api.sh
```

The script needs Docker. It runs a fixed version of the generator, then writes the JSON code with `build_runner` and formats the result. Two runs on the same `openapi.yaml` give the same files. `api/.openapi-generator-ignore` lists the files the generator must not write: its documentation and its empty tests.

## Layout

| Path | Content |
| --- | --- |
| `lib/main.dart` | Starts the app |
| `lib/app.dart` | The root widget, which holds the theme and the router |
| `lib/router.dart` | The path of each screen, and the screen it opens |
| `lib/screens/` | One file per screen |
| `lib/settings/` | The server address: its check, its storage on the device, and the Riverpod provider that shares it |
| `lib/api/` | The one client every call goes through, and the messages for network errors |
| `lib/session/` | The session: its storage on the device, log in and log out |
| `lib/workflows/` | Loads the workflow list |
| `lib/placeholder_data.dart` | Sample runs, until the run history uses the server |
| `api/` | The generated API client, a Dart package of its own. Never edited by hand, and left out of `flutter analyze` |
| `tool/generate_api.sh` | Regenerates `api/` from `server/openapi.yaml` |
| `test/` | The tests |

## Troubleshooting

| Problem | Fix |
| --- | --- |
| The emulator freezes the computer, or shows "System UI isn't responding" | Use software rendering: `emulator -avd <name> -gpu swiftshader_indirect -no-snapshot-load`. `flutter emulators` lists the names. In Android Studio, set Graphics acceleration to Software in the device settings. |
| `flutter doctor` says "Android license status unknown" | Build an APK. If the build passes, the licenses are accepted. |
| "Running multiple emulators with the same AVD" while no emulator runs | An emulator that did not close cleanly left its lock files. Delete `~/.android/avd/<name>.avd/*.lock`, then start it again. |
| The app says "Cannot reach the server" from the emulator | The server is not running, or the address uses `localhost`, which is the phone itself. Use `http://10.0.2.2:8080` for a server on the computer. |

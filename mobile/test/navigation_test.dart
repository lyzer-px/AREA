import 'package:area/app.dart';
import 'package:area/screens/landing_screen.dart';
import 'package:area/screens/login_screen.dart';
import 'package:area/screens/runs_screen.dart';
import 'package:area/screens/server_settings_screen.dart';
import 'package:area/screens/workflow_list_screen.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

import 'test_helpers.dart';

final visitorCases = <({String name, Finder tap, Type screen})>[
  (
    name: 'landing to login and back',
    tap: find.text('Log in'),
    screen: LoginScreen,
  ),
  (
    name: 'landing to server address and back',
    tap: find.text('Server address'),
    screen: ServerSettingsScreen,
  ),
];

Future<void> openApp(WidgetTester tester, FakeServer server) async {
  await tester.pumpWidget(
    await withAppScope(
      const AreaApp(),
      buildAddress: 'https://area.test',
      server: server,
    ),
  );
  await tester.pumpAndSettle();
}

void main() {
  setUp(useEmptyDeviceStorage);

  for (final tc in visitorCases) {
    testWidgets('navigation: ${tc.name}', (tester) async {
      await openApp(tester, FakeServer());

      await tester.tap(tc.tap);
      await tester.pumpAndSettle();
      expect(find.byType(tc.screen), findsOneWidget);

      await tester.pageBack();
      await tester.pumpAndSettle();
      expect(find.byType(LandingScreen), findsOneWidget);
    });
  }

  testWidgets('navigation: logging in opens the workflows, with no way back', (
    tester,
  ) async {
    final server = FakeServer()
      ..answer('POST', '/sessions', 201, signInAnswer('tok'));
    await openApp(tester, server);

    await tester.tap(find.text('Log in'));
    await tester.pumpAndSettle();
    await tester.enterText(find.widgetWithText(TextField, 'Username'), 'jmk');
    await tester.enterText(find.widgetWithText(TextField, 'Password'), 'pw');
    await tester.tap(find.widgetWithText(FilledButton, 'Log in'));
    await tester.pumpAndSettle();

    expect(find.byType(WorkflowListScreen), findsOneWidget);
    expect(find.byType(BackButton), findsNothing);
  });

  testWidgets('navigation: workflow list to runs and warnings and back', (
    tester,
  ) async {
    useSavedSession('tok', DateTime.now().add(const Duration(days: 1)));
    await openApp(tester, FakeServer());

    await tester.tap(find.byTooltip('Runs and warnings'));
    await tester.pumpAndSettle();
    expect(find.byType(RunsScreen), findsOneWidget);

    await tester.pageBack();
    await tester.pumpAndSettle();
    expect(find.byType(WorkflowListScreen), findsOneWidget);
  });

  testWidgets('navigation: logging out goes back to the landing screen', (
    tester,
  ) async {
    useSavedSession('tok', DateTime.now().add(const Duration(days: 1)));
    final server = FakeServer()..answer('DELETE', '/sessions/current', 204);
    await openApp(tester, server);

    await tester.tap(find.byTooltip('Log out'));
    await tester.pumpAndSettle();

    expect(find.byType(LandingScreen), findsOneWidget);
    expect(server.requests.map((request) => request.method), ['GET', 'DELETE']);
    expect(
      await const FlutterSecureStorage().read(key: 'session_token'),
      isNull,
    );
  });
}

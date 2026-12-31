import 'dart:async';

import 'package:area/api/api_client.dart';
import 'package:area/screens/login_screen.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

import '../test_helpers.dart';

final fieldCases = <({String label, bool obscured})>[
  (label: 'Username', obscured: false),
  (label: 'Password', obscured: true),
];

final messageCases = <({String name, ApiFailure failure, String message})>[
  (
    name: 'wrong credentials',
    failure: const ApiFailure(ApiFailureKind.server, code: 'wrong_credentials'),
    message: 'Wrong username or password.',
  ),
  (
    name: 'too many attempts',
    failure: const ApiFailure(ApiFailureKind.server, code: 'too_many_attempts'),
    message: 'Too many attempts. Try again in 15 minutes.',
  ),
  (
    name: 'account not confirmed',
    failure: const ApiFailure(
      ApiFailureKind.server,
      code: 'account_not_confirmed',
    ),
    message: 'Confirm your account with the link sent by email first.',
  ),
  (
    name: 'account unavailable',
    failure: const ApiFailure(
      ApiFailureKind.server,
      code: 'account_unavailable',
    ),
    message: 'This account is not available.',
  ),
  (
    name: 'another server error',
    failure: const ApiFailure(ApiFailureKind.server, code: 'internal'),
    message: 'The server could not complete the request.',
  ),
  (
    name: 'unreachable server',
    failure: const ApiFailure(ApiFailureKind.unreachable),
    message: 'Cannot reach the server. Check the server address and your connection.',
  ),
  (
    name: 'no server address',
    failure: const ApiFailure(ApiFailureKind.noAddress),
    message: 'Set the server address first.',
  ),
];

Finder get logInButton => find.widgetWithText(FilledButton, 'Log in');

Finder field(String label) => find.widgetWithText(TextField, label);

Future<void> openScreen(WidgetTester tester, FakeServer server) async {
  await tester.pumpWidget(
    await withAppScope(
      const MaterialApp(home: LoginScreen()),
      buildAddress: 'https://area.test',
      server: server,
    ),
  );
}

Future<void> logIn(
  WidgetTester tester,
  String username,
  String password,
) async {
  await tester.enterText(field('Username'), username);
  await tester.enterText(field('Password'), password);
  await tester.tap(logInButton);
}

void main() {
  setUp(useEmptyDeviceStorage);

  for (final tc in fieldCases) {
    testWidgets('LoginScreen shows the ${tc.label} field', (tester) async {
      await openScreen(tester, FakeServer());

      expect(field(tc.label), findsOneWidget);
      expect(
        tester.widget<TextField>(field(tc.label)).obscureText,
        tc.obscured,
      );
    });
  }

  for (final tc in messageCases) {
    test('signInErrorMessage: ${tc.name}', () {
      expect(signInErrorMessage(tc.failure), tc.message);
    });
  }

  testWidgets('LoginScreen asks for both fields before calling the server', (
    tester,
  ) async {
    final server = FakeServer();
    await openScreen(tester, server);

    await logIn(tester, '  ', 'pw');
    await tester.pumpAndSettle();

    expect(find.text(missingFieldsMessage), findsOneWidget);
    expect(server.requests, isEmpty);
  });

  testWidgets('LoginScreen shows a refused sign-in', (tester) async {
    final server = FakeServer()
      ..answer('POST', '/sessions', 401, {
        'code': 'wrong_credentials',
        'status': 401,
      });
    await openScreen(tester, server);

    await logIn(tester, 'jmk', 'wrong');
    await tester.pumpAndSettle();

    expect(find.text('Wrong username or password.'), findsOneWidget);
    expect(tester.widget<FilledButton>(logInButton).onPressed, isNotNull);
  });

  testWidgets('LoginScreen shows an unreachable server', (tester) async {
    final server = FakeServer()..unreachable = true;
    await openScreen(tester, server);

    await logIn(tester, 'jmk', 'pw');
    await tester.pumpAndSettle();

    expect(
      find.text(
        'Cannot reach the server. Check the server address and your connection.',
      ),
      findsOneWidget,
    );
  });

  testWidgets('LoginScreen locks the form while it signs in', (tester) async {
    final server = FakeServer()
      ..answer('POST', '/sessions', 401, {'code': 'wrong_credentials'})
      ..hold = Completer<void>();
    await openScreen(tester, server);

    await logIn(tester, 'jmk', 'pw');
    await tester.pump();

    final button = tester.widget<FilledButton>(find.byType(FilledButton));
    expect(button.onPressed, isNull);
    expect(find.byType(CircularProgressIndicator), findsOneWidget);
    expect(tester.widget<TextField>(field('Username')).enabled, isFalse);

    server.hold!.complete();
    await tester.pumpAndSettle();
  });
}

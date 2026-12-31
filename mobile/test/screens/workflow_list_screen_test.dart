import 'dart:async';

import 'package:area/app.dart';
import 'package:area/screens/landing_screen.dart';
import 'package:area/screens/workflow_list_screen.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

import '../test_helpers.dart';

Map<String, Object?> workflow({
  required String id,
  required String name,
  String trigger = 'timeblock.every',
  String status = 'complete',
  bool enabled = true,
}) => {
  'id': id,
  'name': name,
  'trigger': trigger,
  'status': status,
  'enabled': enabled,
  'missing': null,
  'notices': null,
};

final rowCases =
    <({String name, Map<String, Object?> workflow, String subtitle})>[
      (
        name: 'complete and on',
        workflow: workflow(id: 'w1', name: 'Mail to Discord'),
        subtitle: 'timeblock.every',
      ),
      (
        name: 'draft and off',
        workflow: workflow(
          id: 'w2',
          name: 'Issue digest',
          trigger: 'github.new_issue',
          status: 'draft',
          enabled: false,
        ),
        subtitle: 'github.new_issue · Draft',
      ),
      (
        name: 'invalid',
        workflow: workflow(
          id: 'w3',
          name: 'Broken',
          status: 'invalid',
          enabled: false,
        ),
        subtitle: 'timeblock.every · Invalid',
      ),
      (
        name: 'no trigger',
        workflow: workflow(
          id: 'w4',
          name: 'Empty',
          trigger: '',
          status: 'draft',
          enabled: false,
        ),
        subtitle: 'No trigger · Draft',
      ),
    ];

const unreachableMessage =
    'Cannot reach the server. Check the server address and your connection.';

Future<void> openScreen(WidgetTester tester, FakeServer server) async {
  await tester.pumpWidget(
    await withAppScope(
      const MaterialApp(home: WorkflowListScreen()),
      buildAddress: 'https://area.test',
      server: server,
    ),
  );
  await tester.pumpAndSettle();
}

Finder tile(String name) => find.widgetWithText(ListTile, name);

Switch switchOf(WidgetTester tester, String name) => tester.widget<Switch>(
  find.descendant(of: tile(name), matching: find.byType(Switch)),
);

void main() {
  setUp(() {
    useEmptyDeviceStorage();
    useSavedSession('tok', DateTime.now().add(const Duration(days: 1)));
  });

  for (final tc in rowCases) {
    testWidgets('WorkflowListScreen shows a workflow: ${tc.name}', (
      tester,
    ) async {
      final server = FakeServer()
        ..answer('GET', '/workflows', 200, {
          'workflows': [tc.workflow],
        });
      await openScreen(tester, server);

      final name = tc.workflow['name']! as String;
      final toggle = switchOf(tester, name);
      expect(find.text(tc.subtitle), findsOneWidget);
      expect(tester.widget<ListTile>(tile(name)).enabled, isTrue);
      expect(toggle.value, tc.workflow['enabled']);
      expect(toggle.onChanged, isNull);
    });
  }

  testWidgets('WorkflowListScreen keeps the order of the server', (
    tester,
  ) async {
    final server = FakeServer()
      ..answer('GET', '/workflows', 200, {
        'workflows': [for (final tc in rowCases) tc.workflow],
      });
    await openScreen(tester, server);

    final shown = tester
        .widgetList<ListTile>(find.byType(ListTile))
        .map((row) => (row.title! as Text).data);
    expect(shown, ['Mail to Discord', 'Issue digest', 'Broken', 'Empty']);
  });

  for (final body in [
    {'workflows': <Object>[]},
    {'workflows': null},
  ]) {
    testWidgets('WorkflowListScreen says when there is no workflow: $body', (
      tester,
    ) async {
      final server = FakeServer()..answer('GET', '/workflows', 200, body);
      await openScreen(tester, server);

      expect(find.text(emptyWorkflowsMessage), findsOneWidget);
      expect(find.byType(ListTile), findsNothing);
    });
  }

  testWidgets('WorkflowListScreen shows progress while it loads', (
    tester,
  ) async {
    final server = FakeServer()
      ..answer('GET', '/workflows', 200, {'workflows': []})
      ..hold = Completer<void>();
    await tester.pumpWidget(
      await withAppScope(
        const MaterialApp(home: WorkflowListScreen()),
        buildAddress: 'https://area.test',
        server: server,
      ),
    );
    await tester.pump();

    expect(find.byType(CircularProgressIndicator), findsOneWidget);

    server.hold!.complete();
    await tester.pumpAndSettle();
    expect(find.text(emptyWorkflowsMessage), findsOneWidget);
  });

  testWidgets('WorkflowListScreen survives an unreachable server, then '
      'loads again', (tester) async {
    final server = FakeServer()
      ..answer('GET', '/workflows', 200, {
        'workflows': [rowCases.first.workflow],
      })
      ..unreachable = true;
    await openScreen(tester, server);

    expect(find.text(unreachableMessage), findsOneWidget);

    server.unreachable = false;
    await tester.tap(find.widgetWithText(FilledButton, 'Try again'));
    await tester.pumpAndSettle();

    expect(find.text(unreachableMessage), findsNothing);
    expect(tile('Mail to Discord'), findsOneWidget);
  });

  testWidgets('WorkflowListScreen reloads when pulled down', (tester) async {
    final server = FakeServer()
      ..answer('GET', '/workflows', 200, {'workflows': []});
    await openScreen(tester, server);
    server.answer('GET', '/workflows', 200, {
      'workflows': [rowCases.first.workflow],
    });

    await tester.fling(
      find.text(emptyWorkflowsMessage),
      const Offset(0, 400),
      1000,
    );
    await tester.pumpAndSettle();

    expect(server.requests, hasLength(2));
    expect(tile('Mail to Discord'), findsOneWidget);
  });

  testWidgets('WorkflowListScreen ends a session the server refuses', (
    tester,
  ) async {
    final server = FakeServer()
      ..answer('GET', '/workflows', 401, {'code': 'unauthorized'});
    await tester.pumpWidget(
      await withAppScope(
        const AreaApp(),
        buildAddress: 'https://area.test',
        server: server,
      ),
    );
    await tester.pumpAndSettle();

    expect(find.byType(LandingScreen), findsOneWidget);
    expect(find.text(sessionEndedMessage), findsOneWidget);
    expect(
      await const FlutterSecureStorage().read(key: 'session_token'),
      isNull,
    );
  });
}

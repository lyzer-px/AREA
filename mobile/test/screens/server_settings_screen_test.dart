import 'package:area/screens/server_settings_screen.dart';
import 'package:area/settings/server_address_store.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

import '../test_helpers.dart';

const invalidCases = <({String name, String input})>[
  (name: 'empty', input: ''),
  (name: 'no scheme', input: 'localhost:8080'),
  (name: 'ftp scheme', input: 'ftp://area.example.com'),
];

const errorText = 'Enter an address that starts with http:// or https://';

Future<void> openScreen(WidgetTester tester, {String? buildAddress}) async {
  await tester.pumpWidget(
    await withServerAddressStore(
      const MaterialApp(home: ServerSettingsScreen()),
      buildAddress: buildAddress,
    ),
  );
}

Finder get addressField => find.widgetWithText(TextField, 'Server address');

Future<void> enterAndSave(WidgetTester tester, String input) async {
  await tester.enterText(addressField, input);
  await tester.tap(find.widgetWithText(FilledButton, 'Save'));
  await tester.pumpAndSettle();
}

Future<String?> storedAddress() async =>
    (await ServerAddressStore.create()).read();

String fieldText(WidgetTester tester) =>
    tester.widget<TextField>(addressField).controller!.text;

void main() {
  setUp(useEmptyDeviceStorage);

  testWidgets('ServerSettingsScreen starts empty on the first launch', (
    tester,
  ) async {
    await openScreen(tester);

    expect(fieldText(tester), isEmpty);
  });

  testWidgets('ServerSettingsScreen shows the build address', (tester) async {
    await openScreen(tester, buildAddress: 'https://area.test');

    expect(fieldText(tester), 'https://area.test');
  });

  for (final tc in invalidCases) {
    testWidgets('ServerSettingsScreen refuses an address: ${tc.name}', (
      tester,
    ) async {
      await openScreen(tester);

      await enterAndSave(tester, tc.input);

      expect(find.text(errorText), findsOneWidget);
      expect(await storedAddress(), isNull);
    });
  }

  testWidgets('ServerSettingsScreen saves a valid address', (tester) async {
    await openScreen(tester);

    await enterAndSave(tester, ' http://10.0.2.2:8080/ ');

    expect(find.text('Server address saved'), findsOneWidget);
    expect(find.text(errorText), findsNothing);
    expect(fieldText(tester), 'http://10.0.2.2:8080');
    expect(await storedAddress(), 'http://10.0.2.2:8080');
  });

  testWidgets('ServerSettingsScreen keeps the address after a restart', (
    tester,
  ) async {
    await openScreen(tester);
    await enterAndSave(tester, 'http://10.0.2.2:8080');

    await tester.pumpWidget(const SizedBox());
    await openScreen(tester);

    expect(fieldText(tester), 'http://10.0.2.2:8080');
  });
}

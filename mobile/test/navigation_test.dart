import 'package:area/app.dart';
import 'package:area/screens/landing_screen.dart';
import 'package:area/screens/login_screen.dart';
import 'package:area/screens/runs_screen.dart';
import 'package:area/screens/server_settings_screen.dart';
import 'package:area/screens/workflow_list_screen.dart';
import 'package:flutter_test/flutter_test.dart';

import 'test_helpers.dart';

final cases = <({String name, List<Finder> taps, Type screen})>[
  (
    name: 'landing to login and back',
    taps: [find.text('Log in')],
    screen: LoginScreen,
  ),
  (
    name: 'landing to server address and back',
    taps: [find.text('Server address')],
    screen: ServerSettingsScreen,
  ),
  (
    name: 'login to workflow list and back',
    taps: [find.text('Log in'), find.text('Continue')],
    screen: WorkflowListScreen,
  ),
  (
    name: 'workflow list to runs and warnings and back',
    taps: [
      find.text('Log in'),
      find.text('Continue'),
      find.byTooltip('Runs and warnings'),
    ],
    screen: RunsScreen,
  ),
];

void main() {
  setUp(useEmptyDeviceStorage);

  for (final tc in cases) {
    testWidgets('navigation: ${tc.name}', (tester) async {
      await tester.pumpWidget(await withServerAddressStore(const AreaApp()));
      await tester.pumpAndSettle();

      for (final control in tc.taps) {
        await tester.tap(control);
        await tester.pumpAndSettle();
      }
      expect(find.byType(tc.screen), findsOneWidget);

      for (var i = 0; i < tc.taps.length; i++) {
        await tester.pageBack();
        await tester.pumpAndSettle();
      }
      expect(find.byType(LandingScreen), findsOneWidget);
    });
  }
}

import 'package:area/app.dart';
import 'package:area/screens/landing_screen.dart';
import 'package:area/screens/workflow_list_screen.dart';
import 'package:flutter_test/flutter_test.dart';

import 'test_helpers.dart';

final cases = <({String name, Duration? sessionLeft, Type screen})>[
  (name: 'no session', sessionLeft: null, screen: LandingScreen),
  (
    name: 'a valid session',
    sessionLeft: const Duration(days: 1),
    screen: WorkflowListScreen,
  ),
  (
    name: 'an expired session',
    sessionLeft: const Duration(seconds: -1),
    screen: LandingScreen,
  ),
];

void main() {
  setUp(useEmptyDeviceStorage);

  for (final tc in cases) {
    testWidgets('app_entry: with ${tc.name}, the app opens on ${tc.screen}', (
      tester,
    ) async {
      final left = tc.sessionLeft;
      if (left != null) {
        useSavedSession('tok', DateTime.now().add(left));
      }

      await tester.pumpWidget(await withAppScope(const AreaApp()));

      expect(find.byType(tc.screen), findsOneWidget);
    });
  }
}

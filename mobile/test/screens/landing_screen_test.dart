import 'package:area/screens/landing_screen.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

final cases = <({String name, Finder finder})>[
  (name: 'product name', finder: find.text('AREA')),
  (
    name: 'tagline',
    finder: find.text('Connect your services and automate your tasks.'),
  ),
  (name: 'log in button', finder: find.widgetWithText(FilledButton, 'Log in')),
  (
    name: 'server address button',
    finder: find.widgetWithText(OutlinedButton, 'Server address'),
  ),
];

void main() {
  for (final tc in cases) {
    testWidgets('LandingScreen shows the ${tc.name}', (tester) async {
      await tester.pumpWidget(const MaterialApp(home: LandingScreen()));

      expect(tc.finder, findsOneWidget);
    });
  }
}

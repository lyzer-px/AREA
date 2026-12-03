import 'package:area/screens/login_screen.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

final fieldCases = <({String label, bool obscured})>[
  (label: 'Username', obscured: false),
  (label: 'Password', obscured: true),
];

void main() {
  for (final tc in fieldCases) {
    testWidgets('LoginScreen shows the ${tc.label} field', (tester) async {
      await tester.pumpWidget(const MaterialApp(home: LoginScreen()));

      final field = find.widgetWithText(TextField, tc.label);
      expect(field, findsOneWidget);
      expect(tester.widget<TextField>(field).obscureText, tc.obscured);
    });
  }

  testWidgets('LoginScreen shows the continue button', (tester) async {
    await tester.pumpWidget(const MaterialApp(home: LoginScreen()));

    expect(find.widgetWithText(FilledButton, 'Continue'), findsOneWidget);
  });
}

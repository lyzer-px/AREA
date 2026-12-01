import 'package:area/app.dart';
import 'package:area/screens/landing_screen.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  testWidgets('app_entry: the app opens on the landing screen', (tester) async {
    await tester.pumpWidget(const AreaApp());

    expect(find.byType(LandingScreen), findsOneWidget);
  });
}

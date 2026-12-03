import 'package:area/app.dart';
import 'package:area/screens/landing_screen.dart';
import 'package:flutter_test/flutter_test.dart';

import 'test_helpers.dart';

void main() {
  setUp(useEmptyDeviceStorage);

  testWidgets('app_entry: the app opens on the landing screen', (tester) async {
    await tester.pumpWidget(await withServerAddressStore(const AreaApp()));

    expect(find.byType(LandingScreen), findsOneWidget);
  });
}

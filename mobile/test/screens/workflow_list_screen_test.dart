import 'package:area/placeholder_data.dart';
import 'package:area/screens/workflow_list_screen.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

void main() {
  for (final tc in placeholderWorkflows) {
    group('WorkflowListScreen, ${tc.name}', () {
      testWidgets('shows the name and summary', (tester) async {
        await tester.pumpWidget(
          const ProviderScope(child: MaterialApp(home: WorkflowListScreen())),
        );

        expect(find.text(tc.name), findsOneWidget);
        expect(find.text(tc.summary), findsOneWidget);
      });

      testWidgets('starts with its toggle set to ${tc.enabled}', (
        tester,
      ) async {
        await tester.pumpWidget(
          const ProviderScope(child: MaterialApp(home: WorkflowListScreen())),
        );

        final tile = find.widgetWithText(SwitchListTile, tc.name);
        expect(tester.widget<SwitchListTile>(tile).value, tc.enabled);
      });

      testWidgets('flips its toggle when tapped', (tester) async {
        await tester.pumpWidget(
          const ProviderScope(child: MaterialApp(home: WorkflowListScreen())),
        );

        final tile = find.widgetWithText(SwitchListTile, tc.name);
        await tester.tap(tile);
        await tester.pump();

        expect(tester.widget<SwitchListTile>(tile).value, !tc.enabled);
      });
    });
  }
}

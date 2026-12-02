import 'package:area/placeholder_data.dart';
import 'package:area/screens/runs_screen.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';

const statusLabels = {
  RunStatus.succeeded: 'Succeeded',
  RunStatus.failed: 'Failed',
  RunStatus.stopped: 'Stopped',
};

final allWarnings = [
  for (final run in placeholderRuns)
    if (run.warning != null) run.warning!,
];

void main() {
  for (final tc in placeholderRuns) {
    group('RunsScreen, ${tc.id}', () {
      testWidgets('shows the workflow, status and start time', (tester) async {
        await tester.pumpWidget(const MaterialApp(home: RunsScreen()));

        final tile = find.byKey(ValueKey(tc.id));
        final statusLine = '${statusLabels[tc.status]} · ${tc.startedAt}';
        expect(
          find.descendant(of: tile, matching: find.text(tc.workflow)),
          findsOneWidget,
        );
        expect(
          find.descendant(of: tile, matching: find.text(statusLine)),
          findsOneWidget,
        );
      });

      testWidgets('shows only its own warning', (tester) async {
        await tester.pumpWidget(const MaterialApp(home: RunsScreen()));

        final tile = find.byKey(ValueKey(tc.id));
        for (final warning in allWarnings) {
          expect(
            find.descendant(of: tile, matching: find.text(warning)),
            warning == tc.warning ? findsOneWidget : findsNothing,
          );
        }
      });
    });
  }
}

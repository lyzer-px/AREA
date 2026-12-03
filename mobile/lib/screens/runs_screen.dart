import 'package:material_ui/material_ui.dart';

import '../placeholder_data.dart';

class RunsScreen extends StatelessWidget {
  const RunsScreen({super.key});

  @override
  Widget build(BuildContext context) {
    final colors = Theme.of(context).colorScheme;
    return Scaffold(
      appBar: AppBar(title: const Text('Runs and warnings')),
      body: ListView.builder(
        itemCount: placeholderRuns.length,
        itemBuilder: (context, index) {
          final run = placeholderRuns[index];
          final warning = run.warning;
          return ListTile(
            key: ValueKey(run.id),
            leading: Icon(
              _icon(run.status),
              color: run.status == RunStatus.succeeded
                  ? colors.primary
                  : colors.error,
            ),
            title: Text(run.workflow),
            subtitle: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text('${_label(run.status)} · ${run.startedAt}'),
                if (warning != null)
                  Text(warning, style: TextStyle(color: colors.error)),
              ],
            ),
            isThreeLine: warning != null,
          );
        },
      ),
    );
  }

  static String _label(RunStatus status) => switch (status) {
    RunStatus.succeeded => 'Succeeded',
    RunStatus.failed => 'Failed',
    RunStatus.stopped => 'Stopped',
  };

  static IconData _icon(RunStatus status) => switch (status) {
    RunStatus.succeeded => Icons.check_circle_outline,
    RunStatus.failed => Icons.error_outline,
    RunStatus.stopped => Icons.block,
  };
}

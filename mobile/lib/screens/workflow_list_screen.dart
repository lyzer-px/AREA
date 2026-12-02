import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../placeholder_data.dart';
import '../router.dart';

class WorkflowListScreen extends StatefulWidget {
  const WorkflowListScreen({super.key});

  @override
  State<WorkflowListScreen> createState() => _WorkflowListScreenState();
}

class _WorkflowListScreenState extends State<WorkflowListScreen> {
  late final List<bool> _enabled = [
    for (final workflow in placeholderWorkflows) workflow.enabled,
  ];

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('Workflows'),
        actions: [
          IconButton(
            tooltip: 'Runs and warnings',
            icon: const Icon(Icons.history),
            onPressed: () => context.push(Routes.runs),
          ),
        ],
      ),
      body: ListView.builder(
        itemCount: placeholderWorkflows.length,
        itemBuilder: (context, index) {
          final workflow = placeholderWorkflows[index];
          return SwitchListTile(
            title: Text(workflow.name),
            subtitle: Text(workflow.summary),
            value: _enabled[index],
            onChanged: (value) => setState(() => _enabled[index] = value),
          );
        },
      ),
    );
  }
}

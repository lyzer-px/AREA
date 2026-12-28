import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../placeholder_data.dart';
import '../router.dart';
import '../session/session_store.dart';

class WorkflowListScreen extends ConsumerStatefulWidget {
  const WorkflowListScreen({super.key});

  @override
  ConsumerState<WorkflowListScreen> createState() => _WorkflowListScreenState();
}

class _WorkflowListScreenState extends ConsumerState<WorkflowListScreen> {
  late final List<bool> _enabled = [
    for (final workflow in placeholderWorkflows) workflow.enabled,
  ];

  Future<void> _signOut() async {
    await ref.read(sessionActionsProvider).signOut();
    if (mounted) {
      context.go(Routes.landing);
    }
  }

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
          IconButton(
            tooltip: 'Log out',
            icon: const Icon(Icons.logout),
            onPressed: _signOut,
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

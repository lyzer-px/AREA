import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../router.dart';

class WorkflowListScreen extends StatelessWidget {
  const WorkflowListScreen({super.key});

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
      body: const Center(child: Text('Workflows')),
    );
  }
}

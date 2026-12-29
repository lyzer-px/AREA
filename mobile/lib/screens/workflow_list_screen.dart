import 'package:area_api/area_api.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../api/api_client.dart';
import '../router.dart';
import '../session/session_store.dart';
import '../workflows/workflows_provider.dart';

const emptyWorkflowsMessage =
    'No workflow yet. Create workflows in the web client.';
const sessionEndedMessage = 'Your session has ended. Log in again.';

String workflowSubtitle(WorkflowSummary workflow) {
  final trigger = workflow.trigger.isEmpty ? 'No trigger' : workflow.trigger;
  return switch (workflow.status) {
    WorkflowSummaryStatusEnum.draft => '$trigger · Draft',
    WorkflowSummaryStatusEnum.invalid => '$trigger · Invalid',
    _ => trigger,
  };
}

class WorkflowListScreen extends ConsumerStatefulWidget {
  const WorkflowListScreen({super.key});

  @override
  ConsumerState<WorkflowListScreen> createState() => _WorkflowListScreenState();
}

class _WorkflowListScreenState extends ConsumerState<WorkflowListScreen> {
  Future<void> _signOut() async {
    await ref.read(sessionActionsProvider).signOut();
    if (mounted) {
      context.go(Routes.landing);
    }
  }

  Future<void> _endSession() async {
    final messenger = ScaffoldMessenger.of(context);
    await ref.read(sessionProvider.notifier).forget();
    messenger.showSnackBar(const SnackBar(content: Text(sessionEndedMessage)));
    if (mounted) {
      context.go(Routes.landing);
    }
  }

  Future<void> _reload() => ref.refresh(workflowsProvider.future);

  @override
  Widget build(BuildContext context) {
    ref.listen(workflowsProvider, (previous, next) {
      final error = next.error;
      if (error is ApiFailure && error.status == 401) {
        _endSession();
      }
    });
    final workflows = ref.watch(workflowsProvider);
    final error = workflows.error;
    final list = workflows.value;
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
      body: error != null && !workflows.isLoading
          ? _Failure(
              message: ApiFailure.from(error).message,
              onRetry: () => ref.invalidate(workflowsProvider),
            )
          : list == null
          ? const Center(child: CircularProgressIndicator())
          : RefreshIndicator(
              onRefresh: _reload,
              child: list.isEmpty
                  ? ListView(
                      physics: const AlwaysScrollableScrollPhysics(),
                      padding: const EdgeInsets.all(24),
                      children: const [
                        Text(
                          emptyWorkflowsMessage,
                          textAlign: TextAlign.center,
                        ),
                      ],
                    )
                  : ListView.builder(
                      physics: const AlwaysScrollableScrollPhysics(),
                      itemCount: list.length,
                      itemBuilder: (context, index) {
                        final workflow = list[index];
                        return ListTile(
                          title: Text(workflow.name),
                          subtitle: Text(workflowSubtitle(workflow)),
                          trailing: Switch(
                            value: workflow.enabled,
                            onChanged: null,
                          ),
                        );
                      },
                    ),
            ),
    );
  }
}

class _Failure extends StatelessWidget {
  const _Failure({required this.message, required this.onRetry});

  final String message;
  final VoidCallback onRetry;

  @override
  Widget build(BuildContext context) {
    return Center(
      child: SingleChildScrollView(
        padding: const EdgeInsets.all(24),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Semantics(
              liveRegion: true,
              child: Text(message, textAlign: TextAlign.center),
            ),
            const SizedBox(height: 16),
            FilledButton(onPressed: onRetry, child: const Text('Try again')),
          ],
        ),
      ),
    );
  }
}

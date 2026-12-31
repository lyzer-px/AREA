import 'package:area_api/area_api.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../api/api_client.dart';
import '../session/session_store.dart';

final workflowsProvider = FutureProvider.autoDispose<List<WorkflowSummary>>((
  ref,
) async {
  if (ref.watch(sessionProvider) == null) {
    return const [];
  }
  final api = ref.watch(apiProvider);
  if (api == null) {
    throw const ApiFailure(ApiFailureKind.noAddress);
  }
  try {
    final response = await api.getWorkflowsApi().listWorkflows();
    return response.data?.workflows?.toList() ?? const [];
  } catch (error) {
    throw ApiFailure.from(error);
  }
}, retry: (retryCount, error) => null);

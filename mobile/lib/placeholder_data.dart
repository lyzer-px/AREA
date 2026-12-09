typedef PlaceholderWorkflow = ({String name, String summary, bool enabled});

const placeholderWorkflows = <PlaceholderWorkflow>[
  (
    name: 'Mail to Discord',
    summary: 'New Gmail mail → Discord message',
    enabled: true,
  ),
  (
    name: 'Issue digest',
    summary: 'New GitHub issue → Gmail mail',
    enabled: false,
  ),
  (
    name: 'Meeting reminder',
    summary: 'Calendar event soon → Discord message',
    enabled: true,
  ),
  (
    name: 'Liked songs log',
    summary: 'Spotify liked song → Gmail mail',
    enabled: false,
  ),
];

enum RunStatus { succeeded, failed, stopped }

typedef PlaceholderRun = ({
  String id,
  String workflow,
  RunStatus status,
  String startedAt,
  String? warning,
});

const placeholderRuns = <PlaceholderRun>[
  (
    id: 'run-1',
    workflow: 'Mail to Discord',
    status: RunStatus.succeeded,
    startedAt: 'Today 09:12',
    warning: null,
  ),
  (
    id: 'run-2',
    workflow: 'Meeting reminder',
    status: RunStatus.failed,
    startedAt: 'Today 08:00',
    warning: 'Discord message: the reaction timed out after 30 seconds.',
  ),
  (
    id: 'run-3',
    workflow: 'Mail to Discord',
    status: RunStatus.stopped,
    startedAt: 'Yesterday 18:40',
    warning: 'Gmail access was revoked. Reconnect the service.',
  ),
  (
    id: 'run-4',
    workflow: 'Meeting reminder',
    status: RunStatus.succeeded,
    startedAt: 'Yesterday 08:00',
    warning: null,
  ),
];

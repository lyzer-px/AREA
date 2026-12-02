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

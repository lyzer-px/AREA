String? parseServerAddress(String input) {
  final trimmed = input.trim();
  final uri = Uri.tryParse(trimmed);
  if (uri == null || !const {'http', 'https'}.contains(uri.scheme)) {
    return null;
  }
  if (uri.host.isEmpty) {
    return null;
  }
  return trimmed.endsWith('/')
      ? trimmed.substring(0, trimmed.length - 1)
      : trimmed;
}

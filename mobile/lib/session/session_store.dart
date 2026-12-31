import 'package:area_api/area_api.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';

import '../api/api_client.dart';
import '../settings/server_address_store.dart';

typedef Session = ({String token, DateTime expiresAt});

class SessionStore {
  SessionStore(this._storage, this._session, this._now);

  static const _tokenKey = 'session_token';
  static const _expiresAtKey = 'session_expires_at';

  final FlutterSecureStorage _storage;
  final DateTime Function() _now;
  Session? _session;

  static Future<SessionStore> create({
    FlutterSecureStorage storage = const FlutterSecureStorage(),
    DateTime Function() now = DateTime.now,
  }) async {
    final token = await storage.read(key: _tokenKey);
    final expiresAt = DateTime.tryParse(
      await storage.read(key: _expiresAtKey) ?? '',
    );
    final session = token == null || expiresAt == null
        ? null
        : (token: token, expiresAt: expiresAt);
    return SessionStore(storage, session, now);
  }

  Session? read() {
    final session = _session;
    if (session == null || !session.expiresAt.isAfter(_now())) {
      return null;
    }
    return session;
  }

  Future<void> save(Session session) async {
    await _storage.write(key: _tokenKey, value: session.token);
    await _storage.write(
      key: _expiresAtKey,
      value: session.expiresAt.toUtc().toIso8601String(),
    );
    _session = session;
  }

  Future<void> clear() async {
    await _storage.delete(key: _tokenKey);
    await _storage.delete(key: _expiresAtKey);
    _session = null;
  }
}

final sessionStoreProvider = Provider<SessionStore>(
  (ref) => throw UnimplementedError('Override with the store from main.'),
);

class SessionNotifier extends Notifier<Session?> {
  @override
  Session? build() {
    ref.listen(serverAddressProvider, (previous, next) {
      if (previous != next) {
        forget();
      }
    });
    return ref.watch(sessionStoreProvider).read();
  }

  Future<void> start(Session session) async {
    await ref.read(sessionStoreProvider).save(session);
    state = session;
  }

  Future<void> forget() async {
    if (state == null) {
      return;
    }
    state = null;
    await ref.read(sessionStoreProvider).clear();
  }
}

final sessionProvider = NotifierProvider<SessionNotifier, Session?>(
  SessionNotifier.new,
);

class SessionActions {
  SessionActions(this._ref);

  final Ref _ref;

  Future<void> signIn(String username, String password) async {
    final api = _ref.read(apiProvider);
    if (api == null) {
      throw const ApiFailure(ApiFailureKind.noAddress);
    }
    final SessionOutput? output;
    try {
      final response = await api.getSessionsApi().signIn(
        signInInputBody: SignInInputBody(
          (body) => body
            ..username = username
            ..password = password
            ..client = SignInInputBodyClientEnum.mobile,
        ),
      );
      output = response.data?.session;
    } catch (error) {
      throw ApiFailure.from(error);
    }
    if (output == null) {
      throw const ApiFailure(ApiFailureKind.unknown);
    }
    await _ref.read(sessionProvider.notifier).start((
      token: output.token,
      expiresAt: output.expiresAt,
    ));
  }

  Future<void> signOut() async {
    if (_ref.read(sessionProvider) == null) {
      return;
    }
    try {
      await _ref.read(apiProvider)?.getSessionsApi().signOut();
    } catch (_) {}
    await _ref.read(sessionProvider.notifier).forget();
  }
}

final sessionActionsProvider = Provider<SessionActions>(SessionActions.new);

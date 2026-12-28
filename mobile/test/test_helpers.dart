import 'dart:async';
import 'dart:convert';
import 'dart:typed_data';

import 'package:area/api/api_client.dart';
import 'package:area/session/session_store.dart';
import 'package:area/settings/server_address_store.dart';
import 'package:dio/dio.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_riverpod/misc.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences_platform_interface/in_memory_shared_preferences_async.dart';
import 'package:shared_preferences_platform_interface/shared_preferences_async_platform_interface.dart';

void useEmptyDeviceStorage() {
  SharedPreferencesAsyncPlatform.instance =
      InMemorySharedPreferencesAsync.empty();
  FlutterSecureStorage.setMockInitialValues({});
}

void useSavedSession(String token, DateTime expiresAt) {
  FlutterSecureStorage.setMockInitialValues({
    'session_token': token,
    'session_expires_at': expiresAt.toUtc().toIso8601String(),
  });
}

Map<String, Object> signInAnswer(String token) => {
  'user': {'id': 'u1', 'username': 'jmk', 'role': 'user', 'language': 'en'},
  'session': {'token': token, 'expires_at': '2099-01-01T00:00:00Z'},
};

class FakeServer implements HttpClientAdapter {
  final requests = <RequestOptions>[];
  final _answers = <String, ({int status, Object? body})>{};
  bool unreachable = false;
  Completer<void>? hold;

  void answer(String method, String path, int status, [Object? body]) {
    _answers['$method $path'] = (status: status, body: body);
  }

  @override
  Future<ResponseBody> fetch(
    RequestOptions options,
    Stream<Uint8List>? requestStream,
    Future<void>? cancelFuture,
  ) async {
    requests.add(options);
    await hold?.future;
    if (unreachable) {
      throw DioException.connectionError(
        requestOptions: options,
        reason: 'unreachable',
      );
    }
    final answer = _answers['${options.method} ${options.path}'];
    if (answer == null) {
      return ResponseBody.fromString('', 404);
    }
    return ResponseBody.fromString(
      answer.body == null ? '' : jsonEncode(answer.body),
      answer.status,
      headers: {
        Headers.contentTypeHeader: [Headers.jsonContentType],
      },
    );
  }

  @override
  void close({bool force = false}) {}
}

Future<List<Override>> appOverrides({
  String? buildAddress,
  FakeServer? server,
}) async {
  final addressStore = await ServerAddressStore.create();
  final sessionStore = await SessionStore.create();
  return [
    serverAddressStoreProvider.overrideWithValue(addressStore),
    sessionStoreProvider.overrideWithValue(sessionStore),
    buildServerAddressProvider.overrideWithValue(buildAddress),
    if (server != null) httpAdapterProvider.overrideWithValue(server),
  ];
}

Future<Widget> withAppScope(
  Widget child, {
  String? buildAddress,
  FakeServer? server,
}) async {
  return ProviderScope(
    overrides: await appOverrides(buildAddress: buildAddress, server: server),
    child: child,
  );
}

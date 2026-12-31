import 'package:area/api/api_client.dart';
import 'package:area/session/session_store.dart';
import 'package:area/settings/server_address_store.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

import '../test_helpers.dart';

Future<ProviderContainer> containerWith(
  FakeServer server, {
  String? buildAddress = 'https://area.test',
}) async {
  final container = ProviderContainer.test(
    overrides: await appOverrides(buildAddress: buildAddress, server: server),
  );
  container.listen(sessionProvider, (_, _) {});
  return container;
}

Future<ApiFailure> signInFailure(ProviderContainer container) async {
  try {
    await container.read(sessionActionsProvider).signIn('jmk', 'pw');
  } on ApiFailure catch (failure) {
    return failure;
  }
  fail('signIn did not fail');
}

void main() {
  setUp(useEmptyDeviceStorage);

  test('signIn asks for a mobile session and keeps it', () async {
    final server = FakeServer()
      ..answer('POST', '/sessions', 201, signInAnswer('tok'));
    final container = await containerWith(server);

    await container.read(sessionActionsProvider).signIn('jmk', 'pw');

    expect(server.requests.single.data, {
      'username': 'jmk',
      'password': 'pw',
      'client': 'mobile',
    });
    expect(container.read(sessionProvider)?.token, 'tok');
    expect(container.read(sessionStoreProvider).read()?.token, 'tok');
  });

  test('signIn makes the next calls carry the token', () async {
    final server = FakeServer()
      ..answer('POST', '/sessions', 201, signInAnswer('tok'))
      ..answer('GET', '/workflows', 200, {'workflows': []});
    final container = await containerWith(server);
    await container.read(sessionActionsProvider).signIn('jmk', 'pw');

    await container.read(apiProvider)!.getWorkflowsApi().listWorkflows();

    expect(server.requests.first.headers['Authorization'], isNull);
    expect(server.requests.last.headers['Authorization'], 'Bearer tok');
  });

  test('signIn reports the code of a refused sign-in', () async {
    final server = FakeServer()
      ..answer('POST', '/sessions', 401, {
        'code': 'wrong_credentials',
        'status': 401,
      });
    final container = await containerWith(server);

    final failure = await signInFailure(container);

    expect(failure.kind, ApiFailureKind.server);
    expect(failure.code, 'wrong_credentials');
    expect(container.read(sessionProvider), isNull);
  });

  test('signIn reports an unreachable server', () async {
    final server = FakeServer()..unreachable = true;
    final container = await containerWith(server);

    final failure = await signInFailure(container);

    expect(failure.kind, ApiFailureKind.unreachable);
  });

  test('signIn needs a server address', () async {
    final server = FakeServer();
    final container = await containerWith(server, buildAddress: null);

    final failure = await signInFailure(container);

    expect(failure.kind, ApiFailureKind.noAddress);
    expect(server.requests, isEmpty);
  });

  test('signOut ends the session on the server and on the phone', () async {
    final server = FakeServer()
      ..answer('POST', '/sessions', 201, signInAnswer('tok'))
      ..answer('DELETE', '/sessions/current', 204);
    final container = await containerWith(server);
    await container.read(sessionActionsProvider).signIn('jmk', 'pw');

    await container.read(sessionActionsProvider).signOut();

    final request = server.requests.last;
    expect(request.method, 'DELETE');
    expect(request.headers['Authorization'], 'Bearer tok');
    expect(container.read(sessionProvider), isNull);
    expect(container.read(sessionStoreProvider).read(), isNull);
  });

  test('signOut forgets the session when the server is unreachable', () async {
    final server = FakeServer()
      ..answer('POST', '/sessions', 201, signInAnswer('tok'));
    final container = await containerWith(server);
    await container.read(sessionActionsProvider).signIn('jmk', 'pw');
    server.unreachable = true;

    await container.read(sessionActionsProvider).signOut();

    expect(container.read(sessionProvider), isNull);
  });

  test('a new server address forgets the session without telling the new '
      'server', () async {
    final server = FakeServer()
      ..answer('POST', '/sessions', 201, signInAnswer('tok'));
    final container = await containerWith(server);
    await container.read(sessionActionsProvider).signIn('jmk', 'pw');

    await container
        .read(serverAddressProvider.notifier)
        .save('http://10.0.2.2:8080');
    await pumpEventQueue();

    expect(container.read(sessionProvider), isNull);
    expect(container.read(sessionStoreProvider).read(), isNull);
    expect(server.requests, hasLength(1));
  });
}

import 'package:area/api/api_client.dart';
import 'package:area/settings/server_address_store.dart';
import 'package:dio/dio.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

import '../test_helpers.dart';

DioException dioError(DioExceptionType type, {int? status, Object? body}) {
  final request = RequestOptions(path: '/workflows');
  return DioException(
    requestOptions: request,
    type: type,
    response: status == null
        ? null
        : Response(requestOptions: request, statusCode: status, data: body),
  );
}

final failureCases =
    <({String name, Object error, ApiFailureKind kind, String? code})>[
      (
        name: 'no connection',
        error: dioError(DioExceptionType.connectionError),
        kind: ApiFailureKind.unreachable,
        code: null,
      ),
      (
        name: 'connection too long',
        error: dioError(DioExceptionType.connectionTimeout),
        kind: ApiFailureKind.unreachable,
        code: null,
      ),
      (
        name: 'bad certificate',
        error: dioError(DioExceptionType.badCertificate),
        kind: ApiFailureKind.unreachable,
        code: null,
      ),
      (
        name: 'answer too long',
        error: dioError(DioExceptionType.receiveTimeout),
        kind: ApiFailureKind.timeout,
        code: null,
      ),
      (
        name: 'request too long',
        error: dioError(DioExceptionType.sendTimeout),
        kind: ApiFailureKind.timeout,
        code: null,
      ),
      (
        name: 'reading the answer too long',
        error: dioError(DioExceptionType.transformTimeout),
        kind: ApiFailureKind.timeout,
        code: null,
      ),
      (
        name: 'problem with a code',
        error: dioError(
          DioExceptionType.badResponse,
          status: 401,
          body: {'code': 'wrong_credentials', 'status': 401},
        ),
        kind: ApiFailureKind.server,
        code: 'wrong_credentials',
      ),
      (
        name: 'error with a text body',
        error: dioError(
          DioExceptionType.badResponse,
          status: 502,
          body: 'Bad Gateway',
        ),
        kind: ApiFailureKind.server,
        code: null,
      ),
      (
        name: 'cancelled',
        error: dioError(DioExceptionType.cancel),
        kind: ApiFailureKind.unknown,
        code: null,
      ),
      (
        name: 'not a network error',
        error: const FormatException('bad JSON'),
        kind: ApiFailureKind.unknown,
        code: null,
      ),
    ];

final messageCases = <({ApiFailureKind kind, String message})>[
  (kind: ApiFailureKind.noAddress, message: 'Set the server address first.'),
  (
    kind: ApiFailureKind.unreachable,
    message: 'Cannot reach the server. Check the server address and your connection.',
  ),
  (
    kind: ApiFailureKind.timeout,
    message: 'The server took too long to answer. Try again.',
  ),
  (
    kind: ApiFailureKind.server,
    message: 'The server could not complete the request.',
  ),
  (kind: ApiFailureKind.unknown, message: 'Something went wrong. Try again.'),
];

Future<ProviderContainer> containerWith({String? buildAddress}) async {
  final store = await ServerAddressStore.create();
  return ProviderContainer.test(
    overrides: [
      serverAddressStoreProvider.overrideWithValue(store),
      buildServerAddressProvider.overrideWithValue(buildAddress),
    ],
  );
}

void main() {
  setUp(useEmptyDeviceStorage);

  test('apiProvider gives no client without an address', () async {
    final container = await containerWith();

    expect(container.read(apiProvider), isNull);
  });

  test('apiProvider calls the current address', () async {
    final container = await containerWith(buildAddress: 'https://area.test');

    final options = container.read(apiProvider)!.dio.options;

    expect(options.baseUrl, 'https://area.test');
    expect(options.connectTimeout, requestTimeout);
    expect(options.receiveTimeout, requestTimeout);
  });

  test('apiProvider follows a new address', () async {
    final container = await containerWith(buildAddress: 'https://area.test');
    container.listen(apiProvider, (_, _) {});

    await container
        .read(serverAddressProvider.notifier)
        .save('http://10.0.2.2:8080');

    expect(
      container.read(apiProvider)!.dio.options.baseUrl,
      'http://10.0.2.2:8080',
    );
  });

  for (final tc in failureCases) {
    test('ApiFailure.from: ${tc.name}', () {
      final failure = ApiFailure.from(tc.error);

      expect(failure.kind, tc.kind);
      expect(failure.code, tc.code);
    });
  }

  test('ApiFailure.from keeps the status of a server error', () {
    final failure = ApiFailure.from(
      dioError(DioExceptionType.badResponse, status: 503),
    );

    expect(failure.status, 503);
  });

  for (final tc in messageCases) {
    test('ApiFailure.message: ${tc.kind.name}', () {
      expect(ApiFailure(tc.kind).message, tc.message);
    });
  }
}

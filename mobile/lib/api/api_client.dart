import 'package:area_api/area_api.dart';
import 'package:dio/dio.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../session/session_store.dart';
import '../settings/server_address_store.dart';

const requestTimeout = Duration(seconds: 10);

final httpAdapterProvider = Provider<HttpClientAdapter?>((ref) => null);

final apiProvider = Provider<AreaApi?>((ref) {
  final address = ref.watch(serverAddressProvider);
  if (address == null) {
    return null;
  }
  final dio = Dio(
    BaseOptions(
      baseUrl: address,
      connectTimeout: requestTimeout,
      sendTimeout: requestTimeout,
      receiveTimeout: requestTimeout,
    ),
  );
  final adapter = ref.watch(httpAdapterProvider);
  if (adapter != null) {
    dio.httpClientAdapter = adapter;
  }
  final api = AreaApi(dio: dio);
  final token = ref.watch(sessionProvider.select((session) => session?.token));
  if (token != null) {
    api.setBearerAuth('bearer', token);
  }
  ref.onDispose(dio.close);
  return api;
});

enum ApiFailureKind { noAddress, unreachable, timeout, server, unknown }

class ApiFailure implements Exception {
  const ApiFailure(this.kind, {this.code, this.status});

  factory ApiFailure.from(Object error) {
    if (error is ApiFailure) {
      return error;
    }
    if (error is! DioException) {
      return const ApiFailure(ApiFailureKind.unknown);
    }
    return switch (error.type) {
      DioExceptionType.connectionError ||
      DioExceptionType.connectionTimeout ||
      DioExceptionType.badCertificate => const ApiFailure(
        ApiFailureKind.unreachable,
      ),
      DioExceptionType.sendTimeout ||
      DioExceptionType.receiveTimeout ||
      DioExceptionType.transformTimeout => const ApiFailure(
        ApiFailureKind.timeout,
      ),
      DioExceptionType.badResponse => ApiFailure(
        ApiFailureKind.server,
        code: _problemCode(error.response?.data),
        status: error.response?.statusCode,
      ),
      DioExceptionType.cancel ||
      DioExceptionType.unknown => const ApiFailure(ApiFailureKind.unknown),
    };
  }

  final ApiFailureKind kind;
  final String? code;
  final int? status;

  String get message => switch (kind) {
    ApiFailureKind.noAddress => 'Set the server address first.',
    ApiFailureKind.unreachable =>
      'Cannot reach the server. Check the server address and your connection.',
    ApiFailureKind.timeout => 'The server took too long to answer. Try again.',
    ApiFailureKind.server => 'The server could not complete the request.',
    ApiFailureKind.unknown => 'Something went wrong. Try again.',
  };

  static String? _problemCode(Object? body) {
    if (body is Map && body['code'] is String) {
      return body['code'] as String;
    }
    return null;
  }

  @override
  String toString() => 'ApiFailure($kind, code: $code, status: $status)';
}

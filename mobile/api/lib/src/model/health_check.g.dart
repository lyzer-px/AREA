// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'health_check.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

const HealthCheckStatusEnum _$healthCheckStatusEnum_up =
    const HealthCheckStatusEnum._('up');
const HealthCheckStatusEnum _$healthCheckStatusEnum_down =
    const HealthCheckStatusEnum._('down');

HealthCheckStatusEnum _$healthCheckStatusEnumValueOf(String name) {
  switch (name) {
    case 'up':
      return _$healthCheckStatusEnum_up;
    case 'down':
      return _$healthCheckStatusEnum_down;
    default:
      throw ArgumentError(name);
  }
}

final BuiltSet<HealthCheckStatusEnum> _$healthCheckStatusEnumValues =
    BuiltSet<HealthCheckStatusEnum>(const <HealthCheckStatusEnum>[
  _$healthCheckStatusEnum_up,
  _$healthCheckStatusEnum_down,
]);

Serializer<HealthCheckStatusEnum> _$healthCheckStatusEnumSerializer =
    _$HealthCheckStatusEnumSerializer();

class _$HealthCheckStatusEnumSerializer
    implements PrimitiveSerializer<HealthCheckStatusEnum> {
  static const Map<String, Object> _toWire = const <String, Object>{
    'up': 'up',
    'down': 'down',
  };
  static const Map<Object, String> _fromWire = const <Object, String>{
    'up': 'up',
    'down': 'down',
  };

  @override
  final Iterable<Type> types = const <Type>[HealthCheckStatusEnum];
  @override
  final String wireName = 'HealthCheckStatusEnum';

  @override
  Object serialize(Serializers serializers, HealthCheckStatusEnum object,
          {FullType specifiedType = FullType.unspecified}) =>
      _toWire[object.name] ?? object.name;

  @override
  HealthCheckStatusEnum deserialize(Serializers serializers, Object serialized,
          {FullType specifiedType = FullType.unspecified}) =>
      HealthCheckStatusEnum.valueOf(
          _fromWire[serialized] ?? (serialized is String ? serialized : ''));
}

class _$HealthCheck extends HealthCheck {
  @override
  final String? error;
  @override
  final int? latencyMs;
  @override
  final HealthCheckStatusEnum status;

  factory _$HealthCheck([void Function(HealthCheckBuilder)? updates]) =>
      (HealthCheckBuilder()..update(updates))._build();

  _$HealthCheck._({this.error, this.latencyMs, required this.status})
      : super._();
  @override
  HealthCheck rebuild(void Function(HealthCheckBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  HealthCheckBuilder toBuilder() => HealthCheckBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is HealthCheck &&
        error == other.error &&
        latencyMs == other.latencyMs &&
        status == other.status;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, error.hashCode);
    _$hash = $jc(_$hash, latencyMs.hashCode);
    _$hash = $jc(_$hash, status.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'HealthCheck')
          ..add('error', error)
          ..add('latencyMs', latencyMs)
          ..add('status', status))
        .toString();
  }
}

class HealthCheckBuilder implements Builder<HealthCheck, HealthCheckBuilder> {
  _$HealthCheck? _$v;

  String? _error;
  String? get error => _$this._error;
  set error(String? error) => _$this._error = error;

  int? _latencyMs;
  int? get latencyMs => _$this._latencyMs;
  set latencyMs(int? latencyMs) => _$this._latencyMs = latencyMs;

  HealthCheckStatusEnum? _status;
  HealthCheckStatusEnum? get status => _$this._status;
  set status(HealthCheckStatusEnum? status) => _$this._status = status;

  HealthCheckBuilder() {
    HealthCheck._defaults(this);
  }

  HealthCheckBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _error = $v.error;
      _latencyMs = $v.latencyMs;
      _status = $v.status;
      _$v = null;
    }
    return this;
  }

  @override
  void replace(HealthCheck other) {
    _$v = other as _$HealthCheck;
  }

  @override
  void update(void Function(HealthCheckBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  HealthCheck build() => _build();

  _$HealthCheck _build() {
    final _$result = _$v ??
        _$HealthCheck._(
          error: error,
          latencyMs: latencyMs,
          status: BuiltValueNullFieldError.checkNotNull(
              status, r'HealthCheck', 'status'),
        );
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

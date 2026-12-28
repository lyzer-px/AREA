// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'health_output_body.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

const HealthOutputBodyStatusEnum _$healthOutputBodyStatusEnum_up =
    const HealthOutputBodyStatusEnum._('up');
const HealthOutputBodyStatusEnum _$healthOutputBodyStatusEnum_degraded =
    const HealthOutputBodyStatusEnum._('degraded');
const HealthOutputBodyStatusEnum _$healthOutputBodyStatusEnum_down =
    const HealthOutputBodyStatusEnum._('down');

HealthOutputBodyStatusEnum _$healthOutputBodyStatusEnumValueOf(String name) {
  switch (name) {
    case 'up':
      return _$healthOutputBodyStatusEnum_up;
    case 'degraded':
      return _$healthOutputBodyStatusEnum_degraded;
    case 'down':
      return _$healthOutputBodyStatusEnum_down;
    default:
      throw ArgumentError(name);
  }
}

final BuiltSet<HealthOutputBodyStatusEnum> _$healthOutputBodyStatusEnumValues =
    BuiltSet<HealthOutputBodyStatusEnum>(const <HealthOutputBodyStatusEnum>[
  _$healthOutputBodyStatusEnum_up,
  _$healthOutputBodyStatusEnum_degraded,
  _$healthOutputBodyStatusEnum_down,
]);

Serializer<HealthOutputBodyStatusEnum> _$healthOutputBodyStatusEnumSerializer =
    _$HealthOutputBodyStatusEnumSerializer();

class _$HealthOutputBodyStatusEnumSerializer
    implements PrimitiveSerializer<HealthOutputBodyStatusEnum> {
  static const Map<String, Object> _toWire = const <String, Object>{
    'up': 'up',
    'degraded': 'degraded',
    'down': 'down',
  };
  static const Map<Object, String> _fromWire = const <Object, String>{
    'up': 'up',
    'degraded': 'degraded',
    'down': 'down',
  };

  @override
  final Iterable<Type> types = const <Type>[HealthOutputBodyStatusEnum];
  @override
  final String wireName = 'HealthOutputBodyStatusEnum';

  @override
  Object serialize(Serializers serializers, HealthOutputBodyStatusEnum object,
          {FullType specifiedType = FullType.unspecified}) =>
      _toWire[object.name] ?? object.name;

  @override
  HealthOutputBodyStatusEnum deserialize(
          Serializers serializers, Object serialized,
          {FullType specifiedType = FullType.unspecified}) =>
      HealthOutputBodyStatusEnum.valueOf(
          _fromWire[serialized] ?? (serialized is String ? serialized : ''));
}

class _$HealthOutputBody extends HealthOutputBody {
  @override
  final BuiltMap<String, HealthCheck> checks;
  @override
  final HealthOutputBodyStatusEnum status;
  @override
  final String version;

  factory _$HealthOutputBody(
          [void Function(HealthOutputBodyBuilder)? updates]) =>
      (HealthOutputBodyBuilder()..update(updates))._build();

  _$HealthOutputBody._(
      {required this.checks, required this.status, required this.version})
      : super._();
  @override
  HealthOutputBody rebuild(void Function(HealthOutputBodyBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  HealthOutputBodyBuilder toBuilder() =>
      HealthOutputBodyBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is HealthOutputBody &&
        checks == other.checks &&
        status == other.status &&
        version == other.version;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, checks.hashCode);
    _$hash = $jc(_$hash, status.hashCode);
    _$hash = $jc(_$hash, version.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'HealthOutputBody')
          ..add('checks', checks)
          ..add('status', status)
          ..add('version', version))
        .toString();
  }
}

class HealthOutputBodyBuilder
    implements Builder<HealthOutputBody, HealthOutputBodyBuilder> {
  _$HealthOutputBody? _$v;

  MapBuilder<String, HealthCheck>? _checks;
  MapBuilder<String, HealthCheck> get checks =>
      _$this._checks ??= MapBuilder<String, HealthCheck>();
  set checks(MapBuilder<String, HealthCheck>? checks) =>
      _$this._checks = checks;

  HealthOutputBodyStatusEnum? _status;
  HealthOutputBodyStatusEnum? get status => _$this._status;
  set status(HealthOutputBodyStatusEnum? status) => _$this._status = status;

  String? _version;
  String? get version => _$this._version;
  set version(String? version) => _$this._version = version;

  HealthOutputBodyBuilder() {
    HealthOutputBody._defaults(this);
  }

  HealthOutputBodyBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _checks = $v.checks.toBuilder();
      _status = $v.status;
      _version = $v.version;
      _$v = null;
    }
    return this;
  }

  @override
  void replace(HealthOutputBody other) {
    _$v = other as _$HealthOutputBody;
  }

  @override
  void update(void Function(HealthOutputBodyBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  HealthOutputBody build() => _build();

  _$HealthOutputBody _build() {
    _$HealthOutputBody _$result;
    try {
      _$result = _$v ??
          _$HealthOutputBody._(
            checks: checks.build(),
            status: BuiltValueNullFieldError.checkNotNull(
                status, r'HealthOutputBody', 'status'),
            version: BuiltValueNullFieldError.checkNotNull(
                version, r'HealthOutputBody', 'version'),
          );
    } catch (_) {
      late String _$failedField;
      try {
        _$failedField = 'checks';
        checks.build();
      } catch (e) {
        throw BuiltValueNestedFieldError(
            r'HealthOutputBody', _$failedField, e.toString());
      }
      rethrow;
    }
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

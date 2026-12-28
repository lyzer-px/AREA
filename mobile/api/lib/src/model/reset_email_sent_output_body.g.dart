// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'reset_email_sent_output_body.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

const ResetEmailSentOutputBodyStatusEnum
    _$resetEmailSentOutputBodyStatusEnum_resetEmailSent =
    const ResetEmailSentOutputBodyStatusEnum._('resetEmailSent');

ResetEmailSentOutputBodyStatusEnum _$resetEmailSentOutputBodyStatusEnumValueOf(
    String name) {
  switch (name) {
    case 'resetEmailSent':
      return _$resetEmailSentOutputBodyStatusEnum_resetEmailSent;
    default:
      throw ArgumentError(name);
  }
}

final BuiltSet<ResetEmailSentOutputBodyStatusEnum>
    _$resetEmailSentOutputBodyStatusEnumValues = BuiltSet<
        ResetEmailSentOutputBodyStatusEnum>(const <ResetEmailSentOutputBodyStatusEnum>[
  _$resetEmailSentOutputBodyStatusEnum_resetEmailSent,
]);

Serializer<ResetEmailSentOutputBodyStatusEnum>
    _$resetEmailSentOutputBodyStatusEnumSerializer =
    _$ResetEmailSentOutputBodyStatusEnumSerializer();

class _$ResetEmailSentOutputBodyStatusEnumSerializer
    implements PrimitiveSerializer<ResetEmailSentOutputBodyStatusEnum> {
  static const Map<String, Object> _toWire = const <String, Object>{
    'resetEmailSent': 'reset_email_sent',
  };
  static const Map<Object, String> _fromWire = const <Object, String>{
    'reset_email_sent': 'resetEmailSent',
  };

  @override
  final Iterable<Type> types = const <Type>[ResetEmailSentOutputBodyStatusEnum];
  @override
  final String wireName = 'ResetEmailSentOutputBodyStatusEnum';

  @override
  Object serialize(
          Serializers serializers, ResetEmailSentOutputBodyStatusEnum object,
          {FullType specifiedType = FullType.unspecified}) =>
      _toWire[object.name] ?? object.name;

  @override
  ResetEmailSentOutputBodyStatusEnum deserialize(
          Serializers serializers, Object serialized,
          {FullType specifiedType = FullType.unspecified}) =>
      ResetEmailSentOutputBodyStatusEnum.valueOf(
          _fromWire[serialized] ?? (serialized is String ? serialized : ''));
}

class _$ResetEmailSentOutputBody extends ResetEmailSentOutputBody {
  @override
  final ResetEmailSentOutputBodyStatusEnum status;

  factory _$ResetEmailSentOutputBody(
          [void Function(ResetEmailSentOutputBodyBuilder)? updates]) =>
      (ResetEmailSentOutputBodyBuilder()..update(updates))._build();

  _$ResetEmailSentOutputBody._({required this.status}) : super._();
  @override
  ResetEmailSentOutputBody rebuild(
          void Function(ResetEmailSentOutputBodyBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  ResetEmailSentOutputBodyBuilder toBuilder() =>
      ResetEmailSentOutputBodyBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is ResetEmailSentOutputBody && status == other.status;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, status.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'ResetEmailSentOutputBody')
          ..add('status', status))
        .toString();
  }
}

class ResetEmailSentOutputBodyBuilder
    implements
        Builder<ResetEmailSentOutputBody, ResetEmailSentOutputBodyBuilder> {
  _$ResetEmailSentOutputBody? _$v;

  ResetEmailSentOutputBodyStatusEnum? _status;
  ResetEmailSentOutputBodyStatusEnum? get status => _$this._status;
  set status(ResetEmailSentOutputBodyStatusEnum? status) =>
      _$this._status = status;

  ResetEmailSentOutputBodyBuilder() {
    ResetEmailSentOutputBody._defaults(this);
  }

  ResetEmailSentOutputBodyBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _status = $v.status;
      _$v = null;
    }
    return this;
  }

  @override
  void replace(ResetEmailSentOutputBody other) {
    _$v = other as _$ResetEmailSentOutputBody;
  }

  @override
  void update(void Function(ResetEmailSentOutputBodyBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  ResetEmailSentOutputBody build() => _build();

  _$ResetEmailSentOutputBody _build() {
    final _$result = _$v ??
        _$ResetEmailSentOutputBody._(
          status: BuiltValueNullFieldError.checkNotNull(
              status, r'ResetEmailSentOutputBody', 'status'),
        );
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'confirmation_sent_output_body.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

const ConfirmationSentOutputBodyStatusEnum
    _$confirmationSentOutputBodyStatusEnum_confirmationSent =
    const ConfirmationSentOutputBodyStatusEnum._('confirmationSent');

ConfirmationSentOutputBodyStatusEnum
    _$confirmationSentOutputBodyStatusEnumValueOf(String name) {
  switch (name) {
    case 'confirmationSent':
      return _$confirmationSentOutputBodyStatusEnum_confirmationSent;
    default:
      throw ArgumentError(name);
  }
}

final BuiltSet<ConfirmationSentOutputBodyStatusEnum>
    _$confirmationSentOutputBodyStatusEnumValues = BuiltSet<
        ConfirmationSentOutputBodyStatusEnum>(const <ConfirmationSentOutputBodyStatusEnum>[
  _$confirmationSentOutputBodyStatusEnum_confirmationSent,
]);

Serializer<ConfirmationSentOutputBodyStatusEnum>
    _$confirmationSentOutputBodyStatusEnumSerializer =
    _$ConfirmationSentOutputBodyStatusEnumSerializer();

class _$ConfirmationSentOutputBodyStatusEnumSerializer
    implements PrimitiveSerializer<ConfirmationSentOutputBodyStatusEnum> {
  static const Map<String, Object> _toWire = const <String, Object>{
    'confirmationSent': 'confirmation_sent',
  };
  static const Map<Object, String> _fromWire = const <Object, String>{
    'confirmation_sent': 'confirmationSent',
  };

  @override
  final Iterable<Type> types = const <Type>[
    ConfirmationSentOutputBodyStatusEnum
  ];
  @override
  final String wireName = 'ConfirmationSentOutputBodyStatusEnum';

  @override
  Object serialize(
          Serializers serializers, ConfirmationSentOutputBodyStatusEnum object,
          {FullType specifiedType = FullType.unspecified}) =>
      _toWire[object.name] ?? object.name;

  @override
  ConfirmationSentOutputBodyStatusEnum deserialize(
          Serializers serializers, Object serialized,
          {FullType specifiedType = FullType.unspecified}) =>
      ConfirmationSentOutputBodyStatusEnum.valueOf(
          _fromWire[serialized] ?? (serialized is String ? serialized : ''));
}

class _$ConfirmationSentOutputBody extends ConfirmationSentOutputBody {
  @override
  final ConfirmationSentOutputBodyStatusEnum status;

  factory _$ConfirmationSentOutputBody(
          [void Function(ConfirmationSentOutputBodyBuilder)? updates]) =>
      (ConfirmationSentOutputBodyBuilder()..update(updates))._build();

  _$ConfirmationSentOutputBody._({required this.status}) : super._();
  @override
  ConfirmationSentOutputBody rebuild(
          void Function(ConfirmationSentOutputBodyBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  ConfirmationSentOutputBodyBuilder toBuilder() =>
      ConfirmationSentOutputBodyBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is ConfirmationSentOutputBody && status == other.status;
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
    return (newBuiltValueToStringHelper(r'ConfirmationSentOutputBody')
          ..add('status', status))
        .toString();
  }
}

class ConfirmationSentOutputBodyBuilder
    implements
        Builder<ConfirmationSentOutputBody, ConfirmationSentOutputBodyBuilder> {
  _$ConfirmationSentOutputBody? _$v;

  ConfirmationSentOutputBodyStatusEnum? _status;
  ConfirmationSentOutputBodyStatusEnum? get status => _$this._status;
  set status(ConfirmationSentOutputBodyStatusEnum? status) =>
      _$this._status = status;

  ConfirmationSentOutputBodyBuilder() {
    ConfirmationSentOutputBody._defaults(this);
  }

  ConfirmationSentOutputBodyBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _status = $v.status;
      _$v = null;
    }
    return this;
  }

  @override
  void replace(ConfirmationSentOutputBody other) {
    _$v = other as _$ConfirmationSentOutputBody;
  }

  @override
  void update(void Function(ConfirmationSentOutputBodyBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  ConfirmationSentOutputBody build() => _build();

  _$ConfirmationSentOutputBody _build() {
    final _$result = _$v ??
        _$ConfirmationSentOutputBody._(
          status: BuiltValueNullFieldError.checkNotNull(
              status, r'ConfirmationSentOutputBody', 'status'),
        );
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

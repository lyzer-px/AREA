// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'key_output.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

const KeyOutputTypeEnum _$keyOutputTypeEnum_string =
    const KeyOutputTypeEnum._('string');
const KeyOutputTypeEnum _$keyOutputTypeEnum_integer =
    const KeyOutputTypeEnum._('integer');
const KeyOutputTypeEnum _$keyOutputTypeEnum_listOfStrings =
    const KeyOutputTypeEnum._('listOfStrings');

KeyOutputTypeEnum _$keyOutputTypeEnumValueOf(String name) {
  switch (name) {
    case 'string':
      return _$keyOutputTypeEnum_string;
    case 'integer':
      return _$keyOutputTypeEnum_integer;
    case 'listOfStrings':
      return _$keyOutputTypeEnum_listOfStrings;
    default:
      throw ArgumentError(name);
  }
}

final BuiltSet<KeyOutputTypeEnum> _$keyOutputTypeEnumValues =
    BuiltSet<KeyOutputTypeEnum>(const <KeyOutputTypeEnum>[
  _$keyOutputTypeEnum_string,
  _$keyOutputTypeEnum_integer,
  _$keyOutputTypeEnum_listOfStrings,
]);

Serializer<KeyOutputTypeEnum> _$keyOutputTypeEnumSerializer =
    _$KeyOutputTypeEnumSerializer();

class _$KeyOutputTypeEnumSerializer
    implements PrimitiveSerializer<KeyOutputTypeEnum> {
  static const Map<String, Object> _toWire = const <String, Object>{
    'string': 'string',
    'integer': 'integer',
    'listOfStrings': 'list of strings',
  };
  static const Map<Object, String> _fromWire = const <Object, String>{
    'string': 'string',
    'integer': 'integer',
    'list of strings': 'listOfStrings',
  };

  @override
  final Iterable<Type> types = const <Type>[KeyOutputTypeEnum];
  @override
  final String wireName = 'KeyOutputTypeEnum';

  @override
  Object serialize(Serializers serializers, KeyOutputTypeEnum object,
          {FullType specifiedType = FullType.unspecified}) =>
      _toWire[object.name] ?? object.name;

  @override
  KeyOutputTypeEnum deserialize(Serializers serializers, Object serialized,
          {FullType specifiedType = FullType.unspecified}) =>
      KeyOutputTypeEnum.valueOf(
          _fromWire[serialized] ?? (serialized is String ? serialized : ''));
}

class _$KeyOutput extends KeyOutput {
  @override
  final String key;
  @override
  final KeyOutputTypeEnum type;

  factory _$KeyOutput([void Function(KeyOutputBuilder)? updates]) =>
      (KeyOutputBuilder()..update(updates))._build();

  _$KeyOutput._({required this.key, required this.type}) : super._();
  @override
  KeyOutput rebuild(void Function(KeyOutputBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  KeyOutputBuilder toBuilder() => KeyOutputBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is KeyOutput && key == other.key && type == other.type;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, key.hashCode);
    _$hash = $jc(_$hash, type.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'KeyOutput')
          ..add('key', key)
          ..add('type', type))
        .toString();
  }
}

class KeyOutputBuilder implements Builder<KeyOutput, KeyOutputBuilder> {
  _$KeyOutput? _$v;

  String? _key;
  String? get key => _$this._key;
  set key(String? key) => _$this._key = key;

  KeyOutputTypeEnum? _type;
  KeyOutputTypeEnum? get type => _$this._type;
  set type(KeyOutputTypeEnum? type) => _$this._type = type;

  KeyOutputBuilder() {
    KeyOutput._defaults(this);
  }

  KeyOutputBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _key = $v.key;
      _type = $v.type;
      _$v = null;
    }
    return this;
  }

  @override
  void replace(KeyOutput other) {
    _$v = other as _$KeyOutput;
  }

  @override
  void update(void Function(KeyOutputBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  KeyOutput build() => _build();

  _$KeyOutput _build() {
    final _$result = _$v ??
        _$KeyOutput._(
          key: BuiltValueNullFieldError.checkNotNull(key, r'KeyOutput', 'key'),
          type:
              BuiltValueNullFieldError.checkNotNull(type, r'KeyOutput', 'type'),
        );
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

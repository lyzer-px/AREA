// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'field_output.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

const FieldOutputTypeEnum _$fieldOutputTypeEnum_string =
    const FieldOutputTypeEnum._('string');
const FieldOutputTypeEnum _$fieldOutputTypeEnum_integer =
    const FieldOutputTypeEnum._('integer');
const FieldOutputTypeEnum _$fieldOutputTypeEnum_listOfStrings =
    const FieldOutputTypeEnum._('listOfStrings');

FieldOutputTypeEnum _$fieldOutputTypeEnumValueOf(String name) {
  switch (name) {
    case 'string':
      return _$fieldOutputTypeEnum_string;
    case 'integer':
      return _$fieldOutputTypeEnum_integer;
    case 'listOfStrings':
      return _$fieldOutputTypeEnum_listOfStrings;
    default:
      throw ArgumentError(name);
  }
}

final BuiltSet<FieldOutputTypeEnum> _$fieldOutputTypeEnumValues =
    BuiltSet<FieldOutputTypeEnum>(const <FieldOutputTypeEnum>[
  _$fieldOutputTypeEnum_string,
  _$fieldOutputTypeEnum_integer,
  _$fieldOutputTypeEnum_listOfStrings,
]);

Serializer<FieldOutputTypeEnum> _$fieldOutputTypeEnumSerializer =
    _$FieldOutputTypeEnumSerializer();

class _$FieldOutputTypeEnumSerializer
    implements PrimitiveSerializer<FieldOutputTypeEnum> {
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
  final Iterable<Type> types = const <Type>[FieldOutputTypeEnum];
  @override
  final String wireName = 'FieldOutputTypeEnum';

  @override
  Object serialize(Serializers serializers, FieldOutputTypeEnum object,
          {FullType specifiedType = FullType.unspecified}) =>
      _toWire[object.name] ?? object.name;

  @override
  FieldOutputTypeEnum deserialize(Serializers serializers, Object serialized,
          {FullType specifiedType = FullType.unspecified}) =>
      FieldOutputTypeEnum.valueOf(
          _fromWire[serialized] ?? (serialized is String ? serialized : ''));
}

class _$FieldOutput extends FieldOutput {
  @override
  final String name;
  @override
  final BuiltList<String>? options;
  @override
  final bool required_;
  @override
  final FieldOutputTypeEnum type;

  factory _$FieldOutput([void Function(FieldOutputBuilder)? updates]) =>
      (FieldOutputBuilder()..update(updates))._build();

  _$FieldOutput._(
      {required this.name,
      this.options,
      required this.required_,
      required this.type})
      : super._();
  @override
  FieldOutput rebuild(void Function(FieldOutputBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  FieldOutputBuilder toBuilder() => FieldOutputBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is FieldOutput &&
        name == other.name &&
        options == other.options &&
        required_ == other.required_ &&
        type == other.type;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, name.hashCode);
    _$hash = $jc(_$hash, options.hashCode);
    _$hash = $jc(_$hash, required_.hashCode);
    _$hash = $jc(_$hash, type.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'FieldOutput')
          ..add('name', name)
          ..add('options', options)
          ..add('required_', required_)
          ..add('type', type))
        .toString();
  }
}

class FieldOutputBuilder implements Builder<FieldOutput, FieldOutputBuilder> {
  _$FieldOutput? _$v;

  String? _name;
  String? get name => _$this._name;
  set name(String? name) => _$this._name = name;

  ListBuilder<String>? _options;
  ListBuilder<String> get options => _$this._options ??= ListBuilder<String>();
  set options(ListBuilder<String>? options) => _$this._options = options;

  bool? _required_;
  bool? get required_ => _$this._required_;
  set required_(bool? required_) => _$this._required_ = required_;

  FieldOutputTypeEnum? _type;
  FieldOutputTypeEnum? get type => _$this._type;
  set type(FieldOutputTypeEnum? type) => _$this._type = type;

  FieldOutputBuilder() {
    FieldOutput._defaults(this);
  }

  FieldOutputBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _name = $v.name;
      _options = $v.options?.toBuilder();
      _required_ = $v.required_;
      _type = $v.type;
      _$v = null;
    }
    return this;
  }

  @override
  void replace(FieldOutput other) {
    _$v = other as _$FieldOutput;
  }

  @override
  void update(void Function(FieldOutputBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  FieldOutput build() => _build();

  _$FieldOutput _build() {
    _$FieldOutput _$result;
    try {
      _$result = _$v ??
          _$FieldOutput._(
            name: BuiltValueNullFieldError.checkNotNull(
                name, r'FieldOutput', 'name'),
            options: _options?.build(),
            required_: BuiltValueNullFieldError.checkNotNull(
                required_, r'FieldOutput', 'required_'),
            type: BuiltValueNullFieldError.checkNotNull(
                type, r'FieldOutput', 'type'),
          );
    } catch (_) {
      late String _$failedField;
      try {
        _$failedField = 'options';
        _options?.build();
      } catch (e) {
        throw BuiltValueNestedFieldError(
            r'FieldOutput', _$failedField, e.toString());
      }
      rethrow;
    }
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

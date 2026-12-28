// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'action_output.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

const ActionOutputDetectionEnum _$actionOutputDetectionEnum_webhook =
    const ActionOutputDetectionEnum._('webhook');
const ActionOutputDetectionEnum _$actionOutputDetectionEnum_push =
    const ActionOutputDetectionEnum._('push');
const ActionOutputDetectionEnum _$actionOutputDetectionEnum_polling =
    const ActionOutputDetectionEnum._('polling');
const ActionOutputDetectionEnum _$actionOutputDetectionEnum_clock =
    const ActionOutputDetectionEnum._('clock');

ActionOutputDetectionEnum _$actionOutputDetectionEnumValueOf(String name) {
  switch (name) {
    case 'webhook':
      return _$actionOutputDetectionEnum_webhook;
    case 'push':
      return _$actionOutputDetectionEnum_push;
    case 'polling':
      return _$actionOutputDetectionEnum_polling;
    case 'clock':
      return _$actionOutputDetectionEnum_clock;
    default:
      throw ArgumentError(name);
  }
}

final BuiltSet<ActionOutputDetectionEnum> _$actionOutputDetectionEnumValues =
    BuiltSet<ActionOutputDetectionEnum>(const <ActionOutputDetectionEnum>[
  _$actionOutputDetectionEnum_webhook,
  _$actionOutputDetectionEnum_push,
  _$actionOutputDetectionEnum_polling,
  _$actionOutputDetectionEnum_clock,
]);

Serializer<ActionOutputDetectionEnum> _$actionOutputDetectionEnumSerializer =
    _$ActionOutputDetectionEnumSerializer();

class _$ActionOutputDetectionEnumSerializer
    implements PrimitiveSerializer<ActionOutputDetectionEnum> {
  static const Map<String, Object> _toWire = const <String, Object>{
    'webhook': 'webhook',
    'push': 'push',
    'polling': 'polling',
    'clock': 'clock',
  };
  static const Map<Object, String> _fromWire = const <Object, String>{
    'webhook': 'webhook',
    'push': 'push',
    'polling': 'polling',
    'clock': 'clock',
  };

  @override
  final Iterable<Type> types = const <Type>[ActionOutputDetectionEnum];
  @override
  final String wireName = 'ActionOutputDetectionEnum';

  @override
  Object serialize(Serializers serializers, ActionOutputDetectionEnum object,
          {FullType specifiedType = FullType.unspecified}) =>
      _toWire[object.name] ?? object.name;

  @override
  ActionOutputDetectionEnum deserialize(
          Serializers serializers, Object serialized,
          {FullType specifiedType = FullType.unspecified}) =>
      ActionOutputDetectionEnum.valueOf(
          _fromWire[serialized] ?? (serialized is String ? serialized : ''));
}

class _$ActionOutput extends ActionOutput {
  @override
  final ActionOutputDetectionEnum detection;
  @override
  final BuiltList<FieldOutput>? fields;
  @override
  final BuiltList<KeyOutput>? publishes;

  factory _$ActionOutput([void Function(ActionOutputBuilder)? updates]) =>
      (ActionOutputBuilder()..update(updates))._build();

  _$ActionOutput._({required this.detection, this.fields, this.publishes})
      : super._();
  @override
  ActionOutput rebuild(void Function(ActionOutputBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  ActionOutputBuilder toBuilder() => ActionOutputBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is ActionOutput &&
        detection == other.detection &&
        fields == other.fields &&
        publishes == other.publishes;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, detection.hashCode);
    _$hash = $jc(_$hash, fields.hashCode);
    _$hash = $jc(_$hash, publishes.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'ActionOutput')
          ..add('detection', detection)
          ..add('fields', fields)
          ..add('publishes', publishes))
        .toString();
  }
}

class ActionOutputBuilder
    implements Builder<ActionOutput, ActionOutputBuilder> {
  _$ActionOutput? _$v;

  ActionOutputDetectionEnum? _detection;
  ActionOutputDetectionEnum? get detection => _$this._detection;
  set detection(ActionOutputDetectionEnum? detection) =>
      _$this._detection = detection;

  ListBuilder<FieldOutput>? _fields;
  ListBuilder<FieldOutput> get fields =>
      _$this._fields ??= ListBuilder<FieldOutput>();
  set fields(ListBuilder<FieldOutput>? fields) => _$this._fields = fields;

  ListBuilder<KeyOutput>? _publishes;
  ListBuilder<KeyOutput> get publishes =>
      _$this._publishes ??= ListBuilder<KeyOutput>();
  set publishes(ListBuilder<KeyOutput>? publishes) =>
      _$this._publishes = publishes;

  ActionOutputBuilder() {
    ActionOutput._defaults(this);
  }

  ActionOutputBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _detection = $v.detection;
      _fields = $v.fields?.toBuilder();
      _publishes = $v.publishes?.toBuilder();
      _$v = null;
    }
    return this;
  }

  @override
  void replace(ActionOutput other) {
    _$v = other as _$ActionOutput;
  }

  @override
  void update(void Function(ActionOutputBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  ActionOutput build() => _build();

  _$ActionOutput _build() {
    _$ActionOutput _$result;
    try {
      _$result = _$v ??
          _$ActionOutput._(
            detection: BuiltValueNullFieldError.checkNotNull(
                detection, r'ActionOutput', 'detection'),
            fields: _fields?.build(),
            publishes: _publishes?.build(),
          );
    } catch (_) {
      late String _$failedField;
      try {
        _$failedField = 'fields';
        _fields?.build();
        _$failedField = 'publishes';
        _publishes?.build();
      } catch (e) {
        throw BuiltValueNestedFieldError(
            r'ActionOutput', _$failedField, e.toString());
      }
      rethrow;
    }
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

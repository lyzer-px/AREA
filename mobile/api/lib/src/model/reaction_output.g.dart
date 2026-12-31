// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'reaction_output.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

class _$ReactionOutput extends ReactionOutput {
  @override
  final BuiltList<FieldOutput>? fields;
  @override
  final BuiltList<KeyOutput>? publishes;

  factory _$ReactionOutput([void Function(ReactionOutputBuilder)? updates]) =>
      (ReactionOutputBuilder()..update(updates))._build();

  _$ReactionOutput._({this.fields, this.publishes}) : super._();
  @override
  ReactionOutput rebuild(void Function(ReactionOutputBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  ReactionOutputBuilder toBuilder() => ReactionOutputBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is ReactionOutput &&
        fields == other.fields &&
        publishes == other.publishes;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, fields.hashCode);
    _$hash = $jc(_$hash, publishes.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'ReactionOutput')
          ..add('fields', fields)
          ..add('publishes', publishes))
        .toString();
  }
}

class ReactionOutputBuilder
    implements Builder<ReactionOutput, ReactionOutputBuilder> {
  _$ReactionOutput? _$v;

  ListBuilder<FieldOutput>? _fields;
  ListBuilder<FieldOutput> get fields =>
      _$this._fields ??= ListBuilder<FieldOutput>();
  set fields(ListBuilder<FieldOutput>? fields) => _$this._fields = fields;

  ListBuilder<KeyOutput>? _publishes;
  ListBuilder<KeyOutput> get publishes =>
      _$this._publishes ??= ListBuilder<KeyOutput>();
  set publishes(ListBuilder<KeyOutput>? publishes) =>
      _$this._publishes = publishes;

  ReactionOutputBuilder() {
    ReactionOutput._defaults(this);
  }

  ReactionOutputBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _fields = $v.fields?.toBuilder();
      _publishes = $v.publishes?.toBuilder();
      _$v = null;
    }
    return this;
  }

  @override
  void replace(ReactionOutput other) {
    _$v = other as _$ReactionOutput;
  }

  @override
  void update(void Function(ReactionOutputBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  ReactionOutput build() => _build();

  _$ReactionOutput _build() {
    _$ReactionOutput _$result;
    try {
      _$result = _$v ??
          _$ReactionOutput._(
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
            r'ReactionOutput', _$failedField, e.toString());
      }
      rethrow;
    }
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

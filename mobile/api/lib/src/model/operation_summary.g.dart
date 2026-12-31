// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'operation_summary.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

class _$OperationSummary extends OperationSummary {
  @override
  final String description;
  @override
  final String id;
  @override
  final String name;

  factory _$OperationSummary(
          [void Function(OperationSummaryBuilder)? updates]) =>
      (OperationSummaryBuilder()..update(updates))._build();

  _$OperationSummary._(
      {required this.description, required this.id, required this.name})
      : super._();
  @override
  OperationSummary rebuild(void Function(OperationSummaryBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  OperationSummaryBuilder toBuilder() =>
      OperationSummaryBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is OperationSummary &&
        description == other.description &&
        id == other.id &&
        name == other.name;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, description.hashCode);
    _$hash = $jc(_$hash, id.hashCode);
    _$hash = $jc(_$hash, name.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'OperationSummary')
          ..add('description', description)
          ..add('id', id)
          ..add('name', name))
        .toString();
  }
}

class OperationSummaryBuilder
    implements Builder<OperationSummary, OperationSummaryBuilder> {
  _$OperationSummary? _$v;

  String? _description;
  String? get description => _$this._description;
  set description(String? description) => _$this._description = description;

  String? _id;
  String? get id => _$this._id;
  set id(String? id) => _$this._id = id;

  String? _name;
  String? get name => _$this._name;
  set name(String? name) => _$this._name = name;

  OperationSummaryBuilder() {
    OperationSummary._defaults(this);
  }

  OperationSummaryBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _description = $v.description;
      _id = $v.id;
      _name = $v.name;
      _$v = null;
    }
    return this;
  }

  @override
  void replace(OperationSummary other) {
    _$v = other as _$OperationSummary;
  }

  @override
  void update(void Function(OperationSummaryBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  OperationSummary build() => _build();

  _$OperationSummary _build() {
    final _$result = _$v ??
        _$OperationSummary._(
          description: BuiltValueNullFieldError.checkNotNull(
              description, r'OperationSummary', 'description'),
          id: BuiltValueNullFieldError.checkNotNull(
              id, r'OperationSummary', 'id'),
          name: BuiltValueNullFieldError.checkNotNull(
              name, r'OperationSummary', 'name'),
        );
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

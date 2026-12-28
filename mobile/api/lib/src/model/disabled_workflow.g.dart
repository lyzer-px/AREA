// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'disabled_workflow.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

class _$DisabledWorkflow extends DisabledWorkflow {
  @override
  final String id;
  @override
  final String name;

  factory _$DisabledWorkflow(
          [void Function(DisabledWorkflowBuilder)? updates]) =>
      (DisabledWorkflowBuilder()..update(updates))._build();

  _$DisabledWorkflow._({required this.id, required this.name}) : super._();
  @override
  DisabledWorkflow rebuild(void Function(DisabledWorkflowBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  DisabledWorkflowBuilder toBuilder() =>
      DisabledWorkflowBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is DisabledWorkflow && id == other.id && name == other.name;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, id.hashCode);
    _$hash = $jc(_$hash, name.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'DisabledWorkflow')
          ..add('id', id)
          ..add('name', name))
        .toString();
  }
}

class DisabledWorkflowBuilder
    implements Builder<DisabledWorkflow, DisabledWorkflowBuilder> {
  _$DisabledWorkflow? _$v;

  String? _id;
  String? get id => _$this._id;
  set id(String? id) => _$this._id = id;

  String? _name;
  String? get name => _$this._name;
  set name(String? name) => _$this._name = name;

  DisabledWorkflowBuilder() {
    DisabledWorkflow._defaults(this);
  }

  DisabledWorkflowBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _id = $v.id;
      _name = $v.name;
      _$v = null;
    }
    return this;
  }

  @override
  void replace(DisabledWorkflow other) {
    _$v = other as _$DisabledWorkflow;
  }

  @override
  void update(void Function(DisabledWorkflowBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  DisabledWorkflow build() => _build();

  _$DisabledWorkflow _build() {
    final _$result = _$v ??
        _$DisabledWorkflow._(
          id: BuiltValueNullFieldError.checkNotNull(
              id, r'DisabledWorkflow', 'id'),
          name: BuiltValueNullFieldError.checkNotNull(
              name, r'DisabledWorkflow', 'name'),
        );
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'workflow_list_output_body.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

class _$WorkflowListOutputBody extends WorkflowListOutputBody {
  @override
  final BuiltList<WorkflowSummary>? workflows;

  factory _$WorkflowListOutputBody(
          [void Function(WorkflowListOutputBodyBuilder)? updates]) =>
      (WorkflowListOutputBodyBuilder()..update(updates))._build();

  _$WorkflowListOutputBody._({this.workflows}) : super._();
  @override
  WorkflowListOutputBody rebuild(
          void Function(WorkflowListOutputBodyBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  WorkflowListOutputBodyBuilder toBuilder() =>
      WorkflowListOutputBodyBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is WorkflowListOutputBody && workflows == other.workflows;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, workflows.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'WorkflowListOutputBody')
          ..add('workflows', workflows))
        .toString();
  }
}

class WorkflowListOutputBodyBuilder
    implements Builder<WorkflowListOutputBody, WorkflowListOutputBodyBuilder> {
  _$WorkflowListOutputBody? _$v;

  ListBuilder<WorkflowSummary>? _workflows;
  ListBuilder<WorkflowSummary> get workflows =>
      _$this._workflows ??= ListBuilder<WorkflowSummary>();
  set workflows(ListBuilder<WorkflowSummary>? workflows) =>
      _$this._workflows = workflows;

  WorkflowListOutputBodyBuilder() {
    WorkflowListOutputBody._defaults(this);
  }

  WorkflowListOutputBodyBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _workflows = $v.workflows?.toBuilder();
      _$v = null;
    }
    return this;
  }

  @override
  void replace(WorkflowListOutputBody other) {
    _$v = other as _$WorkflowListOutputBody;
  }

  @override
  void update(void Function(WorkflowListOutputBodyBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  WorkflowListOutputBody build() => _build();

  _$WorkflowListOutputBody _build() {
    _$WorkflowListOutputBody _$result;
    try {
      _$result = _$v ??
          _$WorkflowListOutputBody._(
            workflows: _workflows?.build(),
          );
    } catch (_) {
      late String _$failedField;
      try {
        _$failedField = 'workflows';
        _workflows?.build();
      } catch (e) {
        throw BuiltValueNestedFieldError(
            r'WorkflowListOutputBody', _$failedField, e.toString());
      }
      rethrow;
    }
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

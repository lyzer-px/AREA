// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'workflow_detail_output_body.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

class _$WorkflowDetailOutputBody extends WorkflowDetailOutputBody {
  @override
  final WorkflowDetail workflow;

  factory _$WorkflowDetailOutputBody(
          [void Function(WorkflowDetailOutputBodyBuilder)? updates]) =>
      (WorkflowDetailOutputBodyBuilder()..update(updates))._build();

  _$WorkflowDetailOutputBody._({required this.workflow}) : super._();
  @override
  WorkflowDetailOutputBody rebuild(
          void Function(WorkflowDetailOutputBodyBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  WorkflowDetailOutputBodyBuilder toBuilder() =>
      WorkflowDetailOutputBodyBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is WorkflowDetailOutputBody && workflow == other.workflow;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, workflow.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'WorkflowDetailOutputBody')
          ..add('workflow', workflow))
        .toString();
  }
}

class WorkflowDetailOutputBodyBuilder
    implements
        Builder<WorkflowDetailOutputBody, WorkflowDetailOutputBodyBuilder> {
  _$WorkflowDetailOutputBody? _$v;

  WorkflowDetailBuilder? _workflow;
  WorkflowDetailBuilder get workflow =>
      _$this._workflow ??= WorkflowDetailBuilder();
  set workflow(WorkflowDetailBuilder? workflow) => _$this._workflow = workflow;

  WorkflowDetailOutputBodyBuilder() {
    WorkflowDetailOutputBody._defaults(this);
  }

  WorkflowDetailOutputBodyBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _workflow = $v.workflow.toBuilder();
      _$v = null;
    }
    return this;
  }

  @override
  void replace(WorkflowDetailOutputBody other) {
    _$v = other as _$WorkflowDetailOutputBody;
  }

  @override
  void update(void Function(WorkflowDetailOutputBodyBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  WorkflowDetailOutputBody build() => _build();

  _$WorkflowDetailOutputBody _build() {
    _$WorkflowDetailOutputBody _$result;
    try {
      _$result = _$v ??
          _$WorkflowDetailOutputBody._(
            workflow: workflow.build(),
          );
    } catch (_) {
      late String _$failedField;
      try {
        _$failedField = 'workflow';
        workflow.build();
      } catch (e) {
        throw BuiltValueNestedFieldError(
            r'WorkflowDetailOutputBody', _$failedField, e.toString());
      }
      rethrow;
    }
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

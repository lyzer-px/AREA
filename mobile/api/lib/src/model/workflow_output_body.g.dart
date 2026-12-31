// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'workflow_output_body.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

class _$WorkflowOutputBody extends WorkflowOutputBody {
  @override
  final WorkflowView workflow;

  factory _$WorkflowOutputBody(
          [void Function(WorkflowOutputBodyBuilder)? updates]) =>
      (WorkflowOutputBodyBuilder()..update(updates))._build();

  _$WorkflowOutputBody._({required this.workflow}) : super._();
  @override
  WorkflowOutputBody rebuild(
          void Function(WorkflowOutputBodyBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  WorkflowOutputBodyBuilder toBuilder() =>
      WorkflowOutputBodyBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is WorkflowOutputBody && workflow == other.workflow;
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
    return (newBuiltValueToStringHelper(r'WorkflowOutputBody')
          ..add('workflow', workflow))
        .toString();
  }
}

class WorkflowOutputBodyBuilder
    implements Builder<WorkflowOutputBody, WorkflowOutputBodyBuilder> {
  _$WorkflowOutputBody? _$v;

  WorkflowViewBuilder? _workflow;
  WorkflowViewBuilder get workflow =>
      _$this._workflow ??= WorkflowViewBuilder();
  set workflow(WorkflowViewBuilder? workflow) => _$this._workflow = workflow;

  WorkflowOutputBodyBuilder() {
    WorkflowOutputBody._defaults(this);
  }

  WorkflowOutputBodyBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _workflow = $v.workflow.toBuilder();
      _$v = null;
    }
    return this;
  }

  @override
  void replace(WorkflowOutputBody other) {
    _$v = other as _$WorkflowOutputBody;
  }

  @override
  void update(void Function(WorkflowOutputBodyBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  WorkflowOutputBody build() => _build();

  _$WorkflowOutputBody _build() {
    _$WorkflowOutputBody _$result;
    try {
      _$result = _$v ??
          _$WorkflowOutputBody._(
            workflow: workflow.build(),
          );
    } catch (_) {
      late String _$failedField;
      try {
        _$failedField = 'workflow';
        workflow.build();
      } catch (e) {
        throw BuiltValueNestedFieldError(
            r'WorkflowOutputBody', _$failedField, e.toString());
      }
      rethrow;
    }
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

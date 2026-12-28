// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'run_view.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

const RunViewOutcomeEnum _$runViewOutcomeEnum_running =
    const RunViewOutcomeEnum._('running');
const RunViewOutcomeEnum _$runViewOutcomeEnum_succeeded =
    const RunViewOutcomeEnum._('succeeded');
const RunViewOutcomeEnum _$runViewOutcomeEnum_partial =
    const RunViewOutcomeEnum._('partial');
const RunViewOutcomeEnum _$runViewOutcomeEnum_failed =
    const RunViewOutcomeEnum._('failed');
const RunViewOutcomeEnum _$runViewOutcomeEnum_stopped =
    const RunViewOutcomeEnum._('stopped');

RunViewOutcomeEnum _$runViewOutcomeEnumValueOf(String name) {
  switch (name) {
    case 'running':
      return _$runViewOutcomeEnum_running;
    case 'succeeded':
      return _$runViewOutcomeEnum_succeeded;
    case 'partial':
      return _$runViewOutcomeEnum_partial;
    case 'failed':
      return _$runViewOutcomeEnum_failed;
    case 'stopped':
      return _$runViewOutcomeEnum_stopped;
    default:
      throw ArgumentError(name);
  }
}

final BuiltSet<RunViewOutcomeEnum> _$runViewOutcomeEnumValues =
    BuiltSet<RunViewOutcomeEnum>(const <RunViewOutcomeEnum>[
  _$runViewOutcomeEnum_running,
  _$runViewOutcomeEnum_succeeded,
  _$runViewOutcomeEnum_partial,
  _$runViewOutcomeEnum_failed,
  _$runViewOutcomeEnum_stopped,
]);

Serializer<RunViewOutcomeEnum> _$runViewOutcomeEnumSerializer =
    _$RunViewOutcomeEnumSerializer();

class _$RunViewOutcomeEnumSerializer
    implements PrimitiveSerializer<RunViewOutcomeEnum> {
  static const Map<String, Object> _toWire = const <String, Object>{
    'running': 'running',
    'succeeded': 'succeeded',
    'partial': 'partial',
    'failed': 'failed',
    'stopped': 'stopped',
  };
  static const Map<Object, String> _fromWire = const <Object, String>{
    'running': 'running',
    'succeeded': 'succeeded',
    'partial': 'partial',
    'failed': 'failed',
    'stopped': 'stopped',
  };

  @override
  final Iterable<Type> types = const <Type>[RunViewOutcomeEnum];
  @override
  final String wireName = 'RunViewOutcomeEnum';

  @override
  Object serialize(Serializers serializers, RunViewOutcomeEnum object,
          {FullType specifiedType = FullType.unspecified}) =>
      _toWire[object.name] ?? object.name;

  @override
  RunViewOutcomeEnum deserialize(Serializers serializers, Object serialized,
          {FullType specifiedType = FullType.unspecified}) =>
      RunViewOutcomeEnum.valueOf(
          _fromWire[serialized] ?? (serialized is String ? serialized : ''));
}

class _$RunView extends RunView {
  @override
  final DateTime? finishedAt;
  @override
  final String id;
  @override
  final RunViewOutcomeEnum outcome;
  @override
  final DateTime startedAt;
  @override
  final BuiltList<RunStepView>? steps;
  @override
  final String? stopReason;
  @override
  final String triggeredBy;
  @override
  final String workflowId;
  @override
  final String workflowName;

  factory _$RunView([void Function(RunViewBuilder)? updates]) =>
      (RunViewBuilder()..update(updates))._build();

  _$RunView._(
      {this.finishedAt,
      required this.id,
      required this.outcome,
      required this.startedAt,
      this.steps,
      this.stopReason,
      required this.triggeredBy,
      required this.workflowId,
      required this.workflowName})
      : super._();
  @override
  RunView rebuild(void Function(RunViewBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  RunViewBuilder toBuilder() => RunViewBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is RunView &&
        finishedAt == other.finishedAt &&
        id == other.id &&
        outcome == other.outcome &&
        startedAt == other.startedAt &&
        steps == other.steps &&
        stopReason == other.stopReason &&
        triggeredBy == other.triggeredBy &&
        workflowId == other.workflowId &&
        workflowName == other.workflowName;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, finishedAt.hashCode);
    _$hash = $jc(_$hash, id.hashCode);
    _$hash = $jc(_$hash, outcome.hashCode);
    _$hash = $jc(_$hash, startedAt.hashCode);
    _$hash = $jc(_$hash, steps.hashCode);
    _$hash = $jc(_$hash, stopReason.hashCode);
    _$hash = $jc(_$hash, triggeredBy.hashCode);
    _$hash = $jc(_$hash, workflowId.hashCode);
    _$hash = $jc(_$hash, workflowName.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'RunView')
          ..add('finishedAt', finishedAt)
          ..add('id', id)
          ..add('outcome', outcome)
          ..add('startedAt', startedAt)
          ..add('steps', steps)
          ..add('stopReason', stopReason)
          ..add('triggeredBy', triggeredBy)
          ..add('workflowId', workflowId)
          ..add('workflowName', workflowName))
        .toString();
  }
}

class RunViewBuilder implements Builder<RunView, RunViewBuilder> {
  _$RunView? _$v;

  DateTime? _finishedAt;
  DateTime? get finishedAt => _$this._finishedAt;
  set finishedAt(DateTime? finishedAt) => _$this._finishedAt = finishedAt;

  String? _id;
  String? get id => _$this._id;
  set id(String? id) => _$this._id = id;

  RunViewOutcomeEnum? _outcome;
  RunViewOutcomeEnum? get outcome => _$this._outcome;
  set outcome(RunViewOutcomeEnum? outcome) => _$this._outcome = outcome;

  DateTime? _startedAt;
  DateTime? get startedAt => _$this._startedAt;
  set startedAt(DateTime? startedAt) => _$this._startedAt = startedAt;

  ListBuilder<RunStepView>? _steps;
  ListBuilder<RunStepView> get steps =>
      _$this._steps ??= ListBuilder<RunStepView>();
  set steps(ListBuilder<RunStepView>? steps) => _$this._steps = steps;

  String? _stopReason;
  String? get stopReason => _$this._stopReason;
  set stopReason(String? stopReason) => _$this._stopReason = stopReason;

  String? _triggeredBy;
  String? get triggeredBy => _$this._triggeredBy;
  set triggeredBy(String? triggeredBy) => _$this._triggeredBy = triggeredBy;

  String? _workflowId;
  String? get workflowId => _$this._workflowId;
  set workflowId(String? workflowId) => _$this._workflowId = workflowId;

  String? _workflowName;
  String? get workflowName => _$this._workflowName;
  set workflowName(String? workflowName) => _$this._workflowName = workflowName;

  RunViewBuilder() {
    RunView._defaults(this);
  }

  RunViewBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _finishedAt = $v.finishedAt;
      _id = $v.id;
      _outcome = $v.outcome;
      _startedAt = $v.startedAt;
      _steps = $v.steps?.toBuilder();
      _stopReason = $v.stopReason;
      _triggeredBy = $v.triggeredBy;
      _workflowId = $v.workflowId;
      _workflowName = $v.workflowName;
      _$v = null;
    }
    return this;
  }

  @override
  void replace(RunView other) {
    _$v = other as _$RunView;
  }

  @override
  void update(void Function(RunViewBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  RunView build() => _build();

  _$RunView _build() {
    _$RunView _$result;
    try {
      _$result = _$v ??
          _$RunView._(
            finishedAt: finishedAt,
            id: BuiltValueNullFieldError.checkNotNull(id, r'RunView', 'id'),
            outcome: BuiltValueNullFieldError.checkNotNull(
                outcome, r'RunView', 'outcome'),
            startedAt: BuiltValueNullFieldError.checkNotNull(
                startedAt, r'RunView', 'startedAt'),
            steps: _steps?.build(),
            stopReason: stopReason,
            triggeredBy: BuiltValueNullFieldError.checkNotNull(
                triggeredBy, r'RunView', 'triggeredBy'),
            workflowId: BuiltValueNullFieldError.checkNotNull(
                workflowId, r'RunView', 'workflowId'),
            workflowName: BuiltValueNullFieldError.checkNotNull(
                workflowName, r'RunView', 'workflowName'),
          );
    } catch (_) {
      late String _$failedField;
      try {
        _$failedField = 'steps';
        _steps?.build();
      } catch (e) {
        throw BuiltValueNestedFieldError(
            r'RunView', _$failedField, e.toString());
      }
      rethrow;
    }
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

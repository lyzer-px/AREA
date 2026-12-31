// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'run_summary.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

const RunSummaryOutcomeEnum _$runSummaryOutcomeEnum_running =
    const RunSummaryOutcomeEnum._('running');
const RunSummaryOutcomeEnum _$runSummaryOutcomeEnum_succeeded =
    const RunSummaryOutcomeEnum._('succeeded');
const RunSummaryOutcomeEnum _$runSummaryOutcomeEnum_partial =
    const RunSummaryOutcomeEnum._('partial');
const RunSummaryOutcomeEnum _$runSummaryOutcomeEnum_failed =
    const RunSummaryOutcomeEnum._('failed');
const RunSummaryOutcomeEnum _$runSummaryOutcomeEnum_stopped =
    const RunSummaryOutcomeEnum._('stopped');

RunSummaryOutcomeEnum _$runSummaryOutcomeEnumValueOf(String name) {
  switch (name) {
    case 'running':
      return _$runSummaryOutcomeEnum_running;
    case 'succeeded':
      return _$runSummaryOutcomeEnum_succeeded;
    case 'partial':
      return _$runSummaryOutcomeEnum_partial;
    case 'failed':
      return _$runSummaryOutcomeEnum_failed;
    case 'stopped':
      return _$runSummaryOutcomeEnum_stopped;
    default:
      throw ArgumentError(name);
  }
}

final BuiltSet<RunSummaryOutcomeEnum> _$runSummaryOutcomeEnumValues =
    BuiltSet<RunSummaryOutcomeEnum>(const <RunSummaryOutcomeEnum>[
  _$runSummaryOutcomeEnum_running,
  _$runSummaryOutcomeEnum_succeeded,
  _$runSummaryOutcomeEnum_partial,
  _$runSummaryOutcomeEnum_failed,
  _$runSummaryOutcomeEnum_stopped,
]);

Serializer<RunSummaryOutcomeEnum> _$runSummaryOutcomeEnumSerializer =
    _$RunSummaryOutcomeEnumSerializer();

class _$RunSummaryOutcomeEnumSerializer
    implements PrimitiveSerializer<RunSummaryOutcomeEnum> {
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
  final Iterable<Type> types = const <Type>[RunSummaryOutcomeEnum];
  @override
  final String wireName = 'RunSummaryOutcomeEnum';

  @override
  Object serialize(Serializers serializers, RunSummaryOutcomeEnum object,
          {FullType specifiedType = FullType.unspecified}) =>
      _toWire[object.name] ?? object.name;

  @override
  RunSummaryOutcomeEnum deserialize(Serializers serializers, Object serialized,
          {FullType specifiedType = FullType.unspecified}) =>
      RunSummaryOutcomeEnum.valueOf(
          _fromWire[serialized] ?? (serialized is String ? serialized : ''));
}

class _$RunSummary extends RunSummary {
  @override
  final String id;
  @override
  final RunSummaryOutcomeEnum outcome;
  @override
  final DateTime startedAt;
  @override
  final String triggeredBy;

  factory _$RunSummary([void Function(RunSummaryBuilder)? updates]) =>
      (RunSummaryBuilder()..update(updates))._build();

  _$RunSummary._(
      {required this.id,
      required this.outcome,
      required this.startedAt,
      required this.triggeredBy})
      : super._();
  @override
  RunSummary rebuild(void Function(RunSummaryBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  RunSummaryBuilder toBuilder() => RunSummaryBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is RunSummary &&
        id == other.id &&
        outcome == other.outcome &&
        startedAt == other.startedAt &&
        triggeredBy == other.triggeredBy;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, id.hashCode);
    _$hash = $jc(_$hash, outcome.hashCode);
    _$hash = $jc(_$hash, startedAt.hashCode);
    _$hash = $jc(_$hash, triggeredBy.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'RunSummary')
          ..add('id', id)
          ..add('outcome', outcome)
          ..add('startedAt', startedAt)
          ..add('triggeredBy', triggeredBy))
        .toString();
  }
}

class RunSummaryBuilder implements Builder<RunSummary, RunSummaryBuilder> {
  _$RunSummary? _$v;

  String? _id;
  String? get id => _$this._id;
  set id(String? id) => _$this._id = id;

  RunSummaryOutcomeEnum? _outcome;
  RunSummaryOutcomeEnum? get outcome => _$this._outcome;
  set outcome(RunSummaryOutcomeEnum? outcome) => _$this._outcome = outcome;

  DateTime? _startedAt;
  DateTime? get startedAt => _$this._startedAt;
  set startedAt(DateTime? startedAt) => _$this._startedAt = startedAt;

  String? _triggeredBy;
  String? get triggeredBy => _$this._triggeredBy;
  set triggeredBy(String? triggeredBy) => _$this._triggeredBy = triggeredBy;

  RunSummaryBuilder() {
    RunSummary._defaults(this);
  }

  RunSummaryBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _id = $v.id;
      _outcome = $v.outcome;
      _startedAt = $v.startedAt;
      _triggeredBy = $v.triggeredBy;
      _$v = null;
    }
    return this;
  }

  @override
  void replace(RunSummary other) {
    _$v = other as _$RunSummary;
  }

  @override
  void update(void Function(RunSummaryBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  RunSummary build() => _build();

  _$RunSummary _build() {
    final _$result = _$v ??
        _$RunSummary._(
          id: BuiltValueNullFieldError.checkNotNull(id, r'RunSummary', 'id'),
          outcome: BuiltValueNullFieldError.checkNotNull(
              outcome, r'RunSummary', 'outcome'),
          startedAt: BuiltValueNullFieldError.checkNotNull(
              startedAt, r'RunSummary', 'startedAt'),
          triggeredBy: BuiltValueNullFieldError.checkNotNull(
              triggeredBy, r'RunSummary', 'triggeredBy'),
        );
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

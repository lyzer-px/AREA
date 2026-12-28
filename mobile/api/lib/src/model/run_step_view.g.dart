// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'run_step_view.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

const RunStepViewBranchEnum _$runStepViewBranchEnum_then =
    const RunStepViewBranchEnum._('then');
const RunStepViewBranchEnum _$runStepViewBranchEnum_else_ =
    const RunStepViewBranchEnum._('else_');

RunStepViewBranchEnum _$runStepViewBranchEnumValueOf(String name) {
  switch (name) {
    case 'then':
      return _$runStepViewBranchEnum_then;
    case 'else_':
      return _$runStepViewBranchEnum_else_;
    default:
      throw ArgumentError(name);
  }
}

final BuiltSet<RunStepViewBranchEnum> _$runStepViewBranchEnumValues =
    BuiltSet<RunStepViewBranchEnum>(const <RunStepViewBranchEnum>[
  _$runStepViewBranchEnum_then,
  _$runStepViewBranchEnum_else_,
]);

const RunStepViewOutcomeEnum _$runStepViewOutcomeEnum_succeeded =
    const RunStepViewOutcomeEnum._('succeeded');
const RunStepViewOutcomeEnum _$runStepViewOutcomeEnum_failed =
    const RunStepViewOutcomeEnum._('failed');
const RunStepViewOutcomeEnum _$runStepViewOutcomeEnum_notRun =
    const RunStepViewOutcomeEnum._('notRun');

RunStepViewOutcomeEnum _$runStepViewOutcomeEnumValueOf(String name) {
  switch (name) {
    case 'succeeded':
      return _$runStepViewOutcomeEnum_succeeded;
    case 'failed':
      return _$runStepViewOutcomeEnum_failed;
    case 'notRun':
      return _$runStepViewOutcomeEnum_notRun;
    default:
      throw ArgumentError(name);
  }
}

final BuiltSet<RunStepViewOutcomeEnum> _$runStepViewOutcomeEnumValues =
    BuiltSet<RunStepViewOutcomeEnum>(const <RunStepViewOutcomeEnum>[
  _$runStepViewOutcomeEnum_succeeded,
  _$runStepViewOutcomeEnum_failed,
  _$runStepViewOutcomeEnum_notRun,
]);

const RunStepViewTypeEnum _$runStepViewTypeEnum_condition =
    const RunStepViewTypeEnum._('condition');

RunStepViewTypeEnum _$runStepViewTypeEnumValueOf(String name) {
  switch (name) {
    case 'condition':
      return _$runStepViewTypeEnum_condition;
    default:
      throw ArgumentError(name);
  }
}

final BuiltSet<RunStepViewTypeEnum> _$runStepViewTypeEnumValues =
    BuiltSet<RunStepViewTypeEnum>(const <RunStepViewTypeEnum>[
  _$runStepViewTypeEnum_condition,
]);

Serializer<RunStepViewBranchEnum> _$runStepViewBranchEnumSerializer =
    _$RunStepViewBranchEnumSerializer();
Serializer<RunStepViewOutcomeEnum> _$runStepViewOutcomeEnumSerializer =
    _$RunStepViewOutcomeEnumSerializer();
Serializer<RunStepViewTypeEnum> _$runStepViewTypeEnumSerializer =
    _$RunStepViewTypeEnumSerializer();

class _$RunStepViewBranchEnumSerializer
    implements PrimitiveSerializer<RunStepViewBranchEnum> {
  static const Map<String, Object> _toWire = const <String, Object>{
    'then': 'then',
    'else_': 'else',
  };
  static const Map<Object, String> _fromWire = const <Object, String>{
    'then': 'then',
    'else': 'else_',
  };

  @override
  final Iterable<Type> types = const <Type>[RunStepViewBranchEnum];
  @override
  final String wireName = 'RunStepViewBranchEnum';

  @override
  Object serialize(Serializers serializers, RunStepViewBranchEnum object,
          {FullType specifiedType = FullType.unspecified}) =>
      _toWire[object.name] ?? object.name;

  @override
  RunStepViewBranchEnum deserialize(Serializers serializers, Object serialized,
          {FullType specifiedType = FullType.unspecified}) =>
      RunStepViewBranchEnum.valueOf(
          _fromWire[serialized] ?? (serialized is String ? serialized : ''));
}

class _$RunStepViewOutcomeEnumSerializer
    implements PrimitiveSerializer<RunStepViewOutcomeEnum> {
  static const Map<String, Object> _toWire = const <String, Object>{
    'succeeded': 'succeeded',
    'failed': 'failed',
    'notRun': 'not_run',
  };
  static const Map<Object, String> _fromWire = const <Object, String>{
    'succeeded': 'succeeded',
    'failed': 'failed',
    'not_run': 'notRun',
  };

  @override
  final Iterable<Type> types = const <Type>[RunStepViewOutcomeEnum];
  @override
  final String wireName = 'RunStepViewOutcomeEnum';

  @override
  Object serialize(Serializers serializers, RunStepViewOutcomeEnum object,
          {FullType specifiedType = FullType.unspecified}) =>
      _toWire[object.name] ?? object.name;

  @override
  RunStepViewOutcomeEnum deserialize(Serializers serializers, Object serialized,
          {FullType specifiedType = FullType.unspecified}) =>
      RunStepViewOutcomeEnum.valueOf(
          _fromWire[serialized] ?? (serialized is String ? serialized : ''));
}

class _$RunStepViewTypeEnumSerializer
    implements PrimitiveSerializer<RunStepViewTypeEnum> {
  static const Map<String, Object> _toWire = const <String, Object>{
    'condition': 'condition',
  };
  static const Map<Object, String> _fromWire = const <Object, String>{
    'condition': 'condition',
  };

  @override
  final Iterable<Type> types = const <Type>[RunStepViewTypeEnum];
  @override
  final String wireName = 'RunStepViewTypeEnum';

  @override
  Object serialize(Serializers serializers, RunStepViewTypeEnum object,
          {FullType specifiedType = FullType.unspecified}) =>
      _toWire[object.name] ?? object.name;

  @override
  RunStepViewTypeEnum deserialize(Serializers serializers, Object serialized,
          {FullType specifiedType = FullType.unspecified}) =>
      RunStepViewTypeEnum.valueOf(
          _fromWire[serialized] ?? (serialized is String ? serialized : ''));
}

class _$RunStepView extends RunStepView {
  @override
  final String? action;
  @override
  final RunStepViewBranchEnum? branch;
  @override
  final String? error;
  @override
  final DateTime? finishedAt;
  @override
  final String node;
  @override
  final RunStepViewOutcomeEnum outcome;
  @override
  final String? reaction;
  @override
  final String? service;
  @override
  final DateTime? startedAt;
  @override
  final RunStepViewTypeEnum? type;

  factory _$RunStepView([void Function(RunStepViewBuilder)? updates]) =>
      (RunStepViewBuilder()..update(updates))._build();

  _$RunStepView._(
      {this.action,
      this.branch,
      this.error,
      this.finishedAt,
      required this.node,
      required this.outcome,
      this.reaction,
      this.service,
      this.startedAt,
      this.type})
      : super._();
  @override
  RunStepView rebuild(void Function(RunStepViewBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  RunStepViewBuilder toBuilder() => RunStepViewBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is RunStepView &&
        action == other.action &&
        branch == other.branch &&
        error == other.error &&
        finishedAt == other.finishedAt &&
        node == other.node &&
        outcome == other.outcome &&
        reaction == other.reaction &&
        service == other.service &&
        startedAt == other.startedAt &&
        type == other.type;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, action.hashCode);
    _$hash = $jc(_$hash, branch.hashCode);
    _$hash = $jc(_$hash, error.hashCode);
    _$hash = $jc(_$hash, finishedAt.hashCode);
    _$hash = $jc(_$hash, node.hashCode);
    _$hash = $jc(_$hash, outcome.hashCode);
    _$hash = $jc(_$hash, reaction.hashCode);
    _$hash = $jc(_$hash, service.hashCode);
    _$hash = $jc(_$hash, startedAt.hashCode);
    _$hash = $jc(_$hash, type.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'RunStepView')
          ..add('action', action)
          ..add('branch', branch)
          ..add('error', error)
          ..add('finishedAt', finishedAt)
          ..add('node', node)
          ..add('outcome', outcome)
          ..add('reaction', reaction)
          ..add('service', service)
          ..add('startedAt', startedAt)
          ..add('type', type))
        .toString();
  }
}

class RunStepViewBuilder implements Builder<RunStepView, RunStepViewBuilder> {
  _$RunStepView? _$v;

  String? _action;
  String? get action => _$this._action;
  set action(String? action) => _$this._action = action;

  RunStepViewBranchEnum? _branch;
  RunStepViewBranchEnum? get branch => _$this._branch;
  set branch(RunStepViewBranchEnum? branch) => _$this._branch = branch;

  String? _error;
  String? get error => _$this._error;
  set error(String? error) => _$this._error = error;

  DateTime? _finishedAt;
  DateTime? get finishedAt => _$this._finishedAt;
  set finishedAt(DateTime? finishedAt) => _$this._finishedAt = finishedAt;

  String? _node;
  String? get node => _$this._node;
  set node(String? node) => _$this._node = node;

  RunStepViewOutcomeEnum? _outcome;
  RunStepViewOutcomeEnum? get outcome => _$this._outcome;
  set outcome(RunStepViewOutcomeEnum? outcome) => _$this._outcome = outcome;

  String? _reaction;
  String? get reaction => _$this._reaction;
  set reaction(String? reaction) => _$this._reaction = reaction;

  String? _service;
  String? get service => _$this._service;
  set service(String? service) => _$this._service = service;

  DateTime? _startedAt;
  DateTime? get startedAt => _$this._startedAt;
  set startedAt(DateTime? startedAt) => _$this._startedAt = startedAt;

  RunStepViewTypeEnum? _type;
  RunStepViewTypeEnum? get type => _$this._type;
  set type(RunStepViewTypeEnum? type) => _$this._type = type;

  RunStepViewBuilder() {
    RunStepView._defaults(this);
  }

  RunStepViewBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _action = $v.action;
      _branch = $v.branch;
      _error = $v.error;
      _finishedAt = $v.finishedAt;
      _node = $v.node;
      _outcome = $v.outcome;
      _reaction = $v.reaction;
      _service = $v.service;
      _startedAt = $v.startedAt;
      _type = $v.type;
      _$v = null;
    }
    return this;
  }

  @override
  void replace(RunStepView other) {
    _$v = other as _$RunStepView;
  }

  @override
  void update(void Function(RunStepViewBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  RunStepView build() => _build();

  _$RunStepView _build() {
    final _$result = _$v ??
        _$RunStepView._(
          action: action,
          branch: branch,
          error: error,
          finishedAt: finishedAt,
          node: BuiltValueNullFieldError.checkNotNull(
              node, r'RunStepView', 'node'),
          outcome: BuiltValueNullFieldError.checkNotNull(
              outcome, r'RunStepView', 'outcome'),
          reaction: reaction,
          service: service,
          startedAt: startedAt,
          type: type,
        );
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

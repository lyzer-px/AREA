// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'workflow_summary.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

const WorkflowSummaryStatusEnum _$workflowSummaryStatusEnum_complete =
    const WorkflowSummaryStatusEnum._('complete');
const WorkflowSummaryStatusEnum _$workflowSummaryStatusEnum_draft =
    const WorkflowSummaryStatusEnum._('draft');
const WorkflowSummaryStatusEnum _$workflowSummaryStatusEnum_invalid =
    const WorkflowSummaryStatusEnum._('invalid');

WorkflowSummaryStatusEnum _$workflowSummaryStatusEnumValueOf(String name) {
  switch (name) {
    case 'complete':
      return _$workflowSummaryStatusEnum_complete;
    case 'draft':
      return _$workflowSummaryStatusEnum_draft;
    case 'invalid':
      return _$workflowSummaryStatusEnum_invalid;
    default:
      throw ArgumentError(name);
  }
}

final BuiltSet<WorkflowSummaryStatusEnum> _$workflowSummaryStatusEnumValues =
    BuiltSet<WorkflowSummaryStatusEnum>(const <WorkflowSummaryStatusEnum>[
  _$workflowSummaryStatusEnum_complete,
  _$workflowSummaryStatusEnum_draft,
  _$workflowSummaryStatusEnum_invalid,
]);

Serializer<WorkflowSummaryStatusEnum> _$workflowSummaryStatusEnumSerializer =
    _$WorkflowSummaryStatusEnumSerializer();

class _$WorkflowSummaryStatusEnumSerializer
    implements PrimitiveSerializer<WorkflowSummaryStatusEnum> {
  static const Map<String, Object> _toWire = const <String, Object>{
    'complete': 'complete',
    'draft': 'draft',
    'invalid': 'invalid',
  };
  static const Map<Object, String> _fromWire = const <Object, String>{
    'complete': 'complete',
    'draft': 'draft',
    'invalid': 'invalid',
  };

  @override
  final Iterable<Type> types = const <Type>[WorkflowSummaryStatusEnum];
  @override
  final String wireName = 'WorkflowSummaryStatusEnum';

  @override
  Object serialize(Serializers serializers, WorkflowSummaryStatusEnum object,
          {FullType specifiedType = FullType.unspecified}) =>
      _toWire[object.name] ?? object.name;

  @override
  WorkflowSummaryStatusEnum deserialize(
          Serializers serializers, Object serialized,
          {FullType specifiedType = FullType.unspecified}) =>
      WorkflowSummaryStatusEnum.valueOf(
          _fromWire[serialized] ?? (serialized is String ? serialized : ''));
}

class _$WorkflowSummary extends WorkflowSummary {
  @override
  final bool enabled;
  @override
  final String id;
  @override
  final BuiltList<Issue>? missing;
  @override
  final String name;
  @override
  final BuiltList<Notice>? notices;
  @override
  final WorkflowSummaryStatusEnum status;
  @override
  final String trigger;

  factory _$WorkflowSummary([void Function(WorkflowSummaryBuilder)? updates]) =>
      (WorkflowSummaryBuilder()..update(updates))._build();

  _$WorkflowSummary._(
      {required this.enabled,
      required this.id,
      this.missing,
      required this.name,
      this.notices,
      required this.status,
      required this.trigger})
      : super._();
  @override
  WorkflowSummary rebuild(void Function(WorkflowSummaryBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  WorkflowSummaryBuilder toBuilder() => WorkflowSummaryBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is WorkflowSummary &&
        enabled == other.enabled &&
        id == other.id &&
        missing == other.missing &&
        name == other.name &&
        notices == other.notices &&
        status == other.status &&
        trigger == other.trigger;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, enabled.hashCode);
    _$hash = $jc(_$hash, id.hashCode);
    _$hash = $jc(_$hash, missing.hashCode);
    _$hash = $jc(_$hash, name.hashCode);
    _$hash = $jc(_$hash, notices.hashCode);
    _$hash = $jc(_$hash, status.hashCode);
    _$hash = $jc(_$hash, trigger.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'WorkflowSummary')
          ..add('enabled', enabled)
          ..add('id', id)
          ..add('missing', missing)
          ..add('name', name)
          ..add('notices', notices)
          ..add('status', status)
          ..add('trigger', trigger))
        .toString();
  }
}

class WorkflowSummaryBuilder
    implements Builder<WorkflowSummary, WorkflowSummaryBuilder> {
  _$WorkflowSummary? _$v;

  bool? _enabled;
  bool? get enabled => _$this._enabled;
  set enabled(bool? enabled) => _$this._enabled = enabled;

  String? _id;
  String? get id => _$this._id;
  set id(String? id) => _$this._id = id;

  ListBuilder<Issue>? _missing;
  ListBuilder<Issue> get missing => _$this._missing ??= ListBuilder<Issue>();
  set missing(ListBuilder<Issue>? missing) => _$this._missing = missing;

  String? _name;
  String? get name => _$this._name;
  set name(String? name) => _$this._name = name;

  ListBuilder<Notice>? _notices;
  ListBuilder<Notice> get notices => _$this._notices ??= ListBuilder<Notice>();
  set notices(ListBuilder<Notice>? notices) => _$this._notices = notices;

  WorkflowSummaryStatusEnum? _status;
  WorkflowSummaryStatusEnum? get status => _$this._status;
  set status(WorkflowSummaryStatusEnum? status) => _$this._status = status;

  String? _trigger;
  String? get trigger => _$this._trigger;
  set trigger(String? trigger) => _$this._trigger = trigger;

  WorkflowSummaryBuilder() {
    WorkflowSummary._defaults(this);
  }

  WorkflowSummaryBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _enabled = $v.enabled;
      _id = $v.id;
      _missing = $v.missing?.toBuilder();
      _name = $v.name;
      _notices = $v.notices?.toBuilder();
      _status = $v.status;
      _trigger = $v.trigger;
      _$v = null;
    }
    return this;
  }

  @override
  void replace(WorkflowSummary other) {
    _$v = other as _$WorkflowSummary;
  }

  @override
  void update(void Function(WorkflowSummaryBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  WorkflowSummary build() => _build();

  _$WorkflowSummary _build() {
    _$WorkflowSummary _$result;
    try {
      _$result = _$v ??
          _$WorkflowSummary._(
            enabled: BuiltValueNullFieldError.checkNotNull(
                enabled, r'WorkflowSummary', 'enabled'),
            id: BuiltValueNullFieldError.checkNotNull(
                id, r'WorkflowSummary', 'id'),
            missing: _missing?.build(),
            name: BuiltValueNullFieldError.checkNotNull(
                name, r'WorkflowSummary', 'name'),
            notices: _notices?.build(),
            status: BuiltValueNullFieldError.checkNotNull(
                status, r'WorkflowSummary', 'status'),
            trigger: BuiltValueNullFieldError.checkNotNull(
                trigger, r'WorkflowSummary', 'trigger'),
          );
    } catch (_) {
      late String _$failedField;
      try {
        _$failedField = 'missing';
        _missing?.build();

        _$failedField = 'notices';
        _notices?.build();
      } catch (e) {
        throw BuiltValueNestedFieldError(
            r'WorkflowSummary', _$failedField, e.toString());
      }
      rethrow;
    }
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

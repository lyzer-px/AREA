// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'workflow_detail.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

const WorkflowDetailStatusEnum _$workflowDetailStatusEnum_complete =
    const WorkflowDetailStatusEnum._('complete');
const WorkflowDetailStatusEnum _$workflowDetailStatusEnum_draft =
    const WorkflowDetailStatusEnum._('draft');
const WorkflowDetailStatusEnum _$workflowDetailStatusEnum_invalid =
    const WorkflowDetailStatusEnum._('invalid');

WorkflowDetailStatusEnum _$workflowDetailStatusEnumValueOf(String name) {
  switch (name) {
    case 'complete':
      return _$workflowDetailStatusEnum_complete;
    case 'draft':
      return _$workflowDetailStatusEnum_draft;
    case 'invalid':
      return _$workflowDetailStatusEnum_invalid;
    default:
      throw ArgumentError(name);
  }
}

final BuiltSet<WorkflowDetailStatusEnum> _$workflowDetailStatusEnumValues =
    BuiltSet<WorkflowDetailStatusEnum>(const <WorkflowDetailStatusEnum>[
  _$workflowDetailStatusEnum_complete,
  _$workflowDetailStatusEnum_draft,
  _$workflowDetailStatusEnum_invalid,
]);

Serializer<WorkflowDetailStatusEnum> _$workflowDetailStatusEnumSerializer =
    _$WorkflowDetailStatusEnumSerializer();

class _$WorkflowDetailStatusEnumSerializer
    implements PrimitiveSerializer<WorkflowDetailStatusEnum> {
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
  final Iterable<Type> types = const <Type>[WorkflowDetailStatusEnum];
  @override
  final String wireName = 'WorkflowDetailStatusEnum';

  @override
  Object serialize(Serializers serializers, WorkflowDetailStatusEnum object,
          {FullType specifiedType = FullType.unspecified}) =>
      _toWire[object.name] ?? object.name;

  @override
  WorkflowDetailStatusEnum deserialize(
          Serializers serializers, Object serialized,
          {FullType specifiedType = FullType.unspecified}) =>
      WorkflowDetailStatusEnum.valueOf(
          _fromWire[serialized] ?? (serialized is String ? serialized : ''));
}

class _$WorkflowDetail extends WorkflowDetail {
  @override
  final Graph definition;
  @override
  final bool enabled;
  @override
  final BuiltList<Issue>? errors;
  @override
  final String id;
  @override
  final BuiltList<Issue>? missing;
  @override
  final String name;
  @override
  final WorkflowDetailStatusEnum status;
  @override
  final DateTime updatedAt;

  factory _$WorkflowDetail([void Function(WorkflowDetailBuilder)? updates]) =>
      (WorkflowDetailBuilder()..update(updates))._build();

  _$WorkflowDetail._(
      {required this.definition,
      required this.enabled,
      this.errors,
      required this.id,
      this.missing,
      required this.name,
      required this.status,
      required this.updatedAt})
      : super._();
  @override
  WorkflowDetail rebuild(void Function(WorkflowDetailBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  WorkflowDetailBuilder toBuilder() => WorkflowDetailBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is WorkflowDetail &&
        definition == other.definition &&
        enabled == other.enabled &&
        errors == other.errors &&
        id == other.id &&
        missing == other.missing &&
        name == other.name &&
        status == other.status &&
        updatedAt == other.updatedAt;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, definition.hashCode);
    _$hash = $jc(_$hash, enabled.hashCode);
    _$hash = $jc(_$hash, errors.hashCode);
    _$hash = $jc(_$hash, id.hashCode);
    _$hash = $jc(_$hash, missing.hashCode);
    _$hash = $jc(_$hash, name.hashCode);
    _$hash = $jc(_$hash, status.hashCode);
    _$hash = $jc(_$hash, updatedAt.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'WorkflowDetail')
          ..add('definition', definition)
          ..add('enabled', enabled)
          ..add('errors', errors)
          ..add('id', id)
          ..add('missing', missing)
          ..add('name', name)
          ..add('status', status)
          ..add('updatedAt', updatedAt))
        .toString();
  }
}

class WorkflowDetailBuilder
    implements Builder<WorkflowDetail, WorkflowDetailBuilder> {
  _$WorkflowDetail? _$v;

  GraphBuilder? _definition;
  GraphBuilder get definition => _$this._definition ??= GraphBuilder();
  set definition(GraphBuilder? definition) => _$this._definition = definition;

  bool? _enabled;
  bool? get enabled => _$this._enabled;
  set enabled(bool? enabled) => _$this._enabled = enabled;

  ListBuilder<Issue>? _errors;
  ListBuilder<Issue> get errors => _$this._errors ??= ListBuilder<Issue>();
  set errors(ListBuilder<Issue>? errors) => _$this._errors = errors;

  String? _id;
  String? get id => _$this._id;
  set id(String? id) => _$this._id = id;

  ListBuilder<Issue>? _missing;
  ListBuilder<Issue> get missing => _$this._missing ??= ListBuilder<Issue>();
  set missing(ListBuilder<Issue>? missing) => _$this._missing = missing;

  String? _name;
  String? get name => _$this._name;
  set name(String? name) => _$this._name = name;

  WorkflowDetailStatusEnum? _status;
  WorkflowDetailStatusEnum? get status => _$this._status;
  set status(WorkflowDetailStatusEnum? status) => _$this._status = status;

  DateTime? _updatedAt;
  DateTime? get updatedAt => _$this._updatedAt;
  set updatedAt(DateTime? updatedAt) => _$this._updatedAt = updatedAt;

  WorkflowDetailBuilder() {
    WorkflowDetail._defaults(this);
  }

  WorkflowDetailBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _definition = $v.definition.toBuilder();
      _enabled = $v.enabled;
      _errors = $v.errors?.toBuilder();
      _id = $v.id;
      _missing = $v.missing?.toBuilder();
      _name = $v.name;
      _status = $v.status;
      _updatedAt = $v.updatedAt;
      _$v = null;
    }
    return this;
  }

  @override
  void replace(WorkflowDetail other) {
    _$v = other as _$WorkflowDetail;
  }

  @override
  void update(void Function(WorkflowDetailBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  WorkflowDetail build() => _build();

  _$WorkflowDetail _build() {
    _$WorkflowDetail _$result;
    try {
      _$result = _$v ??
          _$WorkflowDetail._(
            definition: definition.build(),
            enabled: BuiltValueNullFieldError.checkNotNull(
                enabled, r'WorkflowDetail', 'enabled'),
            errors: _errors?.build(),
            id: BuiltValueNullFieldError.checkNotNull(
                id, r'WorkflowDetail', 'id'),
            missing: _missing?.build(),
            name: BuiltValueNullFieldError.checkNotNull(
                name, r'WorkflowDetail', 'name'),
            status: BuiltValueNullFieldError.checkNotNull(
                status, r'WorkflowDetail', 'status'),
            updatedAt: BuiltValueNullFieldError.checkNotNull(
                updatedAt, r'WorkflowDetail', 'updatedAt'),
          );
    } catch (_) {
      late String _$failedField;
      try {
        _$failedField = 'definition';
        definition.build();

        _$failedField = 'errors';
        _errors?.build();

        _$failedField = 'missing';
        _missing?.build();
      } catch (e) {
        throw BuiltValueNestedFieldError(
            r'WorkflowDetail', _$failedField, e.toString());
      }
      rethrow;
    }
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

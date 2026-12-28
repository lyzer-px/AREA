// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'workflow_view.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

const WorkflowViewStatusEnum _$workflowViewStatusEnum_complete =
    const WorkflowViewStatusEnum._('complete');
const WorkflowViewStatusEnum _$workflowViewStatusEnum_draft =
    const WorkflowViewStatusEnum._('draft');
const WorkflowViewStatusEnum _$workflowViewStatusEnum_invalid =
    const WorkflowViewStatusEnum._('invalid');

WorkflowViewStatusEnum _$workflowViewStatusEnumValueOf(String name) {
  switch (name) {
    case 'complete':
      return _$workflowViewStatusEnum_complete;
    case 'draft':
      return _$workflowViewStatusEnum_draft;
    case 'invalid':
      return _$workflowViewStatusEnum_invalid;
    default:
      throw ArgumentError(name);
  }
}

final BuiltSet<WorkflowViewStatusEnum> _$workflowViewStatusEnumValues =
    BuiltSet<WorkflowViewStatusEnum>(const <WorkflowViewStatusEnum>[
  _$workflowViewStatusEnum_complete,
  _$workflowViewStatusEnum_draft,
  _$workflowViewStatusEnum_invalid,
]);

Serializer<WorkflowViewStatusEnum> _$workflowViewStatusEnumSerializer =
    _$WorkflowViewStatusEnumSerializer();

class _$WorkflowViewStatusEnumSerializer
    implements PrimitiveSerializer<WorkflowViewStatusEnum> {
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
  final Iterable<Type> types = const <Type>[WorkflowViewStatusEnum];
  @override
  final String wireName = 'WorkflowViewStatusEnum';

  @override
  Object serialize(Serializers serializers, WorkflowViewStatusEnum object,
          {FullType specifiedType = FullType.unspecified}) =>
      _toWire[object.name] ?? object.name;

  @override
  WorkflowViewStatusEnum deserialize(Serializers serializers, Object serialized,
          {FullType specifiedType = FullType.unspecified}) =>
      WorkflowViewStatusEnum.valueOf(
          _fromWire[serialized] ?? (serialized is String ? serialized : ''));
}

class _$WorkflowView extends WorkflowView {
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
  final WorkflowViewStatusEnum status;
  @override
  final DateTime updatedAt;

  factory _$WorkflowView([void Function(WorkflowViewBuilder)? updates]) =>
      (WorkflowViewBuilder()..update(updates))._build();

  _$WorkflowView._(
      {required this.enabled,
      this.errors,
      required this.id,
      this.missing,
      required this.name,
      required this.status,
      required this.updatedAt})
      : super._();
  @override
  WorkflowView rebuild(void Function(WorkflowViewBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  WorkflowViewBuilder toBuilder() => WorkflowViewBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is WorkflowView &&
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
    return (newBuiltValueToStringHelper(r'WorkflowView')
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

class WorkflowViewBuilder
    implements Builder<WorkflowView, WorkflowViewBuilder> {
  _$WorkflowView? _$v;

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

  WorkflowViewStatusEnum? _status;
  WorkflowViewStatusEnum? get status => _$this._status;
  set status(WorkflowViewStatusEnum? status) => _$this._status = status;

  DateTime? _updatedAt;
  DateTime? get updatedAt => _$this._updatedAt;
  set updatedAt(DateTime? updatedAt) => _$this._updatedAt = updatedAt;

  WorkflowViewBuilder() {
    WorkflowView._defaults(this);
  }

  WorkflowViewBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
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
  void replace(WorkflowView other) {
    _$v = other as _$WorkflowView;
  }

  @override
  void update(void Function(WorkflowViewBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  WorkflowView build() => _build();

  _$WorkflowView _build() {
    _$WorkflowView _$result;
    try {
      _$result = _$v ??
          _$WorkflowView._(
            enabled: BuiltValueNullFieldError.checkNotNull(
                enabled, r'WorkflowView', 'enabled'),
            errors: _errors?.build(),
            id: BuiltValueNullFieldError.checkNotNull(
                id, r'WorkflowView', 'id'),
            missing: _missing?.build(),
            name: BuiltValueNullFieldError.checkNotNull(
                name, r'WorkflowView', 'name'),
            status: BuiltValueNullFieldError.checkNotNull(
                status, r'WorkflowView', 'status'),
            updatedAt: BuiltValueNullFieldError.checkNotNull(
                updatedAt, r'WorkflowView', 'updatedAt'),
          );
    } catch (_) {
      late String _$failedField;
      try {
        _$failedField = 'errors';
        _errors?.build();

        _$failedField = 'missing';
        _missing?.build();
      } catch (e) {
        throw BuiltValueNestedFieldError(
            r'WorkflowView', _$failedField, e.toString());
      }
      rethrow;
    }
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

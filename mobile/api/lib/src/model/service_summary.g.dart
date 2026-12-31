// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'service_summary.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

const ServiceSummaryConnectionEnum _$serviceSummaryConnectionEnum_none =
    const ServiceSummaryConnectionEnum._('none');
const ServiceSummaryConnectionEnum _$serviceSummaryConnectionEnum_active =
    const ServiceSummaryConnectionEnum._('active');
const ServiceSummaryConnectionEnum _$serviceSummaryConnectionEnum_revoked =
    const ServiceSummaryConnectionEnum._('revoked');

ServiceSummaryConnectionEnum _$serviceSummaryConnectionEnumValueOf(
    String name) {
  switch (name) {
    case 'none':
      return _$serviceSummaryConnectionEnum_none;
    case 'active':
      return _$serviceSummaryConnectionEnum_active;
    case 'revoked':
      return _$serviceSummaryConnectionEnum_revoked;
    default:
      throw ArgumentError(name);
  }
}

final BuiltSet<ServiceSummaryConnectionEnum>
    _$serviceSummaryConnectionEnumValues =
    BuiltSet<ServiceSummaryConnectionEnum>(const <ServiceSummaryConnectionEnum>[
  _$serviceSummaryConnectionEnum_none,
  _$serviceSummaryConnectionEnum_active,
  _$serviceSummaryConnectionEnum_revoked,
]);

Serializer<ServiceSummaryConnectionEnum>
    _$serviceSummaryConnectionEnumSerializer =
    _$ServiceSummaryConnectionEnumSerializer();

class _$ServiceSummaryConnectionEnumSerializer
    implements PrimitiveSerializer<ServiceSummaryConnectionEnum> {
  static const Map<String, Object> _toWire = const <String, Object>{
    'none': 'none',
    'active': 'active',
    'revoked': 'revoked',
  };
  static const Map<Object, String> _fromWire = const <Object, String>{
    'none': 'none',
    'active': 'active',
    'revoked': 'revoked',
  };

  @override
  final Iterable<Type> types = const <Type>[ServiceSummaryConnectionEnum];
  @override
  final String wireName = 'ServiceSummaryConnectionEnum';

  @override
  Object serialize(Serializers serializers, ServiceSummaryConnectionEnum object,
          {FullType specifiedType = FullType.unspecified}) =>
      _toWire[object.name] ?? object.name;

  @override
  ServiceSummaryConnectionEnum deserialize(
          Serializers serializers, Object serialized,
          {FullType specifiedType = FullType.unspecified}) =>
      ServiceSummaryConnectionEnum.valueOf(
          _fromWire[serialized] ?? (serialized is String ? serialized : ''));
}

class _$ServiceSummary extends ServiceSummary {
  @override
  final String? accountName;
  @override
  final BuiltList<OperationSummary>? actions;
  @override
  final ServiceSummaryConnectionEnum connection;
  @override
  final String description;
  @override
  final bool enabled;
  @override
  final String id;
  @override
  final String name;
  @override
  final BuiltList<OperationSummary>? reactions;

  factory _$ServiceSummary([void Function(ServiceSummaryBuilder)? updates]) =>
      (ServiceSummaryBuilder()..update(updates))._build();

  _$ServiceSummary._(
      {this.accountName,
      this.actions,
      required this.connection,
      required this.description,
      required this.enabled,
      required this.id,
      required this.name,
      this.reactions})
      : super._();
  @override
  ServiceSummary rebuild(void Function(ServiceSummaryBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  ServiceSummaryBuilder toBuilder() => ServiceSummaryBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is ServiceSummary &&
        accountName == other.accountName &&
        actions == other.actions &&
        connection == other.connection &&
        description == other.description &&
        enabled == other.enabled &&
        id == other.id &&
        name == other.name &&
        reactions == other.reactions;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, accountName.hashCode);
    _$hash = $jc(_$hash, actions.hashCode);
    _$hash = $jc(_$hash, connection.hashCode);
    _$hash = $jc(_$hash, description.hashCode);
    _$hash = $jc(_$hash, enabled.hashCode);
    _$hash = $jc(_$hash, id.hashCode);
    _$hash = $jc(_$hash, name.hashCode);
    _$hash = $jc(_$hash, reactions.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'ServiceSummary')
          ..add('accountName', accountName)
          ..add('actions', actions)
          ..add('connection', connection)
          ..add('description', description)
          ..add('enabled', enabled)
          ..add('id', id)
          ..add('name', name)
          ..add('reactions', reactions))
        .toString();
  }
}

class ServiceSummaryBuilder
    implements Builder<ServiceSummary, ServiceSummaryBuilder> {
  _$ServiceSummary? _$v;

  String? _accountName;
  String? get accountName => _$this._accountName;
  set accountName(String? accountName) => _$this._accountName = accountName;

  ListBuilder<OperationSummary>? _actions;
  ListBuilder<OperationSummary> get actions =>
      _$this._actions ??= ListBuilder<OperationSummary>();
  set actions(ListBuilder<OperationSummary>? actions) =>
      _$this._actions = actions;

  ServiceSummaryConnectionEnum? _connection;
  ServiceSummaryConnectionEnum? get connection => _$this._connection;
  set connection(ServiceSummaryConnectionEnum? connection) =>
      _$this._connection = connection;

  String? _description;
  String? get description => _$this._description;
  set description(String? description) => _$this._description = description;

  bool? _enabled;
  bool? get enabled => _$this._enabled;
  set enabled(bool? enabled) => _$this._enabled = enabled;

  String? _id;
  String? get id => _$this._id;
  set id(String? id) => _$this._id = id;

  String? _name;
  String? get name => _$this._name;
  set name(String? name) => _$this._name = name;

  ListBuilder<OperationSummary>? _reactions;
  ListBuilder<OperationSummary> get reactions =>
      _$this._reactions ??= ListBuilder<OperationSummary>();
  set reactions(ListBuilder<OperationSummary>? reactions) =>
      _$this._reactions = reactions;

  ServiceSummaryBuilder() {
    ServiceSummary._defaults(this);
  }

  ServiceSummaryBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _accountName = $v.accountName;
      _actions = $v.actions?.toBuilder();
      _connection = $v.connection;
      _description = $v.description;
      _enabled = $v.enabled;
      _id = $v.id;
      _name = $v.name;
      _reactions = $v.reactions?.toBuilder();
      _$v = null;
    }
    return this;
  }

  @override
  void replace(ServiceSummary other) {
    _$v = other as _$ServiceSummary;
  }

  @override
  void update(void Function(ServiceSummaryBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  ServiceSummary build() => _build();

  _$ServiceSummary _build() {
    _$ServiceSummary _$result;
    try {
      _$result = _$v ??
          _$ServiceSummary._(
            accountName: accountName,
            actions: _actions?.build(),
            connection: BuiltValueNullFieldError.checkNotNull(
                connection, r'ServiceSummary', 'connection'),
            description: BuiltValueNullFieldError.checkNotNull(
                description, r'ServiceSummary', 'description'),
            enabled: BuiltValueNullFieldError.checkNotNull(
                enabled, r'ServiceSummary', 'enabled'),
            id: BuiltValueNullFieldError.checkNotNull(
                id, r'ServiceSummary', 'id'),
            name: BuiltValueNullFieldError.checkNotNull(
                name, r'ServiceSummary', 'name'),
            reactions: _reactions?.build(),
          );
    } catch (_) {
      late String _$failedField;
      try {
        _$failedField = 'actions';
        _actions?.build();

        _$failedField = 'reactions';
        _reactions?.build();
      } catch (e) {
        throw BuiltValueNestedFieldError(
            r'ServiceSummary', _$failedField, e.toString());
      }
      rethrow;
    }
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

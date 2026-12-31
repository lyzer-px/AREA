// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'service_detail.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

const ServiceDetailConnectionEnum _$serviceDetailConnectionEnum_none =
    const ServiceDetailConnectionEnum._('none');
const ServiceDetailConnectionEnum _$serviceDetailConnectionEnum_active =
    const ServiceDetailConnectionEnum._('active');
const ServiceDetailConnectionEnum _$serviceDetailConnectionEnum_revoked =
    const ServiceDetailConnectionEnum._('revoked');

ServiceDetailConnectionEnum _$serviceDetailConnectionEnumValueOf(String name) {
  switch (name) {
    case 'none':
      return _$serviceDetailConnectionEnum_none;
    case 'active':
      return _$serviceDetailConnectionEnum_active;
    case 'revoked':
      return _$serviceDetailConnectionEnum_revoked;
    default:
      throw ArgumentError(name);
  }
}

final BuiltSet<ServiceDetailConnectionEnum>
    _$serviceDetailConnectionEnumValues =
    BuiltSet<ServiceDetailConnectionEnum>(const <ServiceDetailConnectionEnum>[
  _$serviceDetailConnectionEnum_none,
  _$serviceDetailConnectionEnum_active,
  _$serviceDetailConnectionEnum_revoked,
]);

Serializer<ServiceDetailConnectionEnum>
    _$serviceDetailConnectionEnumSerializer =
    _$ServiceDetailConnectionEnumSerializer();

class _$ServiceDetailConnectionEnumSerializer
    implements PrimitiveSerializer<ServiceDetailConnectionEnum> {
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
  final Iterable<Type> types = const <Type>[ServiceDetailConnectionEnum];
  @override
  final String wireName = 'ServiceDetailConnectionEnum';

  @override
  Object serialize(Serializers serializers, ServiceDetailConnectionEnum object,
          {FullType specifiedType = FullType.unspecified}) =>
      _toWire[object.name] ?? object.name;

  @override
  ServiceDetailConnectionEnum deserialize(
          Serializers serializers, Object serialized,
          {FullType specifiedType = FullType.unspecified}) =>
      ServiceDetailConnectionEnum.valueOf(
          _fromWire[serialized] ?? (serialized is String ? serialized : ''));
}

class _$ServiceDetail extends ServiceDetail {
  @override
  final String? accountName;
  @override
  final BuiltList<ActionOutput>? actions;
  @override
  final ServiceDetailConnectionEnum connection;
  @override
  final String description;
  @override
  final bool enabled;
  @override
  final String id;
  @override
  final String name;
  @override
  final BuiltList<ReactionOutput>? reactions;

  factory _$ServiceDetail([void Function(ServiceDetailBuilder)? updates]) =>
      (ServiceDetailBuilder()..update(updates))._build();

  _$ServiceDetail._(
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
  ServiceDetail rebuild(void Function(ServiceDetailBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  ServiceDetailBuilder toBuilder() => ServiceDetailBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is ServiceDetail &&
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
    return (newBuiltValueToStringHelper(r'ServiceDetail')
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

class ServiceDetailBuilder
    implements Builder<ServiceDetail, ServiceDetailBuilder> {
  _$ServiceDetail? _$v;

  String? _accountName;
  String? get accountName => _$this._accountName;
  set accountName(String? accountName) => _$this._accountName = accountName;

  ListBuilder<ActionOutput>? _actions;
  ListBuilder<ActionOutput> get actions =>
      _$this._actions ??= ListBuilder<ActionOutput>();
  set actions(ListBuilder<ActionOutput>? actions) => _$this._actions = actions;

  ServiceDetailConnectionEnum? _connection;
  ServiceDetailConnectionEnum? get connection => _$this._connection;
  set connection(ServiceDetailConnectionEnum? connection) =>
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

  ListBuilder<ReactionOutput>? _reactions;
  ListBuilder<ReactionOutput> get reactions =>
      _$this._reactions ??= ListBuilder<ReactionOutput>();
  set reactions(ListBuilder<ReactionOutput>? reactions) =>
      _$this._reactions = reactions;

  ServiceDetailBuilder() {
    ServiceDetail._defaults(this);
  }

  ServiceDetailBuilder get _$this {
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
  void replace(ServiceDetail other) {
    _$v = other as _$ServiceDetail;
  }

  @override
  void update(void Function(ServiceDetailBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  ServiceDetail build() => _build();

  _$ServiceDetail _build() {
    _$ServiceDetail _$result;
    try {
      _$result = _$v ??
          _$ServiceDetail._(
            accountName: accountName,
            actions: _actions?.build(),
            connection: BuiltValueNullFieldError.checkNotNull(
                connection, r'ServiceDetail', 'connection'),
            description: BuiltValueNullFieldError.checkNotNull(
                description, r'ServiceDetail', 'description'),
            enabled: BuiltValueNullFieldError.checkNotNull(
                enabled, r'ServiceDetail', 'enabled'),
            id: BuiltValueNullFieldError.checkNotNull(
                id, r'ServiceDetail', 'id'),
            name: BuiltValueNullFieldError.checkNotNull(
                name, r'ServiceDetail', 'name'),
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
            r'ServiceDetail', _$failedField, e.toString());
      }
      rethrow;
    }
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

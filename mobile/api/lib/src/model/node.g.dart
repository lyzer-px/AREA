// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'node.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

const NodeTypeEnum _$nodeTypeEnum_trigger = const NodeTypeEnum._('trigger');
const NodeTypeEnum _$nodeTypeEnum_reaction = const NodeTypeEnum._('reaction');
const NodeTypeEnum _$nodeTypeEnum_condition = const NodeTypeEnum._('condition');

NodeTypeEnum _$nodeTypeEnumValueOf(String name) {
  switch (name) {
    case 'trigger':
      return _$nodeTypeEnum_trigger;
    case 'reaction':
      return _$nodeTypeEnum_reaction;
    case 'condition':
      return _$nodeTypeEnum_condition;
    default:
      throw ArgumentError(name);
  }
}

final BuiltSet<NodeTypeEnum> _$nodeTypeEnumValues =
    BuiltSet<NodeTypeEnum>(const <NodeTypeEnum>[
  _$nodeTypeEnum_trigger,
  _$nodeTypeEnum_reaction,
  _$nodeTypeEnum_condition,
]);

Serializer<NodeTypeEnum> _$nodeTypeEnumSerializer = _$NodeTypeEnumSerializer();

class _$NodeTypeEnumSerializer implements PrimitiveSerializer<NodeTypeEnum> {
  static const Map<String, Object> _toWire = const <String, Object>{
    'trigger': 'trigger',
    'reaction': 'reaction',
    'condition': 'condition',
  };
  static const Map<Object, String> _fromWire = const <Object, String>{
    'trigger': 'trigger',
    'reaction': 'reaction',
    'condition': 'condition',
  };

  @override
  final Iterable<Type> types = const <Type>[NodeTypeEnum];
  @override
  final String wireName = 'NodeTypeEnum';

  @override
  Object serialize(Serializers serializers, NodeTypeEnum object,
          {FullType specifiedType = FullType.unspecified}) =>
      _toWire[object.name] ?? object.name;

  @override
  NodeTypeEnum deserialize(Serializers serializers, Object serialized,
          {FullType specifiedType = FullType.unspecified}) =>
      NodeTypeEnum.valueOf(
          _fromWire[serialized] ?? (serialized is String ? serialized : ''));
}

class _$Node extends Node {
  @override
  final String? action;
  @override
  final bool? continueOnFailure;
  @override
  final BuiltMap<String, JsonObject?>? fields;
  @override
  final String id;
  @override
  final String? match;
  @override
  final String? reaction;
  @override
  final String? service;
  @override
  final BuiltList<Test>? tests;
  @override
  final NodeTypeEnum type;

  factory _$Node([void Function(NodeBuilder)? updates]) =>
      (NodeBuilder()..update(updates))._build();

  _$Node._(
      {this.action,
      this.continueOnFailure,
      this.fields,
      required this.id,
      this.match,
      this.reaction,
      this.service,
      this.tests,
      required this.type})
      : super._();
  @override
  Node rebuild(void Function(NodeBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  NodeBuilder toBuilder() => NodeBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is Node &&
        action == other.action &&
        continueOnFailure == other.continueOnFailure &&
        fields == other.fields &&
        id == other.id &&
        match == other.match &&
        reaction == other.reaction &&
        service == other.service &&
        tests == other.tests &&
        type == other.type;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, action.hashCode);
    _$hash = $jc(_$hash, continueOnFailure.hashCode);
    _$hash = $jc(_$hash, fields.hashCode);
    _$hash = $jc(_$hash, id.hashCode);
    _$hash = $jc(_$hash, match.hashCode);
    _$hash = $jc(_$hash, reaction.hashCode);
    _$hash = $jc(_$hash, service.hashCode);
    _$hash = $jc(_$hash, tests.hashCode);
    _$hash = $jc(_$hash, type.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'Node')
          ..add('action', action)
          ..add('continueOnFailure', continueOnFailure)
          ..add('fields', fields)
          ..add('id', id)
          ..add('match', match)
          ..add('reaction', reaction)
          ..add('service', service)
          ..add('tests', tests)
          ..add('type', type))
        .toString();
  }
}

class NodeBuilder implements Builder<Node, NodeBuilder> {
  _$Node? _$v;

  String? _action;
  String? get action => _$this._action;
  set action(String? action) => _$this._action = action;

  bool? _continueOnFailure;
  bool? get continueOnFailure => _$this._continueOnFailure;
  set continueOnFailure(bool? continueOnFailure) =>
      _$this._continueOnFailure = continueOnFailure;

  MapBuilder<String, JsonObject?>? _fields;
  MapBuilder<String, JsonObject?> get fields =>
      _$this._fields ??= MapBuilder<String, JsonObject?>();
  set fields(MapBuilder<String, JsonObject?>? fields) =>
      _$this._fields = fields;

  String? _id;
  String? get id => _$this._id;
  set id(String? id) => _$this._id = id;

  String? _match;
  String? get match => _$this._match;
  set match(String? match) => _$this._match = match;

  String? _reaction;
  String? get reaction => _$this._reaction;
  set reaction(String? reaction) => _$this._reaction = reaction;

  String? _service;
  String? get service => _$this._service;
  set service(String? service) => _$this._service = service;

  ListBuilder<Test>? _tests;
  ListBuilder<Test> get tests => _$this._tests ??= ListBuilder<Test>();
  set tests(ListBuilder<Test>? tests) => _$this._tests = tests;

  NodeTypeEnum? _type;
  NodeTypeEnum? get type => _$this._type;
  set type(NodeTypeEnum? type) => _$this._type = type;

  NodeBuilder() {
    Node._defaults(this);
  }

  NodeBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _action = $v.action;
      _continueOnFailure = $v.continueOnFailure;
      _fields = $v.fields?.toBuilder();
      _id = $v.id;
      _match = $v.match;
      _reaction = $v.reaction;
      _service = $v.service;
      _tests = $v.tests?.toBuilder();
      _type = $v.type;
      _$v = null;
    }
    return this;
  }

  @override
  void replace(Node other) {
    _$v = other as _$Node;
  }

  @override
  void update(void Function(NodeBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  Node build() => _build();

  _$Node _build() {
    _$Node _$result;
    try {
      _$result = _$v ??
          _$Node._(
            action: action,
            continueOnFailure: continueOnFailure,
            fields: _fields?.build(),
            id: BuiltValueNullFieldError.checkNotNull(id, r'Node', 'id'),
            match: match,
            reaction: reaction,
            service: service,
            tests: _tests?.build(),
            type: BuiltValueNullFieldError.checkNotNull(type, r'Node', 'type'),
          );
    } catch (_) {
      late String _$failedField;
      try {
        _$failedField = 'fields';
        _fields?.build();

        _$failedField = 'tests';
        _tests?.build();
      } catch (e) {
        throw BuiltValueNestedFieldError(r'Node', _$failedField, e.toString());
      }
      rethrow;
    }
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

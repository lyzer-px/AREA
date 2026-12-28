// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'graph.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

const GraphVersionEnum _$graphVersionEnum_number1 =
    const GraphVersionEnum._('number1');

GraphVersionEnum _$graphVersionEnumValueOf(String name) {
  switch (name) {
    case 'number1':
      return _$graphVersionEnum_number1;
    default:
      throw ArgumentError(name);
  }
}

final BuiltSet<GraphVersionEnum> _$graphVersionEnumValues =
    BuiltSet<GraphVersionEnum>(const <GraphVersionEnum>[
  _$graphVersionEnum_number1,
]);

Serializer<GraphVersionEnum> _$graphVersionEnumSerializer =
    _$GraphVersionEnumSerializer();

class _$GraphVersionEnumSerializer
    implements PrimitiveSerializer<GraphVersionEnum> {
  static const Map<String, Object> _toWire = const <String, Object>{
    'number1': 1,
  };
  static const Map<Object, String> _fromWire = const <Object, String>{
    1: 'number1',
  };

  @override
  final Iterable<Type> types = const <Type>[GraphVersionEnum];
  @override
  final String wireName = 'GraphVersionEnum';

  @override
  Object serialize(Serializers serializers, GraphVersionEnum object,
          {FullType specifiedType = FullType.unspecified}) =>
      _toWire[object.name] ?? object.name;

  @override
  GraphVersionEnum deserialize(Serializers serializers, Object serialized,
          {FullType specifiedType = FullType.unspecified}) =>
      GraphVersionEnum.valueOf(
          _fromWire[serialized] ?? (serialized is String ? serialized : ''));
}

class _$Graph extends Graph {
  @override
  final BuiltList<Connection>? connections;
  @override
  final String name;
  @override
  final BuiltList<Node>? nodes;
  @override
  final GraphVersionEnum version;

  factory _$Graph([void Function(GraphBuilder)? updates]) =>
      (GraphBuilder()..update(updates))._build();

  _$Graph._(
      {this.connections, required this.name, this.nodes, required this.version})
      : super._();
  @override
  Graph rebuild(void Function(GraphBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  GraphBuilder toBuilder() => GraphBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is Graph &&
        connections == other.connections &&
        name == other.name &&
        nodes == other.nodes &&
        version == other.version;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, connections.hashCode);
    _$hash = $jc(_$hash, name.hashCode);
    _$hash = $jc(_$hash, nodes.hashCode);
    _$hash = $jc(_$hash, version.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'Graph')
          ..add('connections', connections)
          ..add('name', name)
          ..add('nodes', nodes)
          ..add('version', version))
        .toString();
  }
}

class GraphBuilder implements Builder<Graph, GraphBuilder> {
  _$Graph? _$v;

  ListBuilder<Connection>? _connections;
  ListBuilder<Connection> get connections =>
      _$this._connections ??= ListBuilder<Connection>();
  set connections(ListBuilder<Connection>? connections) =>
      _$this._connections = connections;

  String? _name;
  String? get name => _$this._name;
  set name(String? name) => _$this._name = name;

  ListBuilder<Node>? _nodes;
  ListBuilder<Node> get nodes => _$this._nodes ??= ListBuilder<Node>();
  set nodes(ListBuilder<Node>? nodes) => _$this._nodes = nodes;

  GraphVersionEnum? _version;
  GraphVersionEnum? get version => _$this._version;
  set version(GraphVersionEnum? version) => _$this._version = version;

  GraphBuilder() {
    Graph._defaults(this);
  }

  GraphBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _connections = $v.connections?.toBuilder();
      _name = $v.name;
      _nodes = $v.nodes?.toBuilder();
      _version = $v.version;
      _$v = null;
    }
    return this;
  }

  @override
  void replace(Graph other) {
    _$v = other as _$Graph;
  }

  @override
  void update(void Function(GraphBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  Graph build() => _build();

  _$Graph _build() {
    _$Graph _$result;
    try {
      _$result = _$v ??
          _$Graph._(
            connections: _connections?.build(),
            name: BuiltValueNullFieldError.checkNotNull(name, r'Graph', 'name'),
            nodes: _nodes?.build(),
            version: BuiltValueNullFieldError.checkNotNull(
                version, r'Graph', 'version'),
          );
    } catch (_) {
      late String _$failedField;
      try {
        _$failedField = 'connections';
        _connections?.build();

        _$failedField = 'nodes';
        _nodes?.build();
      } catch (e) {
        throw BuiltValueNestedFieldError(r'Graph', _$failedField, e.toString());
      }
      rethrow;
    }
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

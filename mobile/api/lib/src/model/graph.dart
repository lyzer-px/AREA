//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_collection/built_collection.dart';
import 'package:area_api/src/model/connection.dart';
import 'package:area_api/src/model/node.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'graph.g.dart';

/// Graph
///
/// Properties:
/// * [connections]
/// * [name]
/// * [nodes]
/// * [version] - The document format, 1
@BuiltValue()
abstract class Graph implements Built<Graph, GraphBuilder> {
  @BuiltValueField(wireName: r'connections')
  BuiltList<Connection>? get connections;

  @BuiltValueField(wireName: r'name')
  String get name;

  @BuiltValueField(wireName: r'nodes')
  BuiltList<Node>? get nodes;

  /// The document format, 1
  @BuiltValueField(wireName: r'version')
  GraphVersionEnum get version;
  // enum versionEnum {  1,  };

  Graph._();

  factory Graph([void updates(GraphBuilder b)]) = _$Graph;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(GraphBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<Graph> get serializer => _$GraphSerializer();
}

class _$GraphSerializer implements PrimitiveSerializer<Graph> {
  @override
  final Iterable<Type> types = const [Graph, _$Graph];

  @override
  final String wireName = r'Graph';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    Graph object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'connections';
    yield object.connections == null
        ? null
        : serializers.serialize(
            object.connections,
            specifiedType:
                const FullType.nullable(BuiltList, [FullType(Connection)]),
          );
    yield r'name';
    yield serializers.serialize(
      object.name,
      specifiedType: const FullType(String),
    );
    yield r'nodes';
    yield object.nodes == null
        ? null
        : serializers.serialize(
            object.nodes,
            specifiedType: const FullType.nullable(BuiltList, [FullType(Node)]),
          );
    yield r'version';
    yield serializers.serialize(
      object.version,
      specifiedType: const FullType(GraphVersionEnum),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    Graph object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object,
            specifiedType: specifiedType)
        .toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required GraphBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'connections':
          final valueDes = serializers.deserialize(
            value,
            specifiedType:
                const FullType.nullable(BuiltList, [FullType(Connection)]),
          ) as BuiltList<Connection>?;
          if (valueDes == null) continue;
          result.connections.replace(valueDes);
          break;
        case r'name':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.name = valueDes;
          break;
        case r'nodes':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(BuiltList, [FullType(Node)]),
          ) as BuiltList<Node>?;
          if (valueDes == null) continue;
          result.nodes.replace(valueDes);
          break;
        case r'version':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(GraphVersionEnum),
          ) as GraphVersionEnum;
          result.version = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  Graph deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = GraphBuilder();
    final serializedList = (serialized as Iterable<Object?>).toList();
    final unhandled = <Object?>[];
    _deserializeProperties(
      serializers,
      serialized,
      specifiedType: specifiedType,
      serializedList: serializedList,
      unhandled: unhandled,
      result: result,
    );
    return result.build();
  }
}

/// The document format, 1
class GraphVersionEnum extends EnumClass {
  @BuiltValueEnumConst(wireNumber: 1)
  static const GraphVersionEnum number1 = _$graphVersionEnum_number1;

  static Serializer<GraphVersionEnum> get serializer =>
      _$graphVersionEnumSerializer;

  const GraphVersionEnum._(String name) : super(name);

  static BuiltSet<GraphVersionEnum> get values => _$graphVersionEnumValues;
  static GraphVersionEnum valueOf(String name) =>
      _$graphVersionEnumValueOf(name);
}

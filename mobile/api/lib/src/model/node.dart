//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_collection/built_collection.dart';
import 'package:area_api/src/model/test.dart';
import 'package:built_value/json_object.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'node.g.dart';

/// Node
///
/// Properties:
/// * [action] - Trigger
/// * [continueOnFailure] - Reaction: a failure does not stop the run
/// * [fields] - Trigger and reaction: the values of the catalogue's fields
/// * [id] - Unique in the workflow; key paths name it
/// * [match] - Condition: all or any
/// * [reaction] - Reaction
/// * [service] - Trigger and reaction
/// * [tests] - Condition
/// * [type]
@BuiltValue()
abstract class Node implements Built<Node, NodeBuilder> {
  /// Trigger
  @BuiltValueField(wireName: r'action')
  String? get action;

  /// Reaction: a failure does not stop the run
  @BuiltValueField(wireName: r'continue_on_failure')
  bool? get continueOnFailure;

  /// Trigger and reaction: the values of the catalogue's fields
  @BuiltValueField(wireName: r'fields')
  BuiltMap<String, JsonObject?>? get fields;

  /// Unique in the workflow; key paths name it
  @BuiltValueField(wireName: r'id')
  String get id;

  /// Condition: all or any
  @BuiltValueField(wireName: r'match')
  String? get match;

  /// Reaction
  @BuiltValueField(wireName: r'reaction')
  String? get reaction;

  /// Trigger and reaction
  @BuiltValueField(wireName: r'service')
  String? get service;

  /// Condition
  @BuiltValueField(wireName: r'tests')
  BuiltList<Test>? get tests;

  @BuiltValueField(wireName: r'type')
  NodeTypeEnum get type;
  // enum typeEnum {  trigger,  reaction,  condition,  };

  Node._();

  factory Node([void updates(NodeBuilder b)]) = _$Node;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(NodeBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<Node> get serializer => _$NodeSerializer();
}

class _$NodeSerializer implements PrimitiveSerializer<Node> {
  @override
  final Iterable<Type> types = const [Node, _$Node];

  @override
  final String wireName = r'Node';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    Node object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    if (object.action != null) {
      yield r'action';
      yield serializers.serialize(
        object.action,
        specifiedType: const FullType(String),
      );
    }
    if (object.continueOnFailure != null) {
      yield r'continue_on_failure';
      yield serializers.serialize(
        object.continueOnFailure,
        specifiedType: const FullType(bool),
      );
    }
    if (object.fields != null) {
      yield r'fields';
      yield serializers.serialize(
        object.fields,
        specifiedType: const FullType(
            BuiltMap, [FullType(String), FullType.nullable(JsonObject)]),
      );
    }
    yield r'id';
    yield serializers.serialize(
      object.id,
      specifiedType: const FullType(String),
    );
    if (object.match != null) {
      yield r'match';
      yield serializers.serialize(
        object.match,
        specifiedType: const FullType(String),
      );
    }
    if (object.reaction != null) {
      yield r'reaction';
      yield serializers.serialize(
        object.reaction,
        specifiedType: const FullType(String),
      );
    }
    if (object.service != null) {
      yield r'service';
      yield serializers.serialize(
        object.service,
        specifiedType: const FullType(String),
      );
    }
    if (object.tests != null) {
      yield r'tests';
      yield serializers.serialize(
        object.tests,
        specifiedType: const FullType.nullable(BuiltList, [FullType(Test)]),
      );
    }
    yield r'type';
    yield serializers.serialize(
      object.type,
      specifiedType: const FullType(NodeTypeEnum),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    Node object, {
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
    required NodeBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'action':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(String),
          ) as String?;
          if (valueDes == null) continue;
          result.action = valueDes;
          break;
        case r'continue_on_failure':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(bool),
          ) as bool?;
          if (valueDes == null) continue;
          result.continueOnFailure = valueDes;
          break;
        case r'fields':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(
                BuiltMap, [FullType(String), FullType.nullable(JsonObject)]),
          ) as BuiltMap<String, JsonObject?>?;
          if (valueDes == null) continue;
          result.fields.replace(valueDes);
          break;
        case r'id':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.id = valueDes;
          break;
        case r'match':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(String),
          ) as String?;
          if (valueDes == null) continue;
          result.match = valueDes;
          break;
        case r'reaction':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(String),
          ) as String?;
          if (valueDes == null) continue;
          result.reaction = valueDes;
          break;
        case r'service':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(String),
          ) as String?;
          if (valueDes == null) continue;
          result.service = valueDes;
          break;
        case r'tests':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(BuiltList, [FullType(Test)]),
          ) as BuiltList<Test>?;
          if (valueDes == null) continue;
          result.tests.replace(valueDes);
          break;
        case r'type':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(NodeTypeEnum),
          ) as NodeTypeEnum;
          result.type = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  Node deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = NodeBuilder();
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

class NodeTypeEnum extends EnumClass {
  @BuiltValueEnumConst(wireName: r'trigger')
  static const NodeTypeEnum trigger = _$nodeTypeEnum_trigger;
  @BuiltValueEnumConst(wireName: r'reaction')
  static const NodeTypeEnum reaction = _$nodeTypeEnum_reaction;
  @BuiltValueEnumConst(wireName: r'condition')
  static const NodeTypeEnum condition = _$nodeTypeEnum_condition;

  static Serializer<NodeTypeEnum> get serializer => _$nodeTypeEnumSerializer;

  const NodeTypeEnum._(String name) : super(name);

  static BuiltSet<NodeTypeEnum> get values => _$nodeTypeEnumValues;
  static NodeTypeEnum valueOf(String name) => _$nodeTypeEnumValueOf(name);
}

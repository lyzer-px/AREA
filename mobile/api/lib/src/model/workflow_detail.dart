//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:area_api/src/model/issue.dart';
import 'package:built_collection/built_collection.dart';
import 'package:area_api/src/model/graph.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'workflow_detail.g.dart';

/// WorkflowDetail
///
/// Properties:
/// * [definition] - The document, as saved
/// * [enabled]
/// * [errors] - What makes it invalid: broken rules, unknown keys, bad key paths
/// * [id]
/// * [missing] - What makes it a draft: empty required fields, services not connected
/// * [name]
/// * [status] - Set by the server at every save (RG20)
/// * [updatedAt]
@BuiltValue()
abstract class WorkflowDetail
    implements Built<WorkflowDetail, WorkflowDetailBuilder> {
  /// The document, as saved
  @BuiltValueField(wireName: r'definition')
  Graph get definition;

  @BuiltValueField(wireName: r'enabled')
  bool get enabled;

  /// What makes it invalid: broken rules, unknown keys, bad key paths
  @BuiltValueField(wireName: r'errors')
  BuiltList<Issue>? get errors;

  @BuiltValueField(wireName: r'id')
  String get id;

  /// What makes it a draft: empty required fields, services not connected
  @BuiltValueField(wireName: r'missing')
  BuiltList<Issue>? get missing;

  @BuiltValueField(wireName: r'name')
  String get name;

  /// Set by the server at every save (RG20)
  @BuiltValueField(wireName: r'status')
  WorkflowDetailStatusEnum get status;
  // enum statusEnum {  complete,  draft,  invalid,  };

  @BuiltValueField(wireName: r'updated_at')
  DateTime get updatedAt;

  WorkflowDetail._();

  factory WorkflowDetail([void updates(WorkflowDetailBuilder b)]) =
      _$WorkflowDetail;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(WorkflowDetailBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<WorkflowDetail> get serializer =>
      _$WorkflowDetailSerializer();
}

class _$WorkflowDetailSerializer
    implements PrimitiveSerializer<WorkflowDetail> {
  @override
  final Iterable<Type> types = const [WorkflowDetail, _$WorkflowDetail];

  @override
  final String wireName = r'WorkflowDetail';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    WorkflowDetail object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'definition';
    yield serializers.serialize(
      object.definition,
      specifiedType: const FullType(Graph),
    );
    yield r'enabled';
    yield serializers.serialize(
      object.enabled,
      specifiedType: const FullType(bool),
    );
    yield r'errors';
    yield object.errors == null
        ? null
        : serializers.serialize(
            object.errors,
            specifiedType:
                const FullType.nullable(BuiltList, [FullType(Issue)]),
          );
    yield r'id';
    yield serializers.serialize(
      object.id,
      specifiedType: const FullType(String),
    );
    yield r'missing';
    yield object.missing == null
        ? null
        : serializers.serialize(
            object.missing,
            specifiedType:
                const FullType.nullable(BuiltList, [FullType(Issue)]),
          );
    yield r'name';
    yield serializers.serialize(
      object.name,
      specifiedType: const FullType(String),
    );
    yield r'status';
    yield serializers.serialize(
      object.status,
      specifiedType: const FullType(WorkflowDetailStatusEnum),
    );
    yield r'updated_at';
    yield serializers.serialize(
      object.updatedAt,
      specifiedType: const FullType(DateTime),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    WorkflowDetail object, {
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
    required WorkflowDetailBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'definition':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(Graph),
          ) as Graph;
          result.definition.replace(valueDes);
          break;
        case r'enabled':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(bool),
          ) as bool;
          result.enabled = valueDes;
          break;
        case r'errors':
          final valueDes = serializers.deserialize(
            value,
            specifiedType:
                const FullType.nullable(BuiltList, [FullType(Issue)]),
          ) as BuiltList<Issue>?;
          if (valueDes == null) continue;
          result.errors.replace(valueDes);
          break;
        case r'id':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.id = valueDes;
          break;
        case r'missing':
          final valueDes = serializers.deserialize(
            value,
            specifiedType:
                const FullType.nullable(BuiltList, [FullType(Issue)]),
          ) as BuiltList<Issue>?;
          if (valueDes == null) continue;
          result.missing.replace(valueDes);
          break;
        case r'name':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.name = valueDes;
          break;
        case r'status':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(WorkflowDetailStatusEnum),
          ) as WorkflowDetailStatusEnum;
          result.status = valueDes;
          break;
        case r'updated_at':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(DateTime),
          ) as DateTime;
          result.updatedAt = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  WorkflowDetail deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = WorkflowDetailBuilder();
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

/// Set by the server at every save (RG20)
class WorkflowDetailStatusEnum extends EnumClass {
  @BuiltValueEnumConst(wireName: r'complete')
  static const WorkflowDetailStatusEnum complete =
      _$workflowDetailStatusEnum_complete;
  @BuiltValueEnumConst(wireName: r'draft')
  static const WorkflowDetailStatusEnum draft =
      _$workflowDetailStatusEnum_draft;
  @BuiltValueEnumConst(wireName: r'invalid')
  static const WorkflowDetailStatusEnum invalid =
      _$workflowDetailStatusEnum_invalid;

  static Serializer<WorkflowDetailStatusEnum> get serializer =>
      _$workflowDetailStatusEnumSerializer;

  const WorkflowDetailStatusEnum._(String name) : super(name);

  static BuiltSet<WorkflowDetailStatusEnum> get values =>
      _$workflowDetailStatusEnumValues;
  static WorkflowDetailStatusEnum valueOf(String name) =>
      _$workflowDetailStatusEnumValueOf(name);
}

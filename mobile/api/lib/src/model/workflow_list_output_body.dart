//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_collection/built_collection.dart';
import 'package:area_api/src/model/workflow_summary.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'workflow_list_output_body.g.dart';

/// WorkflowListOutputBody
///
/// Properties:
/// * [workflows]
@BuiltValue()
abstract class WorkflowListOutputBody
    implements Built<WorkflowListOutputBody, WorkflowListOutputBodyBuilder> {
  @BuiltValueField(wireName: r'workflows')
  BuiltList<WorkflowSummary>? get workflows;

  WorkflowListOutputBody._();

  factory WorkflowListOutputBody(
          [void updates(WorkflowListOutputBodyBuilder b)]) =
      _$WorkflowListOutputBody;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(WorkflowListOutputBodyBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<WorkflowListOutputBody> get serializer =>
      _$WorkflowListOutputBodySerializer();
}

class _$WorkflowListOutputBodySerializer
    implements PrimitiveSerializer<WorkflowListOutputBody> {
  @override
  final Iterable<Type> types = const [
    WorkflowListOutputBody,
    _$WorkflowListOutputBody
  ];

  @override
  final String wireName = r'WorkflowListOutputBody';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    WorkflowListOutputBody object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'workflows';
    yield object.workflows == null
        ? null
        : serializers.serialize(
            object.workflows,
            specifiedType:
                const FullType.nullable(BuiltList, [FullType(WorkflowSummary)]),
          );
  }

  @override
  Object serialize(
    Serializers serializers,
    WorkflowListOutputBody object, {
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
    required WorkflowListOutputBodyBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'workflows':
          final valueDes = serializers.deserialize(
            value,
            specifiedType:
                const FullType.nullable(BuiltList, [FullType(WorkflowSummary)]),
          ) as BuiltList<WorkflowSummary>?;
          if (valueDes == null) continue;
          result.workflows.replace(valueDes);
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  WorkflowListOutputBody deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = WorkflowListOutputBodyBuilder();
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

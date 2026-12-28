//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:area_api/src/model/workflow_detail.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'workflow_detail_output_body.g.dart';

/// WorkflowDetailOutputBody
///
/// Properties:
/// * [workflow]
@BuiltValue()
abstract class WorkflowDetailOutputBody
    implements
        Built<WorkflowDetailOutputBody, WorkflowDetailOutputBodyBuilder> {
  @BuiltValueField(wireName: r'workflow')
  WorkflowDetail get workflow;

  WorkflowDetailOutputBody._();

  factory WorkflowDetailOutputBody(
          [void updates(WorkflowDetailOutputBodyBuilder b)]) =
      _$WorkflowDetailOutputBody;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(WorkflowDetailOutputBodyBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<WorkflowDetailOutputBody> get serializer =>
      _$WorkflowDetailOutputBodySerializer();
}

class _$WorkflowDetailOutputBodySerializer
    implements PrimitiveSerializer<WorkflowDetailOutputBody> {
  @override
  final Iterable<Type> types = const [
    WorkflowDetailOutputBody,
    _$WorkflowDetailOutputBody
  ];

  @override
  final String wireName = r'WorkflowDetailOutputBody';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    WorkflowDetailOutputBody object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'workflow';
    yield serializers.serialize(
      object.workflow,
      specifiedType: const FullType(WorkflowDetail),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    WorkflowDetailOutputBody object, {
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
    required WorkflowDetailOutputBodyBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'workflow':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(WorkflowDetail),
          ) as WorkflowDetail;
          result.workflow.replace(valueDes);
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  WorkflowDetailOutputBody deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = WorkflowDetailOutputBodyBuilder();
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

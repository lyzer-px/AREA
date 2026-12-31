//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:area_api/src/model/workflow_view.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'workflow_output_body.g.dart';

/// WorkflowOutputBody
///
/// Properties:
/// * [workflow]
@BuiltValue()
abstract class WorkflowOutputBody
    implements Built<WorkflowOutputBody, WorkflowOutputBodyBuilder> {
  @BuiltValueField(wireName: r'workflow')
  WorkflowView get workflow;

  WorkflowOutputBody._();

  factory WorkflowOutputBody([void updates(WorkflowOutputBodyBuilder b)]) =
      _$WorkflowOutputBody;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(WorkflowOutputBodyBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<WorkflowOutputBody> get serializer =>
      _$WorkflowOutputBodySerializer();
}

class _$WorkflowOutputBodySerializer
    implements PrimitiveSerializer<WorkflowOutputBody> {
  @override
  final Iterable<Type> types = const [WorkflowOutputBody, _$WorkflowOutputBody];

  @override
  final String wireName = r'WorkflowOutputBody';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    WorkflowOutputBody object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'workflow';
    yield serializers.serialize(
      object.workflow,
      specifiedType: const FullType(WorkflowView),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    WorkflowOutputBody object, {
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
    required WorkflowOutputBodyBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'workflow':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(WorkflowView),
          ) as WorkflowView;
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
  WorkflowOutputBody deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = WorkflowOutputBodyBuilder();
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

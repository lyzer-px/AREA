//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'run_started_output_body.g.dart';

/// RunStartedOutputBody
///
/// Properties:
/// * [runId] - The run's id, for GET /runs/{id}; it may still be queued
@BuiltValue()
abstract class RunStartedOutputBody
    implements Built<RunStartedOutputBody, RunStartedOutputBodyBuilder> {
  /// The run's id, for GET /runs/{id}; it may still be queued
  @BuiltValueField(wireName: r'run_id')
  String get runId;

  RunStartedOutputBody._();

  factory RunStartedOutputBody([void updates(RunStartedOutputBodyBuilder b)]) =
      _$RunStartedOutputBody;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(RunStartedOutputBodyBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<RunStartedOutputBody> get serializer =>
      _$RunStartedOutputBodySerializer();
}

class _$RunStartedOutputBodySerializer
    implements PrimitiveSerializer<RunStartedOutputBody> {
  @override
  final Iterable<Type> types = const [
    RunStartedOutputBody,
    _$RunStartedOutputBody
  ];

  @override
  final String wireName = r'RunStartedOutputBody';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    RunStartedOutputBody object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'run_id';
    yield serializers.serialize(
      object.runId,
      specifiedType: const FullType(String),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    RunStartedOutputBody object, {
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
    required RunStartedOutputBodyBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'run_id':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.runId = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  RunStartedOutputBody deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = RunStartedOutputBodyBuilder();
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

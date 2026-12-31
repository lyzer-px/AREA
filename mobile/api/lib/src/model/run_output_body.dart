//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:area_api/src/model/run_view.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'run_output_body.g.dart';

/// RunOutputBody
///
/// Properties:
/// * [run]
@BuiltValue()
abstract class RunOutputBody
    implements Built<RunOutputBody, RunOutputBodyBuilder> {
  @BuiltValueField(wireName: r'run')
  RunView get run;

  RunOutputBody._();

  factory RunOutputBody([void updates(RunOutputBodyBuilder b)]) =
      _$RunOutputBody;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(RunOutputBodyBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<RunOutputBody> get serializer =>
      _$RunOutputBodySerializer();
}

class _$RunOutputBodySerializer implements PrimitiveSerializer<RunOutputBody> {
  @override
  final Iterable<Type> types = const [RunOutputBody, _$RunOutputBody];

  @override
  final String wireName = r'RunOutputBody';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    RunOutputBody object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'run';
    yield serializers.serialize(
      object.run,
      specifiedType: const FullType(RunView),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    RunOutputBody object, {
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
    required RunOutputBodyBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'run':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(RunView),
          ) as RunView;
          result.run.replace(valueDes);
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  RunOutputBody deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = RunOutputBodyBuilder();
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

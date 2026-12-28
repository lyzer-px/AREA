//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_collection/built_collection.dart';
import 'package:area_api/src/model/run_summary.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'run_list_output_body.g.dart';

/// RunListOutputBody
///
/// Properties:
/// * [nextPage] - null on the last page
/// * [runs]
@BuiltValue()
abstract class RunListOutputBody
    implements Built<RunListOutputBody, RunListOutputBodyBuilder> {
  /// null on the last page
  @BuiltValueField(wireName: r'next_page')
  int? get nextPage;

  @BuiltValueField(wireName: r'runs')
  BuiltList<RunSummary>? get runs;

  RunListOutputBody._();

  factory RunListOutputBody([void updates(RunListOutputBodyBuilder b)]) =
      _$RunListOutputBody;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(RunListOutputBodyBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<RunListOutputBody> get serializer =>
      _$RunListOutputBodySerializer();
}

class _$RunListOutputBodySerializer
    implements PrimitiveSerializer<RunListOutputBody> {
  @override
  final Iterable<Type> types = const [RunListOutputBody, _$RunListOutputBody];

  @override
  final String wireName = r'RunListOutputBody';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    RunListOutputBody object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'next_page';
    yield object.nextPage == null
        ? null
        : serializers.serialize(
            object.nextPage,
            specifiedType: const FullType.nullable(int),
          );
    yield r'runs';
    yield object.runs == null
        ? null
        : serializers.serialize(
            object.runs,
            specifiedType:
                const FullType.nullable(BuiltList, [FullType(RunSummary)]),
          );
  }

  @override
  Object serialize(
    Serializers serializers,
    RunListOutputBody object, {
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
    required RunListOutputBodyBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'next_page':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(int),
          ) as int?;
          if (valueDes == null) continue;
          result.nextPage = valueDes;
          break;
        case r'runs':
          final valueDes = serializers.deserialize(
            value,
            specifiedType:
                const FullType.nullable(BuiltList, [FullType(RunSummary)]),
          ) as BuiltList<RunSummary>?;
          if (valueDes == null) continue;
          result.runs.replace(valueDes);
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  RunListOutputBody deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = RunListOutputBodyBuilder();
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

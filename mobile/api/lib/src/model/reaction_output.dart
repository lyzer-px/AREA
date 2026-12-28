//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:area_api/src/model/key_output.dart';
import 'package:built_collection/built_collection.dart';
import 'package:area_api/src/model/field_output.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'reaction_output.g.dart';

/// ReactionOutput
///
/// Properties:
/// * [fields]
/// * [publishes]
@BuiltValue()
abstract class ReactionOutput
    implements Built<ReactionOutput, ReactionOutputBuilder> {
  @BuiltValueField(wireName: r'fields')
  BuiltList<FieldOutput>? get fields;

  @BuiltValueField(wireName: r'publishes')
  BuiltList<KeyOutput>? get publishes;

  ReactionOutput._();

  factory ReactionOutput([void updates(ReactionOutputBuilder b)]) =
      _$ReactionOutput;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(ReactionOutputBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<ReactionOutput> get serializer =>
      _$ReactionOutputSerializer();
}

class _$ReactionOutputSerializer
    implements PrimitiveSerializer<ReactionOutput> {
  @override
  final Iterable<Type> types = const [ReactionOutput, _$ReactionOutput];

  @override
  final String wireName = r'ReactionOutput';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    ReactionOutput object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'fields';
    yield object.fields == null
        ? null
        : serializers.serialize(
            object.fields,
            specifiedType:
                const FullType.nullable(BuiltList, [FullType(FieldOutput)]),
          );
    yield r'publishes';
    yield object.publishes == null
        ? null
        : serializers.serialize(
            object.publishes,
            specifiedType:
                const FullType.nullable(BuiltList, [FullType(KeyOutput)]),
          );
  }

  @override
  Object serialize(
    Serializers serializers,
    ReactionOutput object, {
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
    required ReactionOutputBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'fields':
          final valueDes = serializers.deserialize(
            value,
            specifiedType:
                const FullType.nullable(BuiltList, [FullType(FieldOutput)]),
          ) as BuiltList<FieldOutput>?;
          if (valueDes == null) continue;
          result.fields.replace(valueDes);
          break;
        case r'publishes':
          final valueDes = serializers.deserialize(
            value,
            specifiedType:
                const FullType.nullable(BuiltList, [FullType(KeyOutput)]),
          ) as BuiltList<KeyOutput>?;
          if (valueDes == null) continue;
          result.publishes.replace(valueDes);
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  ReactionOutput deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = ReactionOutputBuilder();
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

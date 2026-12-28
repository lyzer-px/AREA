//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:area_api/src/model/key_output.dart';
import 'package:built_collection/built_collection.dart';
import 'package:area_api/src/model/field_output.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'action_output.g.dart';

/// ActionOutput
///
/// Properties:
/// * [detection] - How the server notices the event
/// * [fields]
/// * [publishes]
@BuiltValue()
abstract class ActionOutput
    implements Built<ActionOutput, ActionOutputBuilder> {
  /// How the server notices the event
  @BuiltValueField(wireName: r'detection')
  ActionOutputDetectionEnum get detection;
  // enum detectionEnum {  webhook,  push,  polling,  clock,  };

  @BuiltValueField(wireName: r'fields')
  BuiltList<FieldOutput>? get fields;

  @BuiltValueField(wireName: r'publishes')
  BuiltList<KeyOutput>? get publishes;

  ActionOutput._();

  factory ActionOutput([void updates(ActionOutputBuilder b)]) = _$ActionOutput;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(ActionOutputBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<ActionOutput> get serializer => _$ActionOutputSerializer();
}

class _$ActionOutputSerializer implements PrimitiveSerializer<ActionOutput> {
  @override
  final Iterable<Type> types = const [ActionOutput, _$ActionOutput];

  @override
  final String wireName = r'ActionOutput';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    ActionOutput object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'detection';
    yield serializers.serialize(
      object.detection,
      specifiedType: const FullType(ActionOutputDetectionEnum),
    );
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
    ActionOutput object, {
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
    required ActionOutputBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'detection':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(ActionOutputDetectionEnum),
          ) as ActionOutputDetectionEnum;
          result.detection = valueDes;
          break;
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
  ActionOutput deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = ActionOutputBuilder();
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

/// How the server notices the event
class ActionOutputDetectionEnum extends EnumClass {
  @BuiltValueEnumConst(wireName: r'webhook')
  static const ActionOutputDetectionEnum webhook =
      _$actionOutputDetectionEnum_webhook;
  @BuiltValueEnumConst(wireName: r'push')
  static const ActionOutputDetectionEnum push =
      _$actionOutputDetectionEnum_push;
  @BuiltValueEnumConst(wireName: r'polling')
  static const ActionOutputDetectionEnum polling =
      _$actionOutputDetectionEnum_polling;
  @BuiltValueEnumConst(wireName: r'clock')
  static const ActionOutputDetectionEnum clock =
      _$actionOutputDetectionEnum_clock;

  static Serializer<ActionOutputDetectionEnum> get serializer =>
      _$actionOutputDetectionEnumSerializer;

  const ActionOutputDetectionEnum._(String name) : super(name);

  static BuiltSet<ActionOutputDetectionEnum> get values =>
      _$actionOutputDetectionEnumValues;
  static ActionOutputDetectionEnum valueOf(String name) =>
      _$actionOutputDetectionEnumValueOf(name);
}

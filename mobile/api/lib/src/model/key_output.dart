//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_collection/built_collection.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'key_output.g.dart';

/// KeyOutput
///
/// Properties:
/// * [key]
/// * [type]
@BuiltValue()
abstract class KeyOutput implements Built<KeyOutput, KeyOutputBuilder> {
  @BuiltValueField(wireName: r'key')
  String get key;

  @BuiltValueField(wireName: r'type')
  KeyOutputTypeEnum get type;
  // enum typeEnum {  string,  integer,  list of strings,  };

  KeyOutput._();

  factory KeyOutput([void updates(KeyOutputBuilder b)]) = _$KeyOutput;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(KeyOutputBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<KeyOutput> get serializer => _$KeyOutputSerializer();
}

class _$KeyOutputSerializer implements PrimitiveSerializer<KeyOutput> {
  @override
  final Iterable<Type> types = const [KeyOutput, _$KeyOutput];

  @override
  final String wireName = r'KeyOutput';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    KeyOutput object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'key';
    yield serializers.serialize(
      object.key,
      specifiedType: const FullType(String),
    );
    yield r'type';
    yield serializers.serialize(
      object.type,
      specifiedType: const FullType(KeyOutputTypeEnum),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    KeyOutput object, {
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
    required KeyOutputBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'key':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.key = valueDes;
          break;
        case r'type':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(KeyOutputTypeEnum),
          ) as KeyOutputTypeEnum;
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
  KeyOutput deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = KeyOutputBuilder();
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

class KeyOutputTypeEnum extends EnumClass {
  @BuiltValueEnumConst(wireName: r'string')
  static const KeyOutputTypeEnum string = _$keyOutputTypeEnum_string;
  @BuiltValueEnumConst(wireName: r'integer')
  static const KeyOutputTypeEnum integer = _$keyOutputTypeEnum_integer;
  @BuiltValueEnumConst(wireName: r'list of strings')
  static const KeyOutputTypeEnum listOfStrings =
      _$keyOutputTypeEnum_listOfStrings;

  static Serializer<KeyOutputTypeEnum> get serializer =>
      _$keyOutputTypeEnumSerializer;

  const KeyOutputTypeEnum._(String name) : super(name);

  static BuiltSet<KeyOutputTypeEnum> get values => _$keyOutputTypeEnumValues;
  static KeyOutputTypeEnum valueOf(String name) =>
      _$keyOutputTypeEnumValueOf(name);
}

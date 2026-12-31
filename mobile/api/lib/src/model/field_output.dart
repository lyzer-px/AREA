//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_collection/built_collection.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'field_output.g.dart';

/// FieldOutput
///
/// Properties:
/// * [name]
/// * [options] - The only values allowed, when the field has a fixed list
/// * [required_]
/// * [type]
@BuiltValue()
abstract class FieldOutput implements Built<FieldOutput, FieldOutputBuilder> {
  @BuiltValueField(wireName: r'name')
  String get name;

  /// The only values allowed, when the field has a fixed list
  @BuiltValueField(wireName: r'options')
  BuiltList<String>? get options;

  @BuiltValueField(wireName: r'required')
  bool get required_;

  @BuiltValueField(wireName: r'type')
  FieldOutputTypeEnum get type;
  // enum typeEnum {  string,  integer,  list of strings,  };

  FieldOutput._();

  factory FieldOutput([void updates(FieldOutputBuilder b)]) = _$FieldOutput;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(FieldOutputBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<FieldOutput> get serializer => _$FieldOutputSerializer();
}

class _$FieldOutputSerializer implements PrimitiveSerializer<FieldOutput> {
  @override
  final Iterable<Type> types = const [FieldOutput, _$FieldOutput];

  @override
  final String wireName = r'FieldOutput';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    FieldOutput object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'name';
    yield serializers.serialize(
      object.name,
      specifiedType: const FullType(String),
    );
    if (object.options != null) {
      yield r'options';
      yield serializers.serialize(
        object.options,
        specifiedType: const FullType.nullable(BuiltList, [FullType(String)]),
      );
    }
    yield r'required';
    yield serializers.serialize(
      object.required_,
      specifiedType: const FullType(bool),
    );
    yield r'type';
    yield serializers.serialize(
      object.type,
      specifiedType: const FullType(FieldOutputTypeEnum),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    FieldOutput object, {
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
    required FieldOutputBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'name':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.name = valueDes;
          break;
        case r'options':
          final valueDes = serializers.deserialize(
            value,
            specifiedType:
                const FullType.nullable(BuiltList, [FullType(String)]),
          ) as BuiltList<String>?;
          if (valueDes == null) continue;
          result.options.replace(valueDes);
          break;
        case r'required':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(bool),
          ) as bool;
          result.required_ = valueDes;
          break;
        case r'type':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(FieldOutputTypeEnum),
          ) as FieldOutputTypeEnum;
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
  FieldOutput deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = FieldOutputBuilder();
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

class FieldOutputTypeEnum extends EnumClass {
  @BuiltValueEnumConst(wireName: r'string')
  static const FieldOutputTypeEnum string = _$fieldOutputTypeEnum_string;
  @BuiltValueEnumConst(wireName: r'integer')
  static const FieldOutputTypeEnum integer = _$fieldOutputTypeEnum_integer;
  @BuiltValueEnumConst(wireName: r'list of strings')
  static const FieldOutputTypeEnum listOfStrings =
      _$fieldOutputTypeEnum_listOfStrings;

  static Serializer<FieldOutputTypeEnum> get serializer =>
      _$fieldOutputTypeEnumSerializer;

  const FieldOutputTypeEnum._(String name) : super(name);

  static BuiltSet<FieldOutputTypeEnum> get values =>
      _$fieldOutputTypeEnumValues;
  static FieldOutputTypeEnum valueOf(String name) =>
      _$fieldOutputTypeEnumValueOf(name);
}

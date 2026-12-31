//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'test.g.dart';

/// Test
///
/// Properties:
/// * [compareTo]
/// * [operator_]
/// * [value]
@BuiltValue()
abstract class Test implements Built<Test, TestBuilder> {
  @BuiltValueField(wireName: r'compare_to')
  String? get compareTo;

  @BuiltValueField(wireName: r'operator')
  String get operator_;

  @BuiltValueField(wireName: r'value')
  String get value;

  Test._();

  factory Test([void updates(TestBuilder b)]) = _$Test;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(TestBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<Test> get serializer => _$TestSerializer();
}

class _$TestSerializer implements PrimitiveSerializer<Test> {
  @override
  final Iterable<Type> types = const [Test, _$Test];

  @override
  final String wireName = r'Test';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    Test object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    if (object.compareTo != null) {
      yield r'compare_to';
      yield serializers.serialize(
        object.compareTo,
        specifiedType: const FullType(String),
      );
    }
    yield r'operator';
    yield serializers.serialize(
      object.operator_,
      specifiedType: const FullType(String),
    );
    yield r'value';
    yield serializers.serialize(
      object.value,
      specifiedType: const FullType(String),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    Test object, {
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
    required TestBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'compare_to':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(String),
          ) as String?;
          if (valueDes == null) continue;
          result.compareTo = valueDes;
          break;
        case r'operator':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.operator_ = valueDes;
          break;
        case r'value':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.value = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  Test deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = TestBuilder();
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

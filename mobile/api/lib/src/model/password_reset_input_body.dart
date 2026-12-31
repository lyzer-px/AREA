//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'password_reset_input_body.g.dart';

/// PasswordResetInputBody
///
/// Properties:
/// * [email] - The email of the account
@BuiltValue()
abstract class PasswordResetInputBody
    implements Built<PasswordResetInputBody, PasswordResetInputBodyBuilder> {
  /// The email of the account
  @BuiltValueField(wireName: r'email')
  String get email;

  PasswordResetInputBody._();

  factory PasswordResetInputBody(
          [void updates(PasswordResetInputBodyBuilder b)]) =
      _$PasswordResetInputBody;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(PasswordResetInputBodyBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<PasswordResetInputBody> get serializer =>
      _$PasswordResetInputBodySerializer();
}

class _$PasswordResetInputBodySerializer
    implements PrimitiveSerializer<PasswordResetInputBody> {
  @override
  final Iterable<Type> types = const [
    PasswordResetInputBody,
    _$PasswordResetInputBody
  ];

  @override
  final String wireName = r'PasswordResetInputBody';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    PasswordResetInputBody object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'email';
    yield serializers.serialize(
      object.email,
      specifiedType: const FullType(String),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    PasswordResetInputBody object, {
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
    required PasswordResetInputBodyBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'email':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.email = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  PasswordResetInputBody deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = PasswordResetInputBodyBuilder();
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

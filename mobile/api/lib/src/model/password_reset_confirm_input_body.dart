//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'password_reset_confirm_input_body.g.dart';

/// PasswordResetConfirmInputBody
///
/// Properties:
/// * [newPassword] - 12 to 128 characters. Neither the username nor the email inside, and not a common password
/// * [token] - The token of the link in the reset email
@BuiltValue()
abstract class PasswordResetConfirmInputBody
    implements
        Built<PasswordResetConfirmInputBody,
            PasswordResetConfirmInputBodyBuilder> {
  /// 12 to 128 characters. Neither the username nor the email inside, and not a common password
  @BuiltValueField(wireName: r'new_password')
  String get newPassword;

  /// The token of the link in the reset email
  @BuiltValueField(wireName: r'token')
  String get token;

  PasswordResetConfirmInputBody._();

  factory PasswordResetConfirmInputBody(
          [void updates(PasswordResetConfirmInputBodyBuilder b)]) =
      _$PasswordResetConfirmInputBody;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(PasswordResetConfirmInputBodyBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<PasswordResetConfirmInputBody> get serializer =>
      _$PasswordResetConfirmInputBodySerializer();
}

class _$PasswordResetConfirmInputBodySerializer
    implements PrimitiveSerializer<PasswordResetConfirmInputBody> {
  @override
  final Iterable<Type> types = const [
    PasswordResetConfirmInputBody,
    _$PasswordResetConfirmInputBody
  ];

  @override
  final String wireName = r'PasswordResetConfirmInputBody';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    PasswordResetConfirmInputBody object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'new_password';
    yield serializers.serialize(
      object.newPassword,
      specifiedType: const FullType(String),
    );
    yield r'token';
    yield serializers.serialize(
      object.token,
      specifiedType: const FullType(String),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    PasswordResetConfirmInputBody object, {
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
    required PasswordResetConfirmInputBodyBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'new_password':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.newPassword = valueDes;
          break;
        case r'token':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.token = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  PasswordResetConfirmInputBody deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = PasswordResetConfirmInputBodyBuilder();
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

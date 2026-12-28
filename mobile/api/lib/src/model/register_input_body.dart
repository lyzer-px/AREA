//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'register_input_body.g.dart';

/// RegisterInputBody
///
/// Properties:
/// * [email] - A plain address, with no display name. At most 254 characters
/// * [password] - 12 to 128 characters. Neither the username nor the email inside, and not a common password
/// * [username] - 3 to 30 characters: letters, digits, _, . and -. Unique without regard to case
@BuiltValue()
abstract class RegisterInputBody
    implements Built<RegisterInputBody, RegisterInputBodyBuilder> {
  /// A plain address, with no display name. At most 254 characters
  @BuiltValueField(wireName: r'email')
  String get email;

  /// 12 to 128 characters. Neither the username nor the email inside, and not a common password
  @BuiltValueField(wireName: r'password')
  String get password;

  /// 3 to 30 characters: letters, digits, _, . and -. Unique without regard to case
  @BuiltValueField(wireName: r'username')
  String get username;

  RegisterInputBody._();

  factory RegisterInputBody([void updates(RegisterInputBodyBuilder b)]) =
      _$RegisterInputBody;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(RegisterInputBodyBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<RegisterInputBody> get serializer =>
      _$RegisterInputBodySerializer();
}

class _$RegisterInputBodySerializer
    implements PrimitiveSerializer<RegisterInputBody> {
  @override
  final Iterable<Type> types = const [RegisterInputBody, _$RegisterInputBody];

  @override
  final String wireName = r'RegisterInputBody';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    RegisterInputBody object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'email';
    yield serializers.serialize(
      object.email,
      specifiedType: const FullType(String),
    );
    yield r'password';
    yield serializers.serialize(
      object.password,
      specifiedType: const FullType(String),
    );
    yield r'username';
    yield serializers.serialize(
      object.username,
      specifiedType: const FullType(String),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    RegisterInputBody object, {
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
    required RegisterInputBodyBuilder result,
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
        case r'password':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.password = valueDes;
          break;
        case r'username':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.username = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  RegisterInputBody deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = RegisterInputBodyBuilder();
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

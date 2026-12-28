//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_collection/built_collection.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'sign_in_input_body.g.dart';

/// SignInInputBody
///
/// Properties:
/// * [client] - web: the token comes back in the area_session cookie only. mobile: in the body, to send as a bearer token
/// * [password]
/// * [username] - The username or the email of the account, without regard to case
@BuiltValue()
abstract class SignInInputBody
    implements Built<SignInInputBody, SignInInputBodyBuilder> {
  /// web: the token comes back in the area_session cookie only. mobile: in the body, to send as a bearer token
  @BuiltValueField(wireName: r'client')
  SignInInputBodyClientEnum? get client;
  // enum clientEnum {  web,  mobile,  };

  @BuiltValueField(wireName: r'password')
  String get password;

  /// The username or the email of the account, without regard to case
  @BuiltValueField(wireName: r'username')
  String get username;

  SignInInputBody._();

  factory SignInInputBody([void updates(SignInInputBodyBuilder b)]) =
      _$SignInInputBody;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(SignInInputBodyBuilder b) =>
      b..client = SignInInputBodyClientEnum.valueOf('web');

  @BuiltValueSerializer(custom: true)
  static Serializer<SignInInputBody> get serializer =>
      _$SignInInputBodySerializer();
}

class _$SignInInputBodySerializer
    implements PrimitiveSerializer<SignInInputBody> {
  @override
  final Iterable<Type> types = const [SignInInputBody, _$SignInInputBody];

  @override
  final String wireName = r'SignInInputBody';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    SignInInputBody object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    if (object.client != null) {
      yield r'client';
      yield serializers.serialize(
        object.client,
        specifiedType: const FullType(SignInInputBodyClientEnum),
      );
    }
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
    SignInInputBody object, {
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
    required SignInInputBodyBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'client':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(SignInInputBodyClientEnum),
          ) as SignInInputBodyClientEnum?;
          if (valueDes == null) continue;
          result.client = valueDes;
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
  SignInInputBody deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = SignInInputBodyBuilder();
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

/// web: the token comes back in the area_session cookie only. mobile: in the body, to send as a bearer token
class SignInInputBodyClientEnum extends EnumClass {
  @BuiltValueEnumConst(wireName: r'web')
  static const SignInInputBodyClientEnum web = _$signInInputBodyClientEnum_web;
  @BuiltValueEnumConst(wireName: r'mobile')
  static const SignInInputBodyClientEnum mobile =
      _$signInInputBodyClientEnum_mobile;

  static Serializer<SignInInputBodyClientEnum> get serializer =>
      _$signInInputBodyClientEnumSerializer;

  const SignInInputBodyClientEnum._(String name) : super(name);

  static BuiltSet<SignInInputBodyClientEnum> get values =>
      _$signInInputBodyClientEnumValues;
  static SignInInputBodyClientEnum valueOf(String name) =>
      _$signInInputBodyClientEnumValueOf(name);
}

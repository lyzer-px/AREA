//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:area_api/src/model/user_output.dart';
import 'package:area_api/src/model/session_output.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'sign_in_output_body.g.dart';

/// SignInOutputBody
///
/// Properties:
/// * [session] - mobile only
/// * [user]
@BuiltValue()
abstract class SignInOutputBody
    implements Built<SignInOutputBody, SignInOutputBodyBuilder> {
  /// mobile only
  @BuiltValueField(wireName: r'session')
  SessionOutput? get session;

  @BuiltValueField(wireName: r'user')
  UserOutput get user;

  SignInOutputBody._();

  factory SignInOutputBody([void updates(SignInOutputBodyBuilder b)]) =
      _$SignInOutputBody;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(SignInOutputBodyBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<SignInOutputBody> get serializer =>
      _$SignInOutputBodySerializer();
}

class _$SignInOutputBodySerializer
    implements PrimitiveSerializer<SignInOutputBody> {
  @override
  final Iterable<Type> types = const [SignInOutputBody, _$SignInOutputBody];

  @override
  final String wireName = r'SignInOutputBody';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    SignInOutputBody object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    if (object.session != null) {
      yield r'session';
      yield serializers.serialize(
        object.session,
        specifiedType: const FullType(SessionOutput),
      );
    }
    yield r'user';
    yield serializers.serialize(
      object.user,
      specifiedType: const FullType(UserOutput),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    SignInOutputBody object, {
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
    required SignInOutputBodyBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'session':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(SessionOutput),
          ) as SessionOutput?;
          if (valueDes == null) continue;
          result.session.replace(valueDes);
          break;
        case r'user':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(UserOutput),
          ) as UserOutput;
          result.user.replace(valueDes);
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  SignInOutputBody deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = SignInOutputBodyBuilder();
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

//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'session_output.g.dart';

/// SessionOutput
///
/// Properties:
/// * [expiresAt] - 7 days after sign-in, never extended
/// * [token] - Send it as Authorization: Bearer <token>
@BuiltValue()
abstract class SessionOutput
    implements Built<SessionOutput, SessionOutputBuilder> {
  /// 7 days after sign-in, never extended
  @BuiltValueField(wireName: r'expires_at')
  DateTime get expiresAt;

  /// Send it as Authorization: Bearer <token>
  @BuiltValueField(wireName: r'token')
  String get token;

  SessionOutput._();

  factory SessionOutput([void updates(SessionOutputBuilder b)]) =
      _$SessionOutput;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(SessionOutputBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<SessionOutput> get serializer =>
      _$SessionOutputSerializer();
}

class _$SessionOutputSerializer implements PrimitiveSerializer<SessionOutput> {
  @override
  final Iterable<Type> types = const [SessionOutput, _$SessionOutput];

  @override
  final String wireName = r'SessionOutput';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    SessionOutput object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'expires_at';
    yield serializers.serialize(
      object.expiresAt,
      specifiedType: const FullType(DateTime),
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
    SessionOutput object, {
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
    required SessionOutputBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'expires_at':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(DateTime),
          ) as DateTime;
          result.expiresAt = valueDes;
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
  SessionOutput deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = SessionOutputBuilder();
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

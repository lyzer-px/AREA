//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'confirm_input_body.g.dart';

/// ConfirmInputBody
///
/// Properties:
/// * [token] - The token of the link in the confirmation email
@BuiltValue()
abstract class ConfirmInputBody
    implements Built<ConfirmInputBody, ConfirmInputBodyBuilder> {
  /// The token of the link in the confirmation email
  @BuiltValueField(wireName: r'token')
  String get token;

  ConfirmInputBody._();

  factory ConfirmInputBody([void updates(ConfirmInputBodyBuilder b)]) =
      _$ConfirmInputBody;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(ConfirmInputBodyBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<ConfirmInputBody> get serializer =>
      _$ConfirmInputBodySerializer();
}

class _$ConfirmInputBodySerializer
    implements PrimitiveSerializer<ConfirmInputBody> {
  @override
  final Iterable<Type> types = const [ConfirmInputBody, _$ConfirmInputBody];

  @override
  final String wireName = r'ConfirmInputBody';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    ConfirmInputBody object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'token';
    yield serializers.serialize(
      object.token,
      specifiedType: const FullType(String),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    ConfirmInputBody object, {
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
    required ConfirmInputBodyBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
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
  ConfirmInputBody deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = ConfirmInputBodyBuilder();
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

//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_collection/built_collection.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'reset_email_sent_output_body.g.dart';

/// ResetEmailSentOutputBody
///
/// Properties:
/// * [status] - Always reset_email_sent: the answer does not tell whether the email has an account
@BuiltValue()
abstract class ResetEmailSentOutputBody
    implements
        Built<ResetEmailSentOutputBody, ResetEmailSentOutputBodyBuilder> {
  /// Always reset_email_sent: the answer does not tell whether the email has an account
  @BuiltValueField(wireName: r'status')
  ResetEmailSentOutputBodyStatusEnum get status;
  // enum statusEnum {  reset_email_sent,  };

  ResetEmailSentOutputBody._();

  factory ResetEmailSentOutputBody(
          [void updates(ResetEmailSentOutputBodyBuilder b)]) =
      _$ResetEmailSentOutputBody;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(ResetEmailSentOutputBodyBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<ResetEmailSentOutputBody> get serializer =>
      _$ResetEmailSentOutputBodySerializer();
}

class _$ResetEmailSentOutputBodySerializer
    implements PrimitiveSerializer<ResetEmailSentOutputBody> {
  @override
  final Iterable<Type> types = const [
    ResetEmailSentOutputBody,
    _$ResetEmailSentOutputBody
  ];

  @override
  final String wireName = r'ResetEmailSentOutputBody';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    ResetEmailSentOutputBody object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'status';
    yield serializers.serialize(
      object.status,
      specifiedType: const FullType(ResetEmailSentOutputBodyStatusEnum),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    ResetEmailSentOutputBody object, {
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
    required ResetEmailSentOutputBodyBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'status':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(ResetEmailSentOutputBodyStatusEnum),
          ) as ResetEmailSentOutputBodyStatusEnum;
          result.status = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  ResetEmailSentOutputBody deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = ResetEmailSentOutputBodyBuilder();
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

/// Always reset_email_sent: the answer does not tell whether the email has an account
class ResetEmailSentOutputBodyStatusEnum extends EnumClass {
  @BuiltValueEnumConst(wireName: r'reset_email_sent')
  static const ResetEmailSentOutputBodyStatusEnum resetEmailSent =
      _$resetEmailSentOutputBodyStatusEnum_resetEmailSent;

  static Serializer<ResetEmailSentOutputBodyStatusEnum> get serializer =>
      _$resetEmailSentOutputBodyStatusEnumSerializer;

  const ResetEmailSentOutputBodyStatusEnum._(String name) : super(name);

  static BuiltSet<ResetEmailSentOutputBodyStatusEnum> get values =>
      _$resetEmailSentOutputBodyStatusEnumValues;
  static ResetEmailSentOutputBodyStatusEnum valueOf(String name) =>
      _$resetEmailSentOutputBodyStatusEnumValueOf(name);
}

//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_collection/built_collection.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'confirmation_sent_output_body.g.dart';

/// ConfirmationSentOutputBody
///
/// Properties:
/// * [status] - Always confirmation_sent: the answer does not tell whether the email has an account
@BuiltValue()
abstract class ConfirmationSentOutputBody
    implements
        Built<ConfirmationSentOutputBody, ConfirmationSentOutputBodyBuilder> {
  /// Always confirmation_sent: the answer does not tell whether the email has an account
  @BuiltValueField(wireName: r'status')
  ConfirmationSentOutputBodyStatusEnum get status;
  // enum statusEnum {  confirmation_sent,  };

  ConfirmationSentOutputBody._();

  factory ConfirmationSentOutputBody(
          [void updates(ConfirmationSentOutputBodyBuilder b)]) =
      _$ConfirmationSentOutputBody;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(ConfirmationSentOutputBodyBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<ConfirmationSentOutputBody> get serializer =>
      _$ConfirmationSentOutputBodySerializer();
}

class _$ConfirmationSentOutputBodySerializer
    implements PrimitiveSerializer<ConfirmationSentOutputBody> {
  @override
  final Iterable<Type> types = const [
    ConfirmationSentOutputBody,
    _$ConfirmationSentOutputBody
  ];

  @override
  final String wireName = r'ConfirmationSentOutputBody';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    ConfirmationSentOutputBody object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'status';
    yield serializers.serialize(
      object.status,
      specifiedType: const FullType(ConfirmationSentOutputBodyStatusEnum),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    ConfirmationSentOutputBody object, {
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
    required ConfirmationSentOutputBodyBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'status':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(ConfirmationSentOutputBodyStatusEnum),
          ) as ConfirmationSentOutputBodyStatusEnum;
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
  ConfirmationSentOutputBody deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = ConfirmationSentOutputBodyBuilder();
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

/// Always confirmation_sent: the answer does not tell whether the email has an account
class ConfirmationSentOutputBodyStatusEnum extends EnumClass {
  @BuiltValueEnumConst(wireName: r'confirmation_sent')
  static const ConfirmationSentOutputBodyStatusEnum confirmationSent =
      _$confirmationSentOutputBodyStatusEnum_confirmationSent;

  static Serializer<ConfirmationSentOutputBodyStatusEnum> get serializer =>
      _$confirmationSentOutputBodyStatusEnumSerializer;

  const ConfirmationSentOutputBodyStatusEnum._(String name) : super(name);

  static BuiltSet<ConfirmationSentOutputBodyStatusEnum> get values =>
      _$confirmationSentOutputBodyStatusEnumValues;
  static ConfirmationSentOutputBodyStatusEnum valueOf(String name) =>
      _$confirmationSentOutputBodyStatusEnumValueOf(name);
}

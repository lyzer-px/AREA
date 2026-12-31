//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_collection/built_collection.dart';
import 'package:area_api/src/model/disabled_workflow.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'disconnect_output_body.g.dart';

/// DisconnectOutputBody
///
/// Properties:
/// * [disabledWorkflows] - The workflows using the service, now disabled
/// * [disconnected] - Always true: the subscription and its tokens are deleted
/// * [revokeFailed] - True when the service did not end AREA's access: remove AREA in the service's settings
/// * [service]
@BuiltValue()
abstract class DisconnectOutputBody
    implements Built<DisconnectOutputBody, DisconnectOutputBodyBuilder> {
  /// The workflows using the service, now disabled
  @BuiltValueField(wireName: r'disabled_workflows')
  BuiltList<DisabledWorkflow>? get disabledWorkflows;

  /// Always true: the subscription and its tokens are deleted
  @BuiltValueField(wireName: r'disconnected')
  bool get disconnected;

  /// True when the service did not end AREA's access: remove AREA in the service's settings
  @BuiltValueField(wireName: r'revoke_failed')
  bool get revokeFailed;

  @BuiltValueField(wireName: r'service')
  String get service;

  DisconnectOutputBody._();

  factory DisconnectOutputBody([void updates(DisconnectOutputBodyBuilder b)]) =
      _$DisconnectOutputBody;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(DisconnectOutputBodyBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<DisconnectOutputBody> get serializer =>
      _$DisconnectOutputBodySerializer();
}

class _$DisconnectOutputBodySerializer
    implements PrimitiveSerializer<DisconnectOutputBody> {
  @override
  final Iterable<Type> types = const [
    DisconnectOutputBody,
    _$DisconnectOutputBody
  ];

  @override
  final String wireName = r'DisconnectOutputBody';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    DisconnectOutputBody object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'disabled_workflows';
    yield object.disabledWorkflows == null
        ? null
        : serializers.serialize(
            object.disabledWorkflows,
            specifiedType: const FullType.nullable(
                BuiltList, [FullType(DisabledWorkflow)]),
          );
    yield r'disconnected';
    yield serializers.serialize(
      object.disconnected,
      specifiedType: const FullType(bool),
    );
    yield r'revoke_failed';
    yield serializers.serialize(
      object.revokeFailed,
      specifiedType: const FullType(bool),
    );
    yield r'service';
    yield serializers.serialize(
      object.service,
      specifiedType: const FullType(String),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    DisconnectOutputBody object, {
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
    required DisconnectOutputBodyBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'disabled_workflows':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(
                BuiltList, [FullType(DisabledWorkflow)]),
          ) as BuiltList<DisabledWorkflow>?;
          if (valueDes == null) continue;
          result.disabledWorkflows.replace(valueDes);
          break;
        case r'disconnected':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(bool),
          ) as bool;
          result.disconnected = valueDes;
          break;
        case r'revoke_failed':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(bool),
          ) as bool;
          result.revokeFailed = valueDes;
          break;
        case r'service':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.service = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  DisconnectOutputBody deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = DisconnectOutputBodyBuilder();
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

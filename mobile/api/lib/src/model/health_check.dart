//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_collection/built_collection.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'health_check.g.dart';

/// HealthCheck
///
/// Properties:
/// * [error] - Why the check is down, never a secret or a connection string
/// * [latencyMs] - How long the check took, when up
/// * [status]
@BuiltValue()
abstract class HealthCheck implements Built<HealthCheck, HealthCheckBuilder> {
  /// Why the check is down, never a secret or a connection string
  @BuiltValueField(wireName: r'error')
  String? get error;

  /// How long the check took, when up
  @BuiltValueField(wireName: r'latency_ms')
  int? get latencyMs;

  @BuiltValueField(wireName: r'status')
  HealthCheckStatusEnum get status;
  // enum statusEnum {  up,  down,  };

  HealthCheck._();

  factory HealthCheck([void updates(HealthCheckBuilder b)]) = _$HealthCheck;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(HealthCheckBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<HealthCheck> get serializer => _$HealthCheckSerializer();
}

class _$HealthCheckSerializer implements PrimitiveSerializer<HealthCheck> {
  @override
  final Iterable<Type> types = const [HealthCheck, _$HealthCheck];

  @override
  final String wireName = r'HealthCheck';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    HealthCheck object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    if (object.error != null) {
      yield r'error';
      yield serializers.serialize(
        object.error,
        specifiedType: const FullType(String),
      );
    }
    if (object.latencyMs != null) {
      yield r'latency_ms';
      yield serializers.serialize(
        object.latencyMs,
        specifiedType: const FullType(int),
      );
    }
    yield r'status';
    yield serializers.serialize(
      object.status,
      specifiedType: const FullType(HealthCheckStatusEnum),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    HealthCheck object, {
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
    required HealthCheckBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'error':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(String),
          ) as String?;
          if (valueDes == null) continue;
          result.error = valueDes;
          break;
        case r'latency_ms':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(int),
          ) as int?;
          if (valueDes == null) continue;
          result.latencyMs = valueDes;
          break;
        case r'status':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(HealthCheckStatusEnum),
          ) as HealthCheckStatusEnum;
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
  HealthCheck deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = HealthCheckBuilder();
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

class HealthCheckStatusEnum extends EnumClass {
  @BuiltValueEnumConst(wireName: r'up')
  static const HealthCheckStatusEnum up = _$healthCheckStatusEnum_up;
  @BuiltValueEnumConst(wireName: r'down')
  static const HealthCheckStatusEnum down = _$healthCheckStatusEnum_down;

  static Serializer<HealthCheckStatusEnum> get serializer =>
      _$healthCheckStatusEnumSerializer;

  const HealthCheckStatusEnum._(String name) : super(name);

  static BuiltSet<HealthCheckStatusEnum> get values =>
      _$healthCheckStatusEnumValues;
  static HealthCheckStatusEnum valueOf(String name) =>
      _$healthCheckStatusEnumValueOf(name);
}

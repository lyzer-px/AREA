//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:area_api/src/model/health_check.dart';
import 'package:built_collection/built_collection.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'health_output_body.g.dart';

/// HealthOutputBody
///
/// Properties:
/// * [checks] - One entry per dependency
/// * [status] - down when the database is down, degraded when something else is
/// * [version] - The release, from the build
@BuiltValue()
abstract class HealthOutputBody
    implements Built<HealthOutputBody, HealthOutputBodyBuilder> {
  /// One entry per dependency
  @BuiltValueField(wireName: r'checks')
  BuiltMap<String, HealthCheck> get checks;

  /// down when the database is down, degraded when something else is
  @BuiltValueField(wireName: r'status')
  HealthOutputBodyStatusEnum get status;
  // enum statusEnum {  up,  degraded,  down,  };

  /// The release, from the build
  @BuiltValueField(wireName: r'version')
  String get version;

  HealthOutputBody._();

  factory HealthOutputBody([void updates(HealthOutputBodyBuilder b)]) =
      _$HealthOutputBody;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(HealthOutputBodyBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<HealthOutputBody> get serializer =>
      _$HealthOutputBodySerializer();
}

class _$HealthOutputBodySerializer
    implements PrimitiveSerializer<HealthOutputBody> {
  @override
  final Iterable<Type> types = const [HealthOutputBody, _$HealthOutputBody];

  @override
  final String wireName = r'HealthOutputBody';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    HealthOutputBody object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'checks';
    yield serializers.serialize(
      object.checks,
      specifiedType:
          const FullType(BuiltMap, [FullType(String), FullType(HealthCheck)]),
    );
    yield r'status';
    yield serializers.serialize(
      object.status,
      specifiedType: const FullType(HealthOutputBodyStatusEnum),
    );
    yield r'version';
    yield serializers.serialize(
      object.version,
      specifiedType: const FullType(String),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    HealthOutputBody object, {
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
    required HealthOutputBodyBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'checks':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(
                BuiltMap, [FullType(String), FullType(HealthCheck)]),
          ) as BuiltMap<String, HealthCheck>;
          result.checks.replace(valueDes);
          break;
        case r'status':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(HealthOutputBodyStatusEnum),
          ) as HealthOutputBodyStatusEnum;
          result.status = valueDes;
          break;
        case r'version':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.version = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  HealthOutputBody deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = HealthOutputBodyBuilder();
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

/// down when the database is down, degraded when something else is
class HealthOutputBodyStatusEnum extends EnumClass {
  @BuiltValueEnumConst(wireName: r'up')
  static const HealthOutputBodyStatusEnum up = _$healthOutputBodyStatusEnum_up;
  @BuiltValueEnumConst(wireName: r'degraded')
  static const HealthOutputBodyStatusEnum degraded =
      _$healthOutputBodyStatusEnum_degraded;
  @BuiltValueEnumConst(wireName: r'down')
  static const HealthOutputBodyStatusEnum down =
      _$healthOutputBodyStatusEnum_down;

  static Serializer<HealthOutputBodyStatusEnum> get serializer =>
      _$healthOutputBodyStatusEnumSerializer;

  const HealthOutputBodyStatusEnum._(String name) : super(name);

  static BuiltSet<HealthOutputBodyStatusEnum> get values =>
      _$healthOutputBodyStatusEnumValues;
  static HealthOutputBodyStatusEnum valueOf(String name) =>
      _$healthOutputBodyStatusEnumValueOf(name);
}

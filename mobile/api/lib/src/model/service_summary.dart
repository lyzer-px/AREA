//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_collection/built_collection.dart';
import 'package:area_api/src/model/operation_summary.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'service_summary.g.dart';

/// ServiceSummary
///
/// Properties:
/// * [accountName] - The account at the service, when connected
/// * [actions]
/// * [connection] - none: not connected. revoked: the service ended AREA's access; reconnect to resume the workflows
/// * [description]
/// * [enabled] - False when an admin disabled the service, or when its OAuth client is not set on the server. A disabled service cannot be connected and its workflows do not run
/// * [id] - Fixed: workflows store it
/// * [name]
/// * [reactions]
@BuiltValue()
abstract class ServiceSummary
    implements Built<ServiceSummary, ServiceSummaryBuilder> {
  /// The account at the service, when connected
  @BuiltValueField(wireName: r'account_name')
  String? get accountName;

  @BuiltValueField(wireName: r'actions')
  BuiltList<OperationSummary>? get actions;

  /// none: not connected. revoked: the service ended AREA's access; reconnect to resume the workflows
  @BuiltValueField(wireName: r'connection')
  ServiceSummaryConnectionEnum get connection;
  // enum connectionEnum {  none,  active,  revoked,  };

  @BuiltValueField(wireName: r'description')
  String get description;

  /// False when an admin disabled the service, or when its OAuth client is not set on the server. A disabled service cannot be connected and its workflows do not run
  @BuiltValueField(wireName: r'enabled')
  bool get enabled;

  /// Fixed: workflows store it
  @BuiltValueField(wireName: r'id')
  String get id;

  @BuiltValueField(wireName: r'name')
  String get name;

  @BuiltValueField(wireName: r'reactions')
  BuiltList<OperationSummary>? get reactions;

  ServiceSummary._();

  factory ServiceSummary([void updates(ServiceSummaryBuilder b)]) =
      _$ServiceSummary;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(ServiceSummaryBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<ServiceSummary> get serializer =>
      _$ServiceSummarySerializer();
}

class _$ServiceSummarySerializer
    implements PrimitiveSerializer<ServiceSummary> {
  @override
  final Iterable<Type> types = const [ServiceSummary, _$ServiceSummary];

  @override
  final String wireName = r'ServiceSummary';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    ServiceSummary object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    if (object.accountName != null) {
      yield r'account_name';
      yield serializers.serialize(
        object.accountName,
        specifiedType: const FullType(String),
      );
    }
    yield r'actions';
    yield object.actions == null
        ? null
        : serializers.serialize(
            object.actions,
            specifiedType: const FullType.nullable(
                BuiltList, [FullType(OperationSummary)]),
          );
    yield r'connection';
    yield serializers.serialize(
      object.connection,
      specifiedType: const FullType(ServiceSummaryConnectionEnum),
    );
    yield r'description';
    yield serializers.serialize(
      object.description,
      specifiedType: const FullType(String),
    );
    yield r'enabled';
    yield serializers.serialize(
      object.enabled,
      specifiedType: const FullType(bool),
    );
    yield r'id';
    yield serializers.serialize(
      object.id,
      specifiedType: const FullType(String),
    );
    yield r'name';
    yield serializers.serialize(
      object.name,
      specifiedType: const FullType(String),
    );
    yield r'reactions';
    yield object.reactions == null
        ? null
        : serializers.serialize(
            object.reactions,
            specifiedType: const FullType.nullable(
                BuiltList, [FullType(OperationSummary)]),
          );
  }

  @override
  Object serialize(
    Serializers serializers,
    ServiceSummary object, {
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
    required ServiceSummaryBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'account_name':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(String),
          ) as String?;
          if (valueDes == null) continue;
          result.accountName = valueDes;
          break;
        case r'actions':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(
                BuiltList, [FullType(OperationSummary)]),
          ) as BuiltList<OperationSummary>?;
          if (valueDes == null) continue;
          result.actions.replace(valueDes);
          break;
        case r'connection':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(ServiceSummaryConnectionEnum),
          ) as ServiceSummaryConnectionEnum;
          result.connection = valueDes;
          break;
        case r'description':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.description = valueDes;
          break;
        case r'enabled':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(bool),
          ) as bool;
          result.enabled = valueDes;
          break;
        case r'id':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.id = valueDes;
          break;
        case r'name':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.name = valueDes;
          break;
        case r'reactions':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(
                BuiltList, [FullType(OperationSummary)]),
          ) as BuiltList<OperationSummary>?;
          if (valueDes == null) continue;
          result.reactions.replace(valueDes);
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  ServiceSummary deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = ServiceSummaryBuilder();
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

/// none: not connected. revoked: the service ended AREA's access; reconnect to resume the workflows
class ServiceSummaryConnectionEnum extends EnumClass {
  @BuiltValueEnumConst(wireName: r'none')
  static const ServiceSummaryConnectionEnum none =
      _$serviceSummaryConnectionEnum_none;
  @BuiltValueEnumConst(wireName: r'active')
  static const ServiceSummaryConnectionEnum active =
      _$serviceSummaryConnectionEnum_active;
  @BuiltValueEnumConst(wireName: r'revoked')
  static const ServiceSummaryConnectionEnum revoked =
      _$serviceSummaryConnectionEnum_revoked;

  static Serializer<ServiceSummaryConnectionEnum> get serializer =>
      _$serviceSummaryConnectionEnumSerializer;

  const ServiceSummaryConnectionEnum._(String name) : super(name);

  static BuiltSet<ServiceSummaryConnectionEnum> get values =>
      _$serviceSummaryConnectionEnumValues;
  static ServiceSummaryConnectionEnum valueOf(String name) =>
      _$serviceSummaryConnectionEnumValueOf(name);
}

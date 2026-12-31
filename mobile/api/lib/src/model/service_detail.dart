//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:area_api/src/model/reaction_output.dart';
import 'package:built_collection/built_collection.dart';
import 'package:area_api/src/model/action_output.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'service_detail.g.dart';

/// ServiceDetail
///
/// Properties:
/// * [accountName] - The account at the service, when connected
/// * [actions]
/// * [connection] - none: not connected. revoked: the service ended AREA's access; reconnect to resume the workflows
/// * [description]
/// * [enabled]
/// * [id]
/// * [name]
/// * [reactions]
@BuiltValue()
abstract class ServiceDetail
    implements Built<ServiceDetail, ServiceDetailBuilder> {
  /// The account at the service, when connected
  @BuiltValueField(wireName: r'account_name')
  String? get accountName;

  @BuiltValueField(wireName: r'actions')
  BuiltList<ActionOutput>? get actions;

  /// none: not connected. revoked: the service ended AREA's access; reconnect to resume the workflows
  @BuiltValueField(wireName: r'connection')
  ServiceDetailConnectionEnum get connection;
  // enum connectionEnum {  none,  active,  revoked,  };

  @BuiltValueField(wireName: r'description')
  String get description;

  @BuiltValueField(wireName: r'enabled')
  bool get enabled;

  @BuiltValueField(wireName: r'id')
  String get id;

  @BuiltValueField(wireName: r'name')
  String get name;

  @BuiltValueField(wireName: r'reactions')
  BuiltList<ReactionOutput>? get reactions;

  ServiceDetail._();

  factory ServiceDetail([void updates(ServiceDetailBuilder b)]) =
      _$ServiceDetail;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(ServiceDetailBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<ServiceDetail> get serializer =>
      _$ServiceDetailSerializer();
}

class _$ServiceDetailSerializer implements PrimitiveSerializer<ServiceDetail> {
  @override
  final Iterable<Type> types = const [ServiceDetail, _$ServiceDetail];

  @override
  final String wireName = r'ServiceDetail';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    ServiceDetail object, {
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
            specifiedType:
                const FullType.nullable(BuiltList, [FullType(ActionOutput)]),
          );
    yield r'connection';
    yield serializers.serialize(
      object.connection,
      specifiedType: const FullType(ServiceDetailConnectionEnum),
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
            specifiedType:
                const FullType.nullable(BuiltList, [FullType(ReactionOutput)]),
          );
  }

  @override
  Object serialize(
    Serializers serializers,
    ServiceDetail object, {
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
    required ServiceDetailBuilder result,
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
            specifiedType:
                const FullType.nullable(BuiltList, [FullType(ActionOutput)]),
          ) as BuiltList<ActionOutput>?;
          if (valueDes == null) continue;
          result.actions.replace(valueDes);
          break;
        case r'connection':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(ServiceDetailConnectionEnum),
          ) as ServiceDetailConnectionEnum;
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
            specifiedType:
                const FullType.nullable(BuiltList, [FullType(ReactionOutput)]),
          ) as BuiltList<ReactionOutput>?;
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
  ServiceDetail deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = ServiceDetailBuilder();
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
class ServiceDetailConnectionEnum extends EnumClass {
  @BuiltValueEnumConst(wireName: r'none')
  static const ServiceDetailConnectionEnum none =
      _$serviceDetailConnectionEnum_none;
  @BuiltValueEnumConst(wireName: r'active')
  static const ServiceDetailConnectionEnum active =
      _$serviceDetailConnectionEnum_active;
  @BuiltValueEnumConst(wireName: r'revoked')
  static const ServiceDetailConnectionEnum revoked =
      _$serviceDetailConnectionEnum_revoked;

  static Serializer<ServiceDetailConnectionEnum> get serializer =>
      _$serviceDetailConnectionEnumSerializer;

  const ServiceDetailConnectionEnum._(String name) : super(name);

  static BuiltSet<ServiceDetailConnectionEnum> get values =>
      _$serviceDetailConnectionEnumValues;
  static ServiceDetailConnectionEnum valueOf(String name) =>
      _$serviceDetailConnectionEnumValueOf(name);
}

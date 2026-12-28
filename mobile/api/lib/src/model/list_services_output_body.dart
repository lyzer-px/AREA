//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_collection/built_collection.dart';
import 'package:area_api/src/model/service_summary.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'list_services_output_body.g.dart';

/// ListServicesOutputBody
///
/// Properties:
/// * [services]
@BuiltValue()
abstract class ListServicesOutputBody
    implements Built<ListServicesOutputBody, ListServicesOutputBodyBuilder> {
  @BuiltValueField(wireName: r'services')
  BuiltList<ServiceSummary>? get services;

  ListServicesOutputBody._();

  factory ListServicesOutputBody(
          [void updates(ListServicesOutputBodyBuilder b)]) =
      _$ListServicesOutputBody;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(ListServicesOutputBodyBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<ListServicesOutputBody> get serializer =>
      _$ListServicesOutputBodySerializer();
}

class _$ListServicesOutputBodySerializer
    implements PrimitiveSerializer<ListServicesOutputBody> {
  @override
  final Iterable<Type> types = const [
    ListServicesOutputBody,
    _$ListServicesOutputBody
  ];

  @override
  final String wireName = r'ListServicesOutputBody';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    ListServicesOutputBody object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'services';
    yield object.services == null
        ? null
        : serializers.serialize(
            object.services,
            specifiedType:
                const FullType.nullable(BuiltList, [FullType(ServiceSummary)]),
          );
  }

  @override
  Object serialize(
    Serializers serializers,
    ListServicesOutputBody object, {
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
    required ListServicesOutputBodyBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'services':
          final valueDes = serializers.deserialize(
            value,
            specifiedType:
                const FullType.nullable(BuiltList, [FullType(ServiceSummary)]),
          ) as BuiltList<ServiceSummary>?;
          if (valueDes == null) continue;
          result.services.replace(valueDes);
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  ListServicesOutputBody deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = ListServicesOutputBodyBuilder();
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

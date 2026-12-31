//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:area_api/src/model/issue.dart';
import 'package:built_collection/built_collection.dart';
import 'package:area_api/src/model/notice.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'workflow_summary.g.dart';

/// WorkflowSummary
///
/// Properties:
/// * [enabled]
/// * [id]
/// * [missing] - What makes it a draft, so a client can say why it cannot be switched on
/// * [name]
/// * [notices] - The workflow's open notices, such as a service to reconnect
/// * [status]
/// * [trigger] - service.action of the trigger, such as timeblock.every; empty when there is none
@BuiltValue()
abstract class WorkflowSummary
    implements Built<WorkflowSummary, WorkflowSummaryBuilder> {
  @BuiltValueField(wireName: r'enabled')
  bool get enabled;

  @BuiltValueField(wireName: r'id')
  String get id;

  /// What makes it a draft, so a client can say why it cannot be switched on
  @BuiltValueField(wireName: r'missing')
  BuiltList<Issue>? get missing;

  @BuiltValueField(wireName: r'name')
  String get name;

  /// The workflow's open notices, such as a service to reconnect
  @BuiltValueField(wireName: r'notices')
  BuiltList<Notice>? get notices;

  @BuiltValueField(wireName: r'status')
  WorkflowSummaryStatusEnum get status;
  // enum statusEnum {  complete,  draft,  invalid,  };

  /// service.action of the trigger, such as timeblock.every; empty when there is none
  @BuiltValueField(wireName: r'trigger')
  String get trigger;

  WorkflowSummary._();

  factory WorkflowSummary([void updates(WorkflowSummaryBuilder b)]) =
      _$WorkflowSummary;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(WorkflowSummaryBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<WorkflowSummary> get serializer =>
      _$WorkflowSummarySerializer();
}

class _$WorkflowSummarySerializer
    implements PrimitiveSerializer<WorkflowSummary> {
  @override
  final Iterable<Type> types = const [WorkflowSummary, _$WorkflowSummary];

  @override
  final String wireName = r'WorkflowSummary';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    WorkflowSummary object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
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
    yield r'missing';
    yield object.missing == null
        ? null
        : serializers.serialize(
            object.missing,
            specifiedType:
                const FullType.nullable(BuiltList, [FullType(Issue)]),
          );
    yield r'name';
    yield serializers.serialize(
      object.name,
      specifiedType: const FullType(String),
    );
    yield r'notices';
    yield object.notices == null
        ? null
        : serializers.serialize(
            object.notices,
            specifiedType:
                const FullType.nullable(BuiltList, [FullType(Notice)]),
          );
    yield r'status';
    yield serializers.serialize(
      object.status,
      specifiedType: const FullType(WorkflowSummaryStatusEnum),
    );
    yield r'trigger';
    yield serializers.serialize(
      object.trigger,
      specifiedType: const FullType(String),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    WorkflowSummary object, {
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
    required WorkflowSummaryBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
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
        case r'missing':
          final valueDes = serializers.deserialize(
            value,
            specifiedType:
                const FullType.nullable(BuiltList, [FullType(Issue)]),
          ) as BuiltList<Issue>?;
          if (valueDes == null) continue;
          result.missing.replace(valueDes);
          break;
        case r'name':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.name = valueDes;
          break;
        case r'notices':
          final valueDes = serializers.deserialize(
            value,
            specifiedType:
                const FullType.nullable(BuiltList, [FullType(Notice)]),
          ) as BuiltList<Notice>?;
          if (valueDes == null) continue;
          result.notices.replace(valueDes);
          break;
        case r'status':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(WorkflowSummaryStatusEnum),
          ) as WorkflowSummaryStatusEnum;
          result.status = valueDes;
          break;
        case r'trigger':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.trigger = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  WorkflowSummary deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = WorkflowSummaryBuilder();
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

class WorkflowSummaryStatusEnum extends EnumClass {
  @BuiltValueEnumConst(wireName: r'complete')
  static const WorkflowSummaryStatusEnum complete =
      _$workflowSummaryStatusEnum_complete;
  @BuiltValueEnumConst(wireName: r'draft')
  static const WorkflowSummaryStatusEnum draft =
      _$workflowSummaryStatusEnum_draft;
  @BuiltValueEnumConst(wireName: r'invalid')
  static const WorkflowSummaryStatusEnum invalid =
      _$workflowSummaryStatusEnum_invalid;

  static Serializer<WorkflowSummaryStatusEnum> get serializer =>
      _$workflowSummaryStatusEnumSerializer;

  const WorkflowSummaryStatusEnum._(String name) : super(name);

  static BuiltSet<WorkflowSummaryStatusEnum> get values =>
      _$workflowSummaryStatusEnumValues;
  static WorkflowSummaryStatusEnum valueOf(String name) =>
      _$workflowSummaryStatusEnumValueOf(name);
}

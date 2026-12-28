//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_collection/built_collection.dart';
import 'package:area_api/src/model/run_step_view.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'run_view.g.dart';

/// RunView
///
/// Properties:
/// * [finishedAt] - Absent while running
/// * [id]
/// * [outcome]
/// * [startedAt]
/// * [steps] - Every node, in the order it ended; the nodes that did not run last
/// * [stopReason] - When stopped, such as access_revoked
/// * [triggeredBy]
/// * [workflowId]
/// * [workflowName] - The workflow's name when it ran (RG26)
@BuiltValue()
abstract class RunView implements Built<RunView, RunViewBuilder> {
  /// Absent while running
  @BuiltValueField(wireName: r'finished_at')
  DateTime? get finishedAt;

  @BuiltValueField(wireName: r'id')
  String get id;

  @BuiltValueField(wireName: r'outcome')
  RunViewOutcomeEnum get outcome;
  // enum outcomeEnum {  running,  succeeded,  partial,  failed,  stopped,  };

  @BuiltValueField(wireName: r'started_at')
  DateTime get startedAt;

  /// Every node, in the order it ended; the nodes that did not run last
  @BuiltValueField(wireName: r'steps')
  BuiltList<RunStepView>? get steps;

  /// When stopped, such as access_revoked
  @BuiltValueField(wireName: r'stop_reason')
  String? get stopReason;

  @BuiltValueField(wireName: r'triggered_by')
  String get triggeredBy;

  @BuiltValueField(wireName: r'workflow_id')
  String get workflowId;

  /// The workflow's name when it ran (RG26)
  @BuiltValueField(wireName: r'workflow_name')
  String get workflowName;

  RunView._();

  factory RunView([void updates(RunViewBuilder b)]) = _$RunView;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(RunViewBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<RunView> get serializer => _$RunViewSerializer();
}

class _$RunViewSerializer implements PrimitiveSerializer<RunView> {
  @override
  final Iterable<Type> types = const [RunView, _$RunView];

  @override
  final String wireName = r'RunView';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    RunView object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    if (object.finishedAt != null) {
      yield r'finished_at';
      yield serializers.serialize(
        object.finishedAt,
        specifiedType: const FullType(DateTime),
      );
    }
    yield r'id';
    yield serializers.serialize(
      object.id,
      specifiedType: const FullType(String),
    );
    yield r'outcome';
    yield serializers.serialize(
      object.outcome,
      specifiedType: const FullType(RunViewOutcomeEnum),
    );
    yield r'started_at';
    yield serializers.serialize(
      object.startedAt,
      specifiedType: const FullType(DateTime),
    );
    yield r'steps';
    yield object.steps == null
        ? null
        : serializers.serialize(
            object.steps,
            specifiedType:
                const FullType.nullable(BuiltList, [FullType(RunStepView)]),
          );
    if (object.stopReason != null) {
      yield r'stop_reason';
      yield serializers.serialize(
        object.stopReason,
        specifiedType: const FullType(String),
      );
    }
    yield r'triggered_by';
    yield serializers.serialize(
      object.triggeredBy,
      specifiedType: const FullType(String),
    );
    yield r'workflow_id';
    yield serializers.serialize(
      object.workflowId,
      specifiedType: const FullType(String),
    );
    yield r'workflow_name';
    yield serializers.serialize(
      object.workflowName,
      specifiedType: const FullType(String),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    RunView object, {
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
    required RunViewBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'finished_at':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(DateTime),
          ) as DateTime?;
          if (valueDes == null) continue;
          result.finishedAt = valueDes;
          break;
        case r'id':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.id = valueDes;
          break;
        case r'outcome':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(RunViewOutcomeEnum),
          ) as RunViewOutcomeEnum;
          result.outcome = valueDes;
          break;
        case r'started_at':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(DateTime),
          ) as DateTime;
          result.startedAt = valueDes;
          break;
        case r'steps':
          final valueDes = serializers.deserialize(
            value,
            specifiedType:
                const FullType.nullable(BuiltList, [FullType(RunStepView)]),
          ) as BuiltList<RunStepView>?;
          if (valueDes == null) continue;
          result.steps.replace(valueDes);
          break;
        case r'stop_reason':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(String),
          ) as String?;
          if (valueDes == null) continue;
          result.stopReason = valueDes;
          break;
        case r'triggered_by':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.triggeredBy = valueDes;
          break;
        case r'workflow_id':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.workflowId = valueDes;
          break;
        case r'workflow_name':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.workflowName = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  RunView deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = RunViewBuilder();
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

class RunViewOutcomeEnum extends EnumClass {
  @BuiltValueEnumConst(wireName: r'running')
  static const RunViewOutcomeEnum running = _$runViewOutcomeEnum_running;
  @BuiltValueEnumConst(wireName: r'succeeded')
  static const RunViewOutcomeEnum succeeded = _$runViewOutcomeEnum_succeeded;
  @BuiltValueEnumConst(wireName: r'partial')
  static const RunViewOutcomeEnum partial = _$runViewOutcomeEnum_partial;
  @BuiltValueEnumConst(wireName: r'failed')
  static const RunViewOutcomeEnum failed = _$runViewOutcomeEnum_failed;
  @BuiltValueEnumConst(wireName: r'stopped')
  static const RunViewOutcomeEnum stopped = _$runViewOutcomeEnum_stopped;

  static Serializer<RunViewOutcomeEnum> get serializer =>
      _$runViewOutcomeEnumSerializer;

  const RunViewOutcomeEnum._(String name) : super(name);

  static BuiltSet<RunViewOutcomeEnum> get values => _$runViewOutcomeEnumValues;
  static RunViewOutcomeEnum valueOf(String name) =>
      _$runViewOutcomeEnumValueOf(name);
}

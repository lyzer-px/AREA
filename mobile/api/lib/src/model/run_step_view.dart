//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_collection/built_collection.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'run_step_view.g.dart';

/// RunStepView
///
/// Properties:
/// * [action] - The trigger's Action
/// * [branch] - The branch a condition followed
/// * [error]
/// * [finishedAt]
/// * [node]
/// * [outcome]
/// * [reaction]
/// * [service]
/// * [startedAt]
/// * [type] - Only for a condition
@BuiltValue()
abstract class RunStepView implements Built<RunStepView, RunStepViewBuilder> {
  /// The trigger's Action
  @BuiltValueField(wireName: r'action')
  String? get action;

  /// The branch a condition followed
  @BuiltValueField(wireName: r'branch')
  RunStepViewBranchEnum? get branch;
  // enum branchEnum {  then,  else,  };

  @BuiltValueField(wireName: r'error')
  String? get error;

  @BuiltValueField(wireName: r'finished_at')
  DateTime? get finishedAt;

  @BuiltValueField(wireName: r'node')
  String get node;

  @BuiltValueField(wireName: r'outcome')
  RunStepViewOutcomeEnum get outcome;
  // enum outcomeEnum {  succeeded,  failed,  not_run,  };

  @BuiltValueField(wireName: r'reaction')
  String? get reaction;

  @BuiltValueField(wireName: r'service')
  String? get service;

  @BuiltValueField(wireName: r'started_at')
  DateTime? get startedAt;

  /// Only for a condition
  @BuiltValueField(wireName: r'type')
  RunStepViewTypeEnum? get type;
  // enum typeEnum {  condition,  };

  RunStepView._();

  factory RunStepView([void updates(RunStepViewBuilder b)]) = _$RunStepView;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(RunStepViewBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<RunStepView> get serializer => _$RunStepViewSerializer();
}

class _$RunStepViewSerializer implements PrimitiveSerializer<RunStepView> {
  @override
  final Iterable<Type> types = const [RunStepView, _$RunStepView];

  @override
  final String wireName = r'RunStepView';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    RunStepView object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    if (object.action != null) {
      yield r'action';
      yield serializers.serialize(
        object.action,
        specifiedType: const FullType(String),
      );
    }
    if (object.branch != null) {
      yield r'branch';
      yield serializers.serialize(
        object.branch,
        specifiedType: const FullType(RunStepViewBranchEnum),
      );
    }
    if (object.error != null) {
      yield r'error';
      yield serializers.serialize(
        object.error,
        specifiedType: const FullType(String),
      );
    }
    if (object.finishedAt != null) {
      yield r'finished_at';
      yield serializers.serialize(
        object.finishedAt,
        specifiedType: const FullType(DateTime),
      );
    }
    yield r'node';
    yield serializers.serialize(
      object.node,
      specifiedType: const FullType(String),
    );
    yield r'outcome';
    yield serializers.serialize(
      object.outcome,
      specifiedType: const FullType(RunStepViewOutcomeEnum),
    );
    if (object.reaction != null) {
      yield r'reaction';
      yield serializers.serialize(
        object.reaction,
        specifiedType: const FullType(String),
      );
    }
    if (object.service != null) {
      yield r'service';
      yield serializers.serialize(
        object.service,
        specifiedType: const FullType(String),
      );
    }
    if (object.startedAt != null) {
      yield r'started_at';
      yield serializers.serialize(
        object.startedAt,
        specifiedType: const FullType(DateTime),
      );
    }
    if (object.type != null) {
      yield r'type';
      yield serializers.serialize(
        object.type,
        specifiedType: const FullType(RunStepViewTypeEnum),
      );
    }
  }

  @override
  Object serialize(
    Serializers serializers,
    RunStepView object, {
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
    required RunStepViewBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'action':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(String),
          ) as String?;
          if (valueDes == null) continue;
          result.action = valueDes;
          break;
        case r'branch':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(RunStepViewBranchEnum),
          ) as RunStepViewBranchEnum?;
          if (valueDes == null) continue;
          result.branch = valueDes;
          break;
        case r'error':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(String),
          ) as String?;
          if (valueDes == null) continue;
          result.error = valueDes;
          break;
        case r'finished_at':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(DateTime),
          ) as DateTime?;
          if (valueDes == null) continue;
          result.finishedAt = valueDes;
          break;
        case r'node':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.node = valueDes;
          break;
        case r'outcome':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(RunStepViewOutcomeEnum),
          ) as RunStepViewOutcomeEnum;
          result.outcome = valueDes;
          break;
        case r'reaction':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(String),
          ) as String?;
          if (valueDes == null) continue;
          result.reaction = valueDes;
          break;
        case r'service':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(String),
          ) as String?;
          if (valueDes == null) continue;
          result.service = valueDes;
          break;
        case r'started_at':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(DateTime),
          ) as DateTime?;
          if (valueDes == null) continue;
          result.startedAt = valueDes;
          break;
        case r'type':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType.nullable(RunStepViewTypeEnum),
          ) as RunStepViewTypeEnum?;
          if (valueDes == null) continue;
          result.type = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  RunStepView deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = RunStepViewBuilder();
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

/// The branch a condition followed
class RunStepViewBranchEnum extends EnumClass {
  @BuiltValueEnumConst(wireName: r'then')
  static const RunStepViewBranchEnum then = _$runStepViewBranchEnum_then;
  @BuiltValueEnumConst(wireName: r'else')
  static const RunStepViewBranchEnum else_ = _$runStepViewBranchEnum_else_;

  static Serializer<RunStepViewBranchEnum> get serializer =>
      _$runStepViewBranchEnumSerializer;

  const RunStepViewBranchEnum._(String name) : super(name);

  static BuiltSet<RunStepViewBranchEnum> get values =>
      _$runStepViewBranchEnumValues;
  static RunStepViewBranchEnum valueOf(String name) =>
      _$runStepViewBranchEnumValueOf(name);
}

class RunStepViewOutcomeEnum extends EnumClass {
  @BuiltValueEnumConst(wireName: r'succeeded')
  static const RunStepViewOutcomeEnum succeeded =
      _$runStepViewOutcomeEnum_succeeded;
  @BuiltValueEnumConst(wireName: r'failed')
  static const RunStepViewOutcomeEnum failed = _$runStepViewOutcomeEnum_failed;
  @BuiltValueEnumConst(wireName: r'not_run')
  static const RunStepViewOutcomeEnum notRun = _$runStepViewOutcomeEnum_notRun;

  static Serializer<RunStepViewOutcomeEnum> get serializer =>
      _$runStepViewOutcomeEnumSerializer;

  const RunStepViewOutcomeEnum._(String name) : super(name);

  static BuiltSet<RunStepViewOutcomeEnum> get values =>
      _$runStepViewOutcomeEnumValues;
  static RunStepViewOutcomeEnum valueOf(String name) =>
      _$runStepViewOutcomeEnumValueOf(name);
}

/// Only for a condition
class RunStepViewTypeEnum extends EnumClass {
  @BuiltValueEnumConst(wireName: r'condition')
  static const RunStepViewTypeEnum condition = _$runStepViewTypeEnum_condition;

  static Serializer<RunStepViewTypeEnum> get serializer =>
      _$runStepViewTypeEnumSerializer;

  const RunStepViewTypeEnum._(String name) : super(name);

  static BuiltSet<RunStepViewTypeEnum> get values =>
      _$runStepViewTypeEnumValues;
  static RunStepViewTypeEnum valueOf(String name) =>
      _$runStepViewTypeEnumValueOf(name);
}

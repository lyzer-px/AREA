//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_collection/built_collection.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'run_summary.g.dart';

/// RunSummary
///
/// Properties:
/// * [id]
/// * [outcome]
/// * [startedAt]
/// * [triggeredBy]
@BuiltValue()
abstract class RunSummary implements Built<RunSummary, RunSummaryBuilder> {
  @BuiltValueField(wireName: r'id')
  String get id;

  @BuiltValueField(wireName: r'outcome')
  RunSummaryOutcomeEnum get outcome;
  // enum outcomeEnum {  running,  succeeded,  partial,  failed,  stopped,  };

  @BuiltValueField(wireName: r'started_at')
  DateTime get startedAt;

  @BuiltValueField(wireName: r'triggered_by')
  String get triggeredBy;

  RunSummary._();

  factory RunSummary([void updates(RunSummaryBuilder b)]) = _$RunSummary;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(RunSummaryBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<RunSummary> get serializer => _$RunSummarySerializer();
}

class _$RunSummarySerializer implements PrimitiveSerializer<RunSummary> {
  @override
  final Iterable<Type> types = const [RunSummary, _$RunSummary];

  @override
  final String wireName = r'RunSummary';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    RunSummary object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'id';
    yield serializers.serialize(
      object.id,
      specifiedType: const FullType(String),
    );
    yield r'outcome';
    yield serializers.serialize(
      object.outcome,
      specifiedType: const FullType(RunSummaryOutcomeEnum),
    );
    yield r'started_at';
    yield serializers.serialize(
      object.startedAt,
      specifiedType: const FullType(DateTime),
    );
    yield r'triggered_by';
    yield serializers.serialize(
      object.triggeredBy,
      specifiedType: const FullType(String),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    RunSummary object, {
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
    required RunSummaryBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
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
            specifiedType: const FullType(RunSummaryOutcomeEnum),
          ) as RunSummaryOutcomeEnum;
          result.outcome = valueDes;
          break;
        case r'started_at':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(DateTime),
          ) as DateTime;
          result.startedAt = valueDes;
          break;
        case r'triggered_by':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.triggeredBy = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  RunSummary deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = RunSummaryBuilder();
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

class RunSummaryOutcomeEnum extends EnumClass {
  @BuiltValueEnumConst(wireName: r'running')
  static const RunSummaryOutcomeEnum running = _$runSummaryOutcomeEnum_running;
  @BuiltValueEnumConst(wireName: r'succeeded')
  static const RunSummaryOutcomeEnum succeeded =
      _$runSummaryOutcomeEnum_succeeded;
  @BuiltValueEnumConst(wireName: r'partial')
  static const RunSummaryOutcomeEnum partial = _$runSummaryOutcomeEnum_partial;
  @BuiltValueEnumConst(wireName: r'failed')
  static const RunSummaryOutcomeEnum failed = _$runSummaryOutcomeEnum_failed;
  @BuiltValueEnumConst(wireName: r'stopped')
  static const RunSummaryOutcomeEnum stopped = _$runSummaryOutcomeEnum_stopped;

  static Serializer<RunSummaryOutcomeEnum> get serializer =>
      _$runSummaryOutcomeEnumSerializer;

  const RunSummaryOutcomeEnum._(String name) : super(name);

  static BuiltSet<RunSummaryOutcomeEnum> get values =>
      _$runSummaryOutcomeEnumValues;
  static RunSummaryOutcomeEnum valueOf(String name) =>
      _$runSummaryOutcomeEnumValueOf(name);
}

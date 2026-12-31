// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'serializers.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

Serializers _$serializers = (Serializers().toBuilder()
      ..add(ActionOutput.serializer)
      ..add(ActionOutputDetectionEnum.serializer)
      ..add(ConfirmInputBody.serializer)
      ..add(ConfirmationSentOutputBody.serializer)
      ..add(ConfirmationSentOutputBodyStatusEnum.serializer)
      ..add(Connection.serializer)
      ..add(DisabledWorkflow.serializer)
      ..add(DisconnectOutputBody.serializer)
      ..add(ErrorDetail.serializer)
      ..add(FieldOutput.serializer)
      ..add(FieldOutputTypeEnum.serializer)
      ..add(Graph.serializer)
      ..add(GraphVersionEnum.serializer)
      ..add(HealthCheck.serializer)
      ..add(HealthCheckStatusEnum.serializer)
      ..add(HealthOutputBody.serializer)
      ..add(HealthOutputBodyStatusEnum.serializer)
      ..add(Issue.serializer)
      ..add(KeyOutput.serializer)
      ..add(KeyOutputTypeEnum.serializer)
      ..add(ListServicesOutputBody.serializer)
      ..add(Node.serializer)
      ..add(NodeTypeEnum.serializer)
      ..add(Notice.serializer)
      ..add(OperationSummary.serializer)
      ..add(PasswordResetConfirmInputBody.serializer)
      ..add(PasswordResetInputBody.serializer)
      ..add(Problem.serializer)
      ..add(ReactionOutput.serializer)
      ..add(RegisterInputBody.serializer)
      ..add(ResendInputBody.serializer)
      ..add(ResetEmailSentOutputBody.serializer)
      ..add(ResetEmailSentOutputBodyStatusEnum.serializer)
      ..add(RunListOutputBody.serializer)
      ..add(RunOutputBody.serializer)
      ..add(RunStartedOutputBody.serializer)
      ..add(RunStepView.serializer)
      ..add(RunStepViewBranchEnum.serializer)
      ..add(RunStepViewOutcomeEnum.serializer)
      ..add(RunStepViewTypeEnum.serializer)
      ..add(RunSummary.serializer)
      ..add(RunSummaryOutcomeEnum.serializer)
      ..add(RunView.serializer)
      ..add(RunViewOutcomeEnum.serializer)
      ..add(ServiceDetail.serializer)
      ..add(ServiceDetailConnectionEnum.serializer)
      ..add(ServiceSummary.serializer)
      ..add(ServiceSummaryConnectionEnum.serializer)
      ..add(SessionOutput.serializer)
      ..add(SignInInputBody.serializer)
      ..add(SignInInputBodyClientEnum.serializer)
      ..add(SignInOutputBody.serializer)
      ..add(Test.serializer)
      ..add(UserOutput.serializer)
      ..add(UserOutputLanguageEnum.serializer)
      ..add(UserOutputRoleEnum.serializer)
      ..add(WorkflowDetail.serializer)
      ..add(WorkflowDetailOutputBody.serializer)
      ..add(WorkflowDetailStatusEnum.serializer)
      ..add(WorkflowListOutputBody.serializer)
      ..add(WorkflowOutputBody.serializer)
      ..add(WorkflowSummary.serializer)
      ..add(WorkflowSummaryStatusEnum.serializer)
      ..add(WorkflowView.serializer)
      ..add(WorkflowViewStatusEnum.serializer)
      ..addBuilderFactory(
          const FullType(BuiltList, const [const FullType(ActionOutput)]),
          () => ListBuilder<ActionOutput>())
      ..addBuilderFactory(
          const FullType(BuiltList, const [const FullType(ReactionOutput)]),
          () => ListBuilder<ReactionOutput>())
      ..addBuilderFactory(
          const FullType(BuiltList, const [const FullType(Connection)]),
          () => ListBuilder<Connection>())
      ..addBuilderFactory(
          const FullType(BuiltList, const [const FullType(Node)]),
          () => ListBuilder<Node>())
      ..addBuilderFactory(
          const FullType(BuiltList, const [const FullType(DisabledWorkflow)]),
          () => ListBuilder<DisabledWorkflow>())
      ..addBuilderFactory(
          const FullType(BuiltList, const [const FullType(ErrorDetail)]),
          () => ListBuilder<ErrorDetail>())
      ..addBuilderFactory(
          const FullType(BuiltList, const [const FullType(FieldOutput)]),
          () => ListBuilder<FieldOutput>())
      ..addBuilderFactory(
          const FullType(BuiltList, const [const FullType(KeyOutput)]),
          () => ListBuilder<KeyOutput>())
      ..addBuilderFactory(
          const FullType(BuiltList, const [const FullType(FieldOutput)]),
          () => ListBuilder<FieldOutput>())
      ..addBuilderFactory(
          const FullType(BuiltList, const [const FullType(KeyOutput)]),
          () => ListBuilder<KeyOutput>())
      ..addBuilderFactory(
          const FullType(BuiltList, const [const FullType(Issue)]),
          () => ListBuilder<Issue>())
      ..addBuilderFactory(
          const FullType(BuiltList, const [const FullType(Issue)]),
          () => ListBuilder<Issue>())
      ..addBuilderFactory(
          const FullType(BuiltList, const [const FullType(Issue)]),
          () => ListBuilder<Issue>())
      ..addBuilderFactory(
          const FullType(BuiltList, const [const FullType(Issue)]),
          () => ListBuilder<Issue>())
      ..addBuilderFactory(
          const FullType(BuiltList, const [const FullType(Issue)]),
          () => ListBuilder<Issue>())
      ..addBuilderFactory(
          const FullType(BuiltList, const [const FullType(Notice)]),
          () => ListBuilder<Notice>())
      ..addBuilderFactory(
          const FullType(BuiltList, const [const FullType(OperationSummary)]),
          () => ListBuilder<OperationSummary>())
      ..addBuilderFactory(
          const FullType(BuiltList, const [const FullType(OperationSummary)]),
          () => ListBuilder<OperationSummary>())
      ..addBuilderFactory(
          const FullType(BuiltList, const [const FullType(RunStepView)]),
          () => ListBuilder<RunStepView>())
      ..addBuilderFactory(
          const FullType(BuiltList, const [const FullType(RunSummary)]),
          () => ListBuilder<RunSummary>())
      ..addBuilderFactory(
          const FullType(BuiltList, const [const FullType(ServiceSummary)]),
          () => ListBuilder<ServiceSummary>())
      ..addBuilderFactory(
          const FullType(BuiltList, const [const FullType(String)]),
          () => ListBuilder<String>())
      ..addBuilderFactory(
          const FullType(BuiltList, const [const FullType(WorkflowSummary)]),
          () => ListBuilder<WorkflowSummary>())
      ..addBuilderFactory(
          const FullType(BuiltMap,
              const [const FullType(String), const FullType(HealthCheck)]),
          () => MapBuilder<String, HealthCheck>())
      ..addBuilderFactory(
          const FullType(BuiltMap, const [
            const FullType(String),
            const FullType.nullable(JsonObject)
          ]),
          () => MapBuilder<String, JsonObject?>())
      ..addBuilderFactory(
          const FullType(BuiltList, const [const FullType(Test)]),
          () => ListBuilder<Test>()))
    .build();

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

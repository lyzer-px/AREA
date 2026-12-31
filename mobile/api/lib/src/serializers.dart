//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_import

import 'package:one_of_serializer/any_of_serializer.dart';
import 'package:one_of_serializer/one_of_serializer.dart';
import 'package:built_collection/built_collection.dart';
import 'package:built_value/json_object.dart';
import 'package:built_value/serializer.dart';
import 'package:built_value/standard_json_plugin.dart';
import 'package:built_value/iso_8601_date_time_serializer.dart';
import 'package:area_api/src/date_serializer.dart';
import 'package:area_api/src/model/date.dart';

import 'package:area_api/src/model/action_output.dart';
import 'package:area_api/src/model/confirm_input_body.dart';
import 'package:area_api/src/model/confirmation_sent_output_body.dart';
import 'package:area_api/src/model/connection.dart';
import 'package:area_api/src/model/disabled_workflow.dart';
import 'package:area_api/src/model/disconnect_output_body.dart';
import 'package:area_api/src/model/error_detail.dart';
import 'package:area_api/src/model/field_output.dart';
import 'package:area_api/src/model/graph.dart';
import 'package:area_api/src/model/health_check.dart';
import 'package:area_api/src/model/health_output_body.dart';
import 'package:area_api/src/model/issue.dart';
import 'package:area_api/src/model/key_output.dart';
import 'package:area_api/src/model/list_services_output_body.dart';
import 'package:area_api/src/model/node.dart';
import 'package:area_api/src/model/notice.dart';
import 'package:area_api/src/model/operation_summary.dart';
import 'package:area_api/src/model/password_reset_confirm_input_body.dart';
import 'package:area_api/src/model/password_reset_input_body.dart';
import 'package:area_api/src/model/problem.dart';
import 'package:area_api/src/model/reaction_output.dart';
import 'package:area_api/src/model/register_input_body.dart';
import 'package:area_api/src/model/resend_input_body.dart';
import 'package:area_api/src/model/reset_email_sent_output_body.dart';
import 'package:area_api/src/model/run_list_output_body.dart';
import 'package:area_api/src/model/run_output_body.dart';
import 'package:area_api/src/model/run_started_output_body.dart';
import 'package:area_api/src/model/run_step_view.dart';
import 'package:area_api/src/model/run_summary.dart';
import 'package:area_api/src/model/run_view.dart';
import 'package:area_api/src/model/service_detail.dart';
import 'package:area_api/src/model/service_summary.dart';
import 'package:area_api/src/model/session_output.dart';
import 'package:area_api/src/model/sign_in_input_body.dart';
import 'package:area_api/src/model/sign_in_output_body.dart';
import 'package:area_api/src/model/test.dart';
import 'package:area_api/src/model/user_output.dart';
import 'package:area_api/src/model/workflow_detail.dart';
import 'package:area_api/src/model/workflow_detail_output_body.dart';
import 'package:area_api/src/model/workflow_list_output_body.dart';
import 'package:area_api/src/model/workflow_output_body.dart';
import 'package:area_api/src/model/workflow_summary.dart';
import 'package:area_api/src/model/workflow_view.dart';

part 'serializers.g.dart';

@SerializersFor([
  ActionOutput,
  ConfirmInputBody,
  ConfirmationSentOutputBody,
  Connection,
  DisabledWorkflow,
  DisconnectOutputBody,
  ErrorDetail,
  FieldOutput,
  Graph,
  HealthCheck,
  HealthOutputBody,
  Issue,
  KeyOutput,
  ListServicesOutputBody,
  Node,
  Notice,
  OperationSummary,
  PasswordResetConfirmInputBody,
  PasswordResetInputBody,
  Problem,
  ReactionOutput,
  RegisterInputBody,
  ResendInputBody,
  ResetEmailSentOutputBody,
  RunListOutputBody,
  RunOutputBody,
  RunStartedOutputBody,
  RunStepView,
  RunSummary,
  RunView,
  ServiceDetail,
  ServiceSummary,
  SessionOutput,
  SignInInputBody,
  SignInOutputBody,
  Test,
  UserOutput,
  WorkflowDetail,
  WorkflowDetailOutputBody,
  WorkflowListOutputBody,
  WorkflowOutputBody,
  WorkflowSummary,
  WorkflowView,
])
Serializers serializers = (_$serializers.toBuilder()
      ..addBuilderFactory(
        const FullType(BuiltList, [FullType(RunStepView)]),
        () => ListBuilder<RunStepView>(),
      )
      ..addBuilderFactory(
        const FullType(BuiltList, [FullType(ServiceSummary)]),
        () => ListBuilder<ServiceSummary>(),
      )
      ..addBuilderFactory(
        const FullType(BuiltList, [FullType(WorkflowSummary)]),
        () => ListBuilder<WorkflowSummary>(),
      )
      ..addBuilderFactory(
        const FullType(BuiltList, [FullType(Connection)]),
        () => ListBuilder<Connection>(),
      )
      ..addBuilderFactory(
        const FullType(BuiltList, [FullType(Issue)]),
        () => ListBuilder<Issue>(),
      )
      ..addBuilderFactory(
        const FullType(BuiltList, [FullType(OperationSummary)]),
        () => ListBuilder<OperationSummary>(),
      )
      ..addBuilderFactory(
        const FullType(BuiltList, [FullType(Test)]),
        () => ListBuilder<Test>(),
      )
      ..addBuilderFactory(
        const FullType(BuiltList, [FullType(KeyOutput)]),
        () => ListBuilder<KeyOutput>(),
      )
      ..addBuilderFactory(
        const FullType(BuiltMap, [FullType(String), FullType(HealthCheck)]),
        () => MapBuilder<String, HealthCheck>(),
      )
      ..addBuilderFactory(
        const FullType(BuiltList, [FullType(ErrorDetail)]),
        () => ListBuilder<ErrorDetail>(),
      )
      ..addBuilderFactory(
        const FullType(BuiltList, [FullType(ActionOutput)]),
        () => ListBuilder<ActionOutput>(),
      )
      ..addBuilderFactory(
        const FullType(BuiltList, [FullType(Notice)]),
        () => ListBuilder<Notice>(),
      )
      ..addBuilderFactory(
        const FullType(BuiltList, [FullType(Node)]),
        () => ListBuilder<Node>(),
      )
      ..addBuilderFactory(
        const FullType(
            BuiltMap, [FullType(String), FullType.nullable(JsonObject)]),
        () => MapBuilder<String, JsonObject?>(),
      )
      ..addBuilderFactory(
        const FullType(BuiltList, [FullType(ReactionOutput)]),
        () => ListBuilder<ReactionOutput>(),
      )
      ..addBuilderFactory(
        const FullType(BuiltList, [FullType(FieldOutput)]),
        () => ListBuilder<FieldOutput>(),
      )
      ..addBuilderFactory(
        const FullType(BuiltList, [FullType(DisabledWorkflow)]),
        () => ListBuilder<DisabledWorkflow>(),
      )
      ..addBuilderFactory(
        const FullType(BuiltList, [FullType(String)]),
        () => ListBuilder<String>(),
      )
      ..addBuilderFactory(
        const FullType(BuiltList, [FullType(RunSummary)]),
        () => ListBuilder<RunSummary>(),
      )
      ..add(const OneOfSerializer())
      ..add(const AnyOfSerializer())
      ..add(const DateSerializer())
      ..add(Iso8601DateTimeSerializer()))
    .build();

Serializers standardSerializers =
    (serializers.toBuilder()..addPlugin(StandardJsonPlugin())).build();

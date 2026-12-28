// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'run_started_output_body.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

class _$RunStartedOutputBody extends RunStartedOutputBody {
  @override
  final String runId;

  factory _$RunStartedOutputBody(
          [void Function(RunStartedOutputBodyBuilder)? updates]) =>
      (RunStartedOutputBodyBuilder()..update(updates))._build();

  _$RunStartedOutputBody._({required this.runId}) : super._();
  @override
  RunStartedOutputBody rebuild(
          void Function(RunStartedOutputBodyBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  RunStartedOutputBodyBuilder toBuilder() =>
      RunStartedOutputBodyBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is RunStartedOutputBody && runId == other.runId;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, runId.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'RunStartedOutputBody')
          ..add('runId', runId))
        .toString();
  }
}

class RunStartedOutputBodyBuilder
    implements Builder<RunStartedOutputBody, RunStartedOutputBodyBuilder> {
  _$RunStartedOutputBody? _$v;

  String? _runId;
  String? get runId => _$this._runId;
  set runId(String? runId) => _$this._runId = runId;

  RunStartedOutputBodyBuilder() {
    RunStartedOutputBody._defaults(this);
  }

  RunStartedOutputBodyBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _runId = $v.runId;
      _$v = null;
    }
    return this;
  }

  @override
  void replace(RunStartedOutputBody other) {
    _$v = other as _$RunStartedOutputBody;
  }

  @override
  void update(void Function(RunStartedOutputBodyBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  RunStartedOutputBody build() => _build();

  _$RunStartedOutputBody _build() {
    final _$result = _$v ??
        _$RunStartedOutputBody._(
          runId: BuiltValueNullFieldError.checkNotNull(
              runId, r'RunStartedOutputBody', 'runId'),
        );
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

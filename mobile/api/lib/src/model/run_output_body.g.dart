// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'run_output_body.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

class _$RunOutputBody extends RunOutputBody {
  @override
  final RunView run;

  factory _$RunOutputBody([void Function(RunOutputBodyBuilder)? updates]) =>
      (RunOutputBodyBuilder()..update(updates))._build();

  _$RunOutputBody._({required this.run}) : super._();
  @override
  RunOutputBody rebuild(void Function(RunOutputBodyBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  RunOutputBodyBuilder toBuilder() => RunOutputBodyBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is RunOutputBody && run == other.run;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, run.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'RunOutputBody')..add('run', run))
        .toString();
  }
}

class RunOutputBodyBuilder
    implements Builder<RunOutputBody, RunOutputBodyBuilder> {
  _$RunOutputBody? _$v;

  RunViewBuilder? _run;
  RunViewBuilder get run => _$this._run ??= RunViewBuilder();
  set run(RunViewBuilder? run) => _$this._run = run;

  RunOutputBodyBuilder() {
    RunOutputBody._defaults(this);
  }

  RunOutputBodyBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _run = $v.run.toBuilder();
      _$v = null;
    }
    return this;
  }

  @override
  void replace(RunOutputBody other) {
    _$v = other as _$RunOutputBody;
  }

  @override
  void update(void Function(RunOutputBodyBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  RunOutputBody build() => _build();

  _$RunOutputBody _build() {
    _$RunOutputBody _$result;
    try {
      _$result = _$v ??
          _$RunOutputBody._(
            run: run.build(),
          );
    } catch (_) {
      late String _$failedField;
      try {
        _$failedField = 'run';
        run.build();
      } catch (e) {
        throw BuiltValueNestedFieldError(
            r'RunOutputBody', _$failedField, e.toString());
      }
      rethrow;
    }
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

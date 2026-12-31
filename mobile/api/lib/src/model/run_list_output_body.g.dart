// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'run_list_output_body.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

class _$RunListOutputBody extends RunListOutputBody {
  @override
  final int? nextPage;
  @override
  final BuiltList<RunSummary>? runs;

  factory _$RunListOutputBody(
          [void Function(RunListOutputBodyBuilder)? updates]) =>
      (RunListOutputBodyBuilder()..update(updates))._build();

  _$RunListOutputBody._({this.nextPage, this.runs}) : super._();
  @override
  RunListOutputBody rebuild(void Function(RunListOutputBodyBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  RunListOutputBodyBuilder toBuilder() =>
      RunListOutputBodyBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is RunListOutputBody &&
        nextPage == other.nextPage &&
        runs == other.runs;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, nextPage.hashCode);
    _$hash = $jc(_$hash, runs.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'RunListOutputBody')
          ..add('nextPage', nextPage)
          ..add('runs', runs))
        .toString();
  }
}

class RunListOutputBodyBuilder
    implements Builder<RunListOutputBody, RunListOutputBodyBuilder> {
  _$RunListOutputBody? _$v;

  int? _nextPage;
  int? get nextPage => _$this._nextPage;
  set nextPage(int? nextPage) => _$this._nextPage = nextPage;

  ListBuilder<RunSummary>? _runs;
  ListBuilder<RunSummary> get runs =>
      _$this._runs ??= ListBuilder<RunSummary>();
  set runs(ListBuilder<RunSummary>? runs) => _$this._runs = runs;

  RunListOutputBodyBuilder() {
    RunListOutputBody._defaults(this);
  }

  RunListOutputBodyBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _nextPage = $v.nextPage;
      _runs = $v.runs?.toBuilder();
      _$v = null;
    }
    return this;
  }

  @override
  void replace(RunListOutputBody other) {
    _$v = other as _$RunListOutputBody;
  }

  @override
  void update(void Function(RunListOutputBodyBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  RunListOutputBody build() => _build();

  _$RunListOutputBody _build() {
    _$RunListOutputBody _$result;
    try {
      _$result = _$v ??
          _$RunListOutputBody._(
            nextPage: nextPage,
            runs: _runs?.build(),
          );
    } catch (_) {
      late String _$failedField;
      try {
        _$failedField = 'runs';
        _runs?.build();
      } catch (e) {
        throw BuiltValueNestedFieldError(
            r'RunListOutputBody', _$failedField, e.toString());
      }
      rethrow;
    }
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

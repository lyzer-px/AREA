// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'session_output.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

class _$SessionOutput extends SessionOutput {
  @override
  final DateTime expiresAt;
  @override
  final String token;

  factory _$SessionOutput([void Function(SessionOutputBuilder)? updates]) =>
      (SessionOutputBuilder()..update(updates))._build();

  _$SessionOutput._({required this.expiresAt, required this.token}) : super._();
  @override
  SessionOutput rebuild(void Function(SessionOutputBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  SessionOutputBuilder toBuilder() => SessionOutputBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is SessionOutput &&
        expiresAt == other.expiresAt &&
        token == other.token;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, expiresAt.hashCode);
    _$hash = $jc(_$hash, token.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'SessionOutput')
          ..add('expiresAt', expiresAt)
          ..add('token', token))
        .toString();
  }
}

class SessionOutputBuilder
    implements Builder<SessionOutput, SessionOutputBuilder> {
  _$SessionOutput? _$v;

  DateTime? _expiresAt;
  DateTime? get expiresAt => _$this._expiresAt;
  set expiresAt(DateTime? expiresAt) => _$this._expiresAt = expiresAt;

  String? _token;
  String? get token => _$this._token;
  set token(String? token) => _$this._token = token;

  SessionOutputBuilder() {
    SessionOutput._defaults(this);
  }

  SessionOutputBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _expiresAt = $v.expiresAt;
      _token = $v.token;
      _$v = null;
    }
    return this;
  }

  @override
  void replace(SessionOutput other) {
    _$v = other as _$SessionOutput;
  }

  @override
  void update(void Function(SessionOutputBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  SessionOutput build() => _build();

  _$SessionOutput _build() {
    final _$result = _$v ??
        _$SessionOutput._(
          expiresAt: BuiltValueNullFieldError.checkNotNull(
              expiresAt, r'SessionOutput', 'expiresAt'),
          token: BuiltValueNullFieldError.checkNotNull(
              token, r'SessionOutput', 'token'),
        );
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

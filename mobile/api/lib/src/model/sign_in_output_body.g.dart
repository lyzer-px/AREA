// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'sign_in_output_body.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

class _$SignInOutputBody extends SignInOutputBody {
  @override
  final SessionOutput? session;
  @override
  final UserOutput user;

  factory _$SignInOutputBody(
          [void Function(SignInOutputBodyBuilder)? updates]) =>
      (SignInOutputBodyBuilder()..update(updates))._build();

  _$SignInOutputBody._({this.session, required this.user}) : super._();
  @override
  SignInOutputBody rebuild(void Function(SignInOutputBodyBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  SignInOutputBodyBuilder toBuilder() =>
      SignInOutputBodyBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is SignInOutputBody &&
        session == other.session &&
        user == other.user;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, session.hashCode);
    _$hash = $jc(_$hash, user.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'SignInOutputBody')
          ..add('session', session)
          ..add('user', user))
        .toString();
  }
}

class SignInOutputBodyBuilder
    implements Builder<SignInOutputBody, SignInOutputBodyBuilder> {
  _$SignInOutputBody? _$v;

  SessionOutputBuilder? _session;
  SessionOutputBuilder get session =>
      _$this._session ??= SessionOutputBuilder();
  set session(SessionOutputBuilder? session) => _$this._session = session;

  UserOutputBuilder? _user;
  UserOutputBuilder get user => _$this._user ??= UserOutputBuilder();
  set user(UserOutputBuilder? user) => _$this._user = user;

  SignInOutputBodyBuilder() {
    SignInOutputBody._defaults(this);
  }

  SignInOutputBodyBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _session = $v.session?.toBuilder();
      _user = $v.user.toBuilder();
      _$v = null;
    }
    return this;
  }

  @override
  void replace(SignInOutputBody other) {
    _$v = other as _$SignInOutputBody;
  }

  @override
  void update(void Function(SignInOutputBodyBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  SignInOutputBody build() => _build();

  _$SignInOutputBody _build() {
    _$SignInOutputBody _$result;
    try {
      _$result = _$v ??
          _$SignInOutputBody._(
            session: _session?.build(),
            user: user.build(),
          );
    } catch (_) {
      late String _$failedField;
      try {
        _$failedField = 'session';
        _session?.build();
        _$failedField = 'user';
        user.build();
      } catch (e) {
        throw BuiltValueNestedFieldError(
            r'SignInOutputBody', _$failedField, e.toString());
      }
      rethrow;
    }
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

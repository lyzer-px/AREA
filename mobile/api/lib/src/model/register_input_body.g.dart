// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'register_input_body.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

class _$RegisterInputBody extends RegisterInputBody {
  @override
  final String email;
  @override
  final String password;
  @override
  final String username;

  factory _$RegisterInputBody(
          [void Function(RegisterInputBodyBuilder)? updates]) =>
      (RegisterInputBodyBuilder()..update(updates))._build();

  _$RegisterInputBody._(
      {required this.email, required this.password, required this.username})
      : super._();
  @override
  RegisterInputBody rebuild(void Function(RegisterInputBodyBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  RegisterInputBodyBuilder toBuilder() =>
      RegisterInputBodyBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is RegisterInputBody &&
        email == other.email &&
        password == other.password &&
        username == other.username;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, email.hashCode);
    _$hash = $jc(_$hash, password.hashCode);
    _$hash = $jc(_$hash, username.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'RegisterInputBody')
          ..add('email', email)
          ..add('password', password)
          ..add('username', username))
        .toString();
  }
}

class RegisterInputBodyBuilder
    implements Builder<RegisterInputBody, RegisterInputBodyBuilder> {
  _$RegisterInputBody? _$v;

  String? _email;
  String? get email => _$this._email;
  set email(String? email) => _$this._email = email;

  String? _password;
  String? get password => _$this._password;
  set password(String? password) => _$this._password = password;

  String? _username;
  String? get username => _$this._username;
  set username(String? username) => _$this._username = username;

  RegisterInputBodyBuilder() {
    RegisterInputBody._defaults(this);
  }

  RegisterInputBodyBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _email = $v.email;
      _password = $v.password;
      _username = $v.username;
      _$v = null;
    }
    return this;
  }

  @override
  void replace(RegisterInputBody other) {
    _$v = other as _$RegisterInputBody;
  }

  @override
  void update(void Function(RegisterInputBodyBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  RegisterInputBody build() => _build();

  _$RegisterInputBody _build() {
    final _$result = _$v ??
        _$RegisterInputBody._(
          email: BuiltValueNullFieldError.checkNotNull(
              email, r'RegisterInputBody', 'email'),
          password: BuiltValueNullFieldError.checkNotNull(
              password, r'RegisterInputBody', 'password'),
          username: BuiltValueNullFieldError.checkNotNull(
              username, r'RegisterInputBody', 'username'),
        );
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

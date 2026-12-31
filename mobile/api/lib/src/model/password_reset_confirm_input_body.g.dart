// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'password_reset_confirm_input_body.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

class _$PasswordResetConfirmInputBody extends PasswordResetConfirmInputBody {
  @override
  final String newPassword;
  @override
  final String token;

  factory _$PasswordResetConfirmInputBody(
          [void Function(PasswordResetConfirmInputBodyBuilder)? updates]) =>
      (PasswordResetConfirmInputBodyBuilder()..update(updates))._build();

  _$PasswordResetConfirmInputBody._(
      {required this.newPassword, required this.token})
      : super._();
  @override
  PasswordResetConfirmInputBody rebuild(
          void Function(PasswordResetConfirmInputBodyBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  PasswordResetConfirmInputBodyBuilder toBuilder() =>
      PasswordResetConfirmInputBodyBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is PasswordResetConfirmInputBody &&
        newPassword == other.newPassword &&
        token == other.token;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, newPassword.hashCode);
    _$hash = $jc(_$hash, token.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'PasswordResetConfirmInputBody')
          ..add('newPassword', newPassword)
          ..add('token', token))
        .toString();
  }
}

class PasswordResetConfirmInputBodyBuilder
    implements
        Builder<PasswordResetConfirmInputBody,
            PasswordResetConfirmInputBodyBuilder> {
  _$PasswordResetConfirmInputBody? _$v;

  String? _newPassword;
  String? get newPassword => _$this._newPassword;
  set newPassword(String? newPassword) => _$this._newPassword = newPassword;

  String? _token;
  String? get token => _$this._token;
  set token(String? token) => _$this._token = token;

  PasswordResetConfirmInputBodyBuilder() {
    PasswordResetConfirmInputBody._defaults(this);
  }

  PasswordResetConfirmInputBodyBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _newPassword = $v.newPassword;
      _token = $v.token;
      _$v = null;
    }
    return this;
  }

  @override
  void replace(PasswordResetConfirmInputBody other) {
    _$v = other as _$PasswordResetConfirmInputBody;
  }

  @override
  void update(void Function(PasswordResetConfirmInputBodyBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  PasswordResetConfirmInputBody build() => _build();

  _$PasswordResetConfirmInputBody _build() {
    final _$result = _$v ??
        _$PasswordResetConfirmInputBody._(
          newPassword: BuiltValueNullFieldError.checkNotNull(
              newPassword, r'PasswordResetConfirmInputBody', 'newPassword'),
          token: BuiltValueNullFieldError.checkNotNull(
              token, r'PasswordResetConfirmInputBody', 'token'),
        );
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'password_reset_input_body.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

class _$PasswordResetInputBody extends PasswordResetInputBody {
  @override
  final String email;

  factory _$PasswordResetInputBody(
          [void Function(PasswordResetInputBodyBuilder)? updates]) =>
      (PasswordResetInputBodyBuilder()..update(updates))._build();

  _$PasswordResetInputBody._({required this.email}) : super._();
  @override
  PasswordResetInputBody rebuild(
          void Function(PasswordResetInputBodyBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  PasswordResetInputBodyBuilder toBuilder() =>
      PasswordResetInputBodyBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is PasswordResetInputBody && email == other.email;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, email.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'PasswordResetInputBody')
          ..add('email', email))
        .toString();
  }
}

class PasswordResetInputBodyBuilder
    implements Builder<PasswordResetInputBody, PasswordResetInputBodyBuilder> {
  _$PasswordResetInputBody? _$v;

  String? _email;
  String? get email => _$this._email;
  set email(String? email) => _$this._email = email;

  PasswordResetInputBodyBuilder() {
    PasswordResetInputBody._defaults(this);
  }

  PasswordResetInputBodyBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _email = $v.email;
      _$v = null;
    }
    return this;
  }

  @override
  void replace(PasswordResetInputBody other) {
    _$v = other as _$PasswordResetInputBody;
  }

  @override
  void update(void Function(PasswordResetInputBodyBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  PasswordResetInputBody build() => _build();

  _$PasswordResetInputBody _build() {
    final _$result = _$v ??
        _$PasswordResetInputBody._(
          email: BuiltValueNullFieldError.checkNotNull(
              email, r'PasswordResetInputBody', 'email'),
        );
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

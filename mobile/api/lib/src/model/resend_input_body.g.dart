// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'resend_input_body.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

class _$ResendInputBody extends ResendInputBody {
  @override
  final String email;

  factory _$ResendInputBody([void Function(ResendInputBodyBuilder)? updates]) =>
      (ResendInputBodyBuilder()..update(updates))._build();

  _$ResendInputBody._({required this.email}) : super._();
  @override
  ResendInputBody rebuild(void Function(ResendInputBodyBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  ResendInputBodyBuilder toBuilder() => ResendInputBodyBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is ResendInputBody && email == other.email;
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
    return (newBuiltValueToStringHelper(r'ResendInputBody')
          ..add('email', email))
        .toString();
  }
}

class ResendInputBodyBuilder
    implements Builder<ResendInputBody, ResendInputBodyBuilder> {
  _$ResendInputBody? _$v;

  String? _email;
  String? get email => _$this._email;
  set email(String? email) => _$this._email = email;

  ResendInputBodyBuilder() {
    ResendInputBody._defaults(this);
  }

  ResendInputBodyBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _email = $v.email;
      _$v = null;
    }
    return this;
  }

  @override
  void replace(ResendInputBody other) {
    _$v = other as _$ResendInputBody;
  }

  @override
  void update(void Function(ResendInputBodyBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  ResendInputBody build() => _build();

  _$ResendInputBody _build() {
    final _$result = _$v ??
        _$ResendInputBody._(
          email: BuiltValueNullFieldError.checkNotNull(
              email, r'ResendInputBody', 'email'),
        );
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

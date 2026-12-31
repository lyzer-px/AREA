// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'confirm_input_body.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

class _$ConfirmInputBody extends ConfirmInputBody {
  @override
  final String token;

  factory _$ConfirmInputBody(
          [void Function(ConfirmInputBodyBuilder)? updates]) =>
      (ConfirmInputBodyBuilder()..update(updates))._build();

  _$ConfirmInputBody._({required this.token}) : super._();
  @override
  ConfirmInputBody rebuild(void Function(ConfirmInputBodyBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  ConfirmInputBodyBuilder toBuilder() =>
      ConfirmInputBodyBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is ConfirmInputBody && token == other.token;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, token.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'ConfirmInputBody')
          ..add('token', token))
        .toString();
  }
}

class ConfirmInputBodyBuilder
    implements Builder<ConfirmInputBody, ConfirmInputBodyBuilder> {
  _$ConfirmInputBody? _$v;

  String? _token;
  String? get token => _$this._token;
  set token(String? token) => _$this._token = token;

  ConfirmInputBodyBuilder() {
    ConfirmInputBody._defaults(this);
  }

  ConfirmInputBodyBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _token = $v.token;
      _$v = null;
    }
    return this;
  }

  @override
  void replace(ConfirmInputBody other) {
    _$v = other as _$ConfirmInputBody;
  }

  @override
  void update(void Function(ConfirmInputBodyBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  ConfirmInputBody build() => _build();

  _$ConfirmInputBody _build() {
    final _$result = _$v ??
        _$ConfirmInputBody._(
          token: BuiltValueNullFieldError.checkNotNull(
              token, r'ConfirmInputBody', 'token'),
        );
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

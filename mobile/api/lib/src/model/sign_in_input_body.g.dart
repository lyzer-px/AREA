// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'sign_in_input_body.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

const SignInInputBodyClientEnum _$signInInputBodyClientEnum_web =
    const SignInInputBodyClientEnum._('web');
const SignInInputBodyClientEnum _$signInInputBodyClientEnum_mobile =
    const SignInInputBodyClientEnum._('mobile');

SignInInputBodyClientEnum _$signInInputBodyClientEnumValueOf(String name) {
  switch (name) {
    case 'web':
      return _$signInInputBodyClientEnum_web;
    case 'mobile':
      return _$signInInputBodyClientEnum_mobile;
    default:
      throw ArgumentError(name);
  }
}

final BuiltSet<SignInInputBodyClientEnum> _$signInInputBodyClientEnumValues =
    BuiltSet<SignInInputBodyClientEnum>(const <SignInInputBodyClientEnum>[
  _$signInInputBodyClientEnum_web,
  _$signInInputBodyClientEnum_mobile,
]);

Serializer<SignInInputBodyClientEnum> _$signInInputBodyClientEnumSerializer =
    _$SignInInputBodyClientEnumSerializer();

class _$SignInInputBodyClientEnumSerializer
    implements PrimitiveSerializer<SignInInputBodyClientEnum> {
  static const Map<String, Object> _toWire = const <String, Object>{
    'web': 'web',
    'mobile': 'mobile',
  };
  static const Map<Object, String> _fromWire = const <Object, String>{
    'web': 'web',
    'mobile': 'mobile',
  };

  @override
  final Iterable<Type> types = const <Type>[SignInInputBodyClientEnum];
  @override
  final String wireName = 'SignInInputBodyClientEnum';

  @override
  Object serialize(Serializers serializers, SignInInputBodyClientEnum object,
          {FullType specifiedType = FullType.unspecified}) =>
      _toWire[object.name] ?? object.name;

  @override
  SignInInputBodyClientEnum deserialize(
          Serializers serializers, Object serialized,
          {FullType specifiedType = FullType.unspecified}) =>
      SignInInputBodyClientEnum.valueOf(
          _fromWire[serialized] ?? (serialized is String ? serialized : ''));
}

class _$SignInInputBody extends SignInInputBody {
  @override
  final SignInInputBodyClientEnum? client;
  @override
  final String password;
  @override
  final String username;

  factory _$SignInInputBody([void Function(SignInInputBodyBuilder)? updates]) =>
      (SignInInputBodyBuilder()..update(updates))._build();

  _$SignInInputBody._(
      {this.client, required this.password, required this.username})
      : super._();
  @override
  SignInInputBody rebuild(void Function(SignInInputBodyBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  SignInInputBodyBuilder toBuilder() => SignInInputBodyBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is SignInInputBody &&
        client == other.client &&
        password == other.password &&
        username == other.username;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, client.hashCode);
    _$hash = $jc(_$hash, password.hashCode);
    _$hash = $jc(_$hash, username.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'SignInInputBody')
          ..add('client', client)
          ..add('password', password)
          ..add('username', username))
        .toString();
  }
}

class SignInInputBodyBuilder
    implements Builder<SignInInputBody, SignInInputBodyBuilder> {
  _$SignInInputBody? _$v;

  SignInInputBodyClientEnum? _client;
  SignInInputBodyClientEnum? get client => _$this._client;
  set client(SignInInputBodyClientEnum? client) => _$this._client = client;

  String? _password;
  String? get password => _$this._password;
  set password(String? password) => _$this._password = password;

  String? _username;
  String? get username => _$this._username;
  set username(String? username) => _$this._username = username;

  SignInInputBodyBuilder() {
    SignInInputBody._defaults(this);
  }

  SignInInputBodyBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _client = $v.client;
      _password = $v.password;
      _username = $v.username;
      _$v = null;
    }
    return this;
  }

  @override
  void replace(SignInInputBody other) {
    _$v = other as _$SignInInputBody;
  }

  @override
  void update(void Function(SignInInputBodyBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  SignInInputBody build() => _build();

  _$SignInInputBody _build() {
    final _$result = _$v ??
        _$SignInInputBody._(
          client: client,
          password: BuiltValueNullFieldError.checkNotNull(
              password, r'SignInInputBody', 'password'),
          username: BuiltValueNullFieldError.checkNotNull(
              username, r'SignInInputBody', 'username'),
        );
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'user_output.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

const UserOutputLanguageEnum _$userOutputLanguageEnum_en =
    const UserOutputLanguageEnum._('en');
const UserOutputLanguageEnum _$userOutputLanguageEnum_fr =
    const UserOutputLanguageEnum._('fr');

UserOutputLanguageEnum _$userOutputLanguageEnumValueOf(String name) {
  switch (name) {
    case 'en':
      return _$userOutputLanguageEnum_en;
    case 'fr':
      return _$userOutputLanguageEnum_fr;
    default:
      throw ArgumentError(name);
  }
}

final BuiltSet<UserOutputLanguageEnum> _$userOutputLanguageEnumValues =
    BuiltSet<UserOutputLanguageEnum>(const <UserOutputLanguageEnum>[
  _$userOutputLanguageEnum_en,
  _$userOutputLanguageEnum_fr,
]);

const UserOutputRoleEnum _$userOutputRoleEnum_user =
    const UserOutputRoleEnum._('user');
const UserOutputRoleEnum _$userOutputRoleEnum_admin =
    const UserOutputRoleEnum._('admin');

UserOutputRoleEnum _$userOutputRoleEnumValueOf(String name) {
  switch (name) {
    case 'user':
      return _$userOutputRoleEnum_user;
    case 'admin':
      return _$userOutputRoleEnum_admin;
    default:
      throw ArgumentError(name);
  }
}

final BuiltSet<UserOutputRoleEnum> _$userOutputRoleEnumValues =
    BuiltSet<UserOutputRoleEnum>(const <UserOutputRoleEnum>[
  _$userOutputRoleEnum_user,
  _$userOutputRoleEnum_admin,
]);

Serializer<UserOutputLanguageEnum> _$userOutputLanguageEnumSerializer =
    _$UserOutputLanguageEnumSerializer();
Serializer<UserOutputRoleEnum> _$userOutputRoleEnumSerializer =
    _$UserOutputRoleEnumSerializer();

class _$UserOutputLanguageEnumSerializer
    implements PrimitiveSerializer<UserOutputLanguageEnum> {
  static const Map<String, Object> _toWire = const <String, Object>{
    'en': 'en',
    'fr': 'fr',
  };
  static const Map<Object, String> _fromWire = const <Object, String>{
    'en': 'en',
    'fr': 'fr',
  };

  @override
  final Iterable<Type> types = const <Type>[UserOutputLanguageEnum];
  @override
  final String wireName = 'UserOutputLanguageEnum';

  @override
  Object serialize(Serializers serializers, UserOutputLanguageEnum object,
          {FullType specifiedType = FullType.unspecified}) =>
      _toWire[object.name] ?? object.name;

  @override
  UserOutputLanguageEnum deserialize(Serializers serializers, Object serialized,
          {FullType specifiedType = FullType.unspecified}) =>
      UserOutputLanguageEnum.valueOf(
          _fromWire[serialized] ?? (serialized is String ? serialized : ''));
}

class _$UserOutputRoleEnumSerializer
    implements PrimitiveSerializer<UserOutputRoleEnum> {
  static const Map<String, Object> _toWire = const <String, Object>{
    'user': 'user',
    'admin': 'admin',
  };
  static const Map<Object, String> _fromWire = const <Object, String>{
    'user': 'user',
    'admin': 'admin',
  };

  @override
  final Iterable<Type> types = const <Type>[UserOutputRoleEnum];
  @override
  final String wireName = 'UserOutputRoleEnum';

  @override
  Object serialize(Serializers serializers, UserOutputRoleEnum object,
          {FullType specifiedType = FullType.unspecified}) =>
      _toWire[object.name] ?? object.name;

  @override
  UserOutputRoleEnum deserialize(Serializers serializers, Object serialized,
          {FullType specifiedType = FullType.unspecified}) =>
      UserOutputRoleEnum.valueOf(
          _fromWire[serialized] ?? (serialized is String ? serialized : ''));
}

class _$UserOutput extends UserOutput {
  @override
  final String id;
  @override
  final UserOutputLanguageEnum language;
  @override
  final UserOutputRoleEnum role;
  @override
  final String username;

  factory _$UserOutput([void Function(UserOutputBuilder)? updates]) =>
      (UserOutputBuilder()..update(updates))._build();

  _$UserOutput._(
      {required this.id,
      required this.language,
      required this.role,
      required this.username})
      : super._();
  @override
  UserOutput rebuild(void Function(UserOutputBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  UserOutputBuilder toBuilder() => UserOutputBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is UserOutput &&
        id == other.id &&
        language == other.language &&
        role == other.role &&
        username == other.username;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, id.hashCode);
    _$hash = $jc(_$hash, language.hashCode);
    _$hash = $jc(_$hash, role.hashCode);
    _$hash = $jc(_$hash, username.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'UserOutput')
          ..add('id', id)
          ..add('language', language)
          ..add('role', role)
          ..add('username', username))
        .toString();
  }
}

class UserOutputBuilder implements Builder<UserOutput, UserOutputBuilder> {
  _$UserOutput? _$v;

  String? _id;
  String? get id => _$this._id;
  set id(String? id) => _$this._id = id;

  UserOutputLanguageEnum? _language;
  UserOutputLanguageEnum? get language => _$this._language;
  set language(UserOutputLanguageEnum? language) => _$this._language = language;

  UserOutputRoleEnum? _role;
  UserOutputRoleEnum? get role => _$this._role;
  set role(UserOutputRoleEnum? role) => _$this._role = role;

  String? _username;
  String? get username => _$this._username;
  set username(String? username) => _$this._username = username;

  UserOutputBuilder() {
    UserOutput._defaults(this);
  }

  UserOutputBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _id = $v.id;
      _language = $v.language;
      _role = $v.role;
      _username = $v.username;
      _$v = null;
    }
    return this;
  }

  @override
  void replace(UserOutput other) {
    _$v = other as _$UserOutput;
  }

  @override
  void update(void Function(UserOutputBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  UserOutput build() => _build();

  _$UserOutput _build() {
    final _$result = _$v ??
        _$UserOutput._(
          id: BuiltValueNullFieldError.checkNotNull(id, r'UserOutput', 'id'),
          language: BuiltValueNullFieldError.checkNotNull(
              language, r'UserOutput', 'language'),
          role: BuiltValueNullFieldError.checkNotNull(
              role, r'UserOutput', 'role'),
          username: BuiltValueNullFieldError.checkNotNull(
              username, r'UserOutput', 'username'),
        );
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

//
// AUTO-GENERATED FILE, DO NOT MODIFY!
//

// ignore_for_file: unused_element
import 'package:built_collection/built_collection.dart';
import 'package:built_value/built_value.dart';
import 'package:built_value/serializer.dart';

part 'user_output.g.dart';

/// UserOutput
///
/// Properties:
/// * [id]
/// * [language]
/// * [role]
/// * [username]
@BuiltValue()
abstract class UserOutput implements Built<UserOutput, UserOutputBuilder> {
  @BuiltValueField(wireName: r'id')
  String get id;

  @BuiltValueField(wireName: r'language')
  UserOutputLanguageEnum get language;
  // enum languageEnum {  en,  fr,  };

  @BuiltValueField(wireName: r'role')
  UserOutputRoleEnum get role;
  // enum roleEnum {  user,  admin,  };

  @BuiltValueField(wireName: r'username')
  String get username;

  UserOutput._();

  factory UserOutput([void updates(UserOutputBuilder b)]) = _$UserOutput;

  @BuiltValueHook(initializeBuilder: true)
  static void _defaults(UserOutputBuilder b) => b;

  @BuiltValueSerializer(custom: true)
  static Serializer<UserOutput> get serializer => _$UserOutputSerializer();
}

class _$UserOutputSerializer implements PrimitiveSerializer<UserOutput> {
  @override
  final Iterable<Type> types = const [UserOutput, _$UserOutput];

  @override
  final String wireName = r'UserOutput';

  Iterable<Object?> _serializeProperties(
    Serializers serializers,
    UserOutput object, {
    FullType specifiedType = FullType.unspecified,
  }) sync* {
    yield r'id';
    yield serializers.serialize(
      object.id,
      specifiedType: const FullType(String),
    );
    yield r'language';
    yield serializers.serialize(
      object.language,
      specifiedType: const FullType(UserOutputLanguageEnum),
    );
    yield r'role';
    yield serializers.serialize(
      object.role,
      specifiedType: const FullType(UserOutputRoleEnum),
    );
    yield r'username';
    yield serializers.serialize(
      object.username,
      specifiedType: const FullType(String),
    );
  }

  @override
  Object serialize(
    Serializers serializers,
    UserOutput object, {
    FullType specifiedType = FullType.unspecified,
  }) {
    return _serializeProperties(serializers, object,
            specifiedType: specifiedType)
        .toList();
  }

  void _deserializeProperties(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
    required List<Object?> serializedList,
    required UserOutputBuilder result,
    required List<Object?> unhandled,
  }) {
    for (var i = 0; i < serializedList.length; i += 2) {
      final key = serializedList[i] as String;
      final value = serializedList[i + 1];
      switch (key) {
        case r'id':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.id = valueDes;
          break;
        case r'language':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(UserOutputLanguageEnum),
          ) as UserOutputLanguageEnum;
          result.language = valueDes;
          break;
        case r'role':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(UserOutputRoleEnum),
          ) as UserOutputRoleEnum;
          result.role = valueDes;
          break;
        case r'username':
          final valueDes = serializers.deserialize(
            value,
            specifiedType: const FullType(String),
          ) as String;
          result.username = valueDes;
          break;
        default:
          unhandled.add(key);
          unhandled.add(value);
          break;
      }
    }
  }

  @override
  UserOutput deserialize(
    Serializers serializers,
    Object serialized, {
    FullType specifiedType = FullType.unspecified,
  }) {
    final result = UserOutputBuilder();
    final serializedList = (serialized as Iterable<Object?>).toList();
    final unhandled = <Object?>[];
    _deserializeProperties(
      serializers,
      serialized,
      specifiedType: specifiedType,
      serializedList: serializedList,
      unhandled: unhandled,
      result: result,
    );
    return result.build();
  }
}

class UserOutputLanguageEnum extends EnumClass {
  @BuiltValueEnumConst(wireName: r'en')
  static const UserOutputLanguageEnum en = _$userOutputLanguageEnum_en;
  @BuiltValueEnumConst(wireName: r'fr')
  static const UserOutputLanguageEnum fr = _$userOutputLanguageEnum_fr;

  static Serializer<UserOutputLanguageEnum> get serializer =>
      _$userOutputLanguageEnumSerializer;

  const UserOutputLanguageEnum._(String name) : super(name);

  static BuiltSet<UserOutputLanguageEnum> get values =>
      _$userOutputLanguageEnumValues;
  static UserOutputLanguageEnum valueOf(String name) =>
      _$userOutputLanguageEnumValueOf(name);
}

class UserOutputRoleEnum extends EnumClass {
  @BuiltValueEnumConst(wireName: r'user')
  static const UserOutputRoleEnum user = _$userOutputRoleEnum_user;
  @BuiltValueEnumConst(wireName: r'admin')
  static const UserOutputRoleEnum admin = _$userOutputRoleEnum_admin;

  static Serializer<UserOutputRoleEnum> get serializer =>
      _$userOutputRoleEnumSerializer;

  const UserOutputRoleEnum._(String name) : super(name);

  static BuiltSet<UserOutputRoleEnum> get values => _$userOutputRoleEnumValues;
  static UserOutputRoleEnum valueOf(String name) =>
      _$userOutputRoleEnumValueOf(name);
}

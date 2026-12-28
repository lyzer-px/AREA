// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'test.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

class _$Test extends Test {
  @override
  final String? compareTo;
  @override
  final String operator_;
  @override
  final String value;

  factory _$Test([void Function(TestBuilder)? updates]) =>
      (TestBuilder()..update(updates))._build();

  _$Test._({this.compareTo, required this.operator_, required this.value})
      : super._();
  @override
  Test rebuild(void Function(TestBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  TestBuilder toBuilder() => TestBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is Test &&
        compareTo == other.compareTo &&
        operator_ == other.operator_ &&
        value == other.value;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, compareTo.hashCode);
    _$hash = $jc(_$hash, operator_.hashCode);
    _$hash = $jc(_$hash, value.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'Test')
          ..add('compareTo', compareTo)
          ..add('operator_', operator_)
          ..add('value', value))
        .toString();
  }
}

class TestBuilder implements Builder<Test, TestBuilder> {
  _$Test? _$v;

  String? _compareTo;
  String? get compareTo => _$this._compareTo;
  set compareTo(String? compareTo) => _$this._compareTo = compareTo;

  String? _operator_;
  String? get operator_ => _$this._operator_;
  set operator_(String? operator_) => _$this._operator_ = operator_;

  String? _value;
  String? get value => _$this._value;
  set value(String? value) => _$this._value = value;

  TestBuilder() {
    Test._defaults(this);
  }

  TestBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _compareTo = $v.compareTo;
      _operator_ = $v.operator_;
      _value = $v.value;
      _$v = null;
    }
    return this;
  }

  @override
  void replace(Test other) {
    _$v = other as _$Test;
  }

  @override
  void update(void Function(TestBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  Test build() => _build();

  _$Test _build() {
    final _$result = _$v ??
        _$Test._(
          compareTo: compareTo,
          operator_: BuiltValueNullFieldError.checkNotNull(
              operator_, r'Test', 'operator_'),
          value: BuiltValueNullFieldError.checkNotNull(value, r'Test', 'value'),
        );
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

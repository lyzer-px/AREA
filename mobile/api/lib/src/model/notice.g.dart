// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'notice.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

class _$Notice extends Notice {
  @override
  final String kind;
  @override
  final String? service;

  factory _$Notice([void Function(NoticeBuilder)? updates]) =>
      (NoticeBuilder()..update(updates))._build();

  _$Notice._({required this.kind, this.service}) : super._();
  @override
  Notice rebuild(void Function(NoticeBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  NoticeBuilder toBuilder() => NoticeBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is Notice && kind == other.kind && service == other.service;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, kind.hashCode);
    _$hash = $jc(_$hash, service.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'Notice')
          ..add('kind', kind)
          ..add('service', service))
        .toString();
  }
}

class NoticeBuilder implements Builder<Notice, NoticeBuilder> {
  _$Notice? _$v;

  String? _kind;
  String? get kind => _$this._kind;
  set kind(String? kind) => _$this._kind = kind;

  String? _service;
  String? get service => _$this._service;
  set service(String? service) => _$this._service = service;

  NoticeBuilder() {
    Notice._defaults(this);
  }

  NoticeBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _kind = $v.kind;
      _service = $v.service;
      _$v = null;
    }
    return this;
  }

  @override
  void replace(Notice other) {
    _$v = other as _$Notice;
  }

  @override
  void update(void Function(NoticeBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  Notice build() => _build();

  _$Notice _build() {
    final _$result = _$v ??
        _$Notice._(
          kind: BuiltValueNullFieldError.checkNotNull(kind, r'Notice', 'kind'),
          service: service,
        );
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

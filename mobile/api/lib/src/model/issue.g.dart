// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'issue.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

class _$Issue extends Issue {
  @override
  final String? error;
  @override
  final String? field;
  @override
  final String? key;
  @override
  final String? node;
  @override
  final String? reason;
  @override
  final String? service;

  factory _$Issue([void Function(IssueBuilder)? updates]) =>
      (IssueBuilder()..update(updates))._build();

  _$Issue._(
      {this.error, this.field, this.key, this.node, this.reason, this.service})
      : super._();
  @override
  Issue rebuild(void Function(IssueBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  IssueBuilder toBuilder() => IssueBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is Issue &&
        error == other.error &&
        field == other.field &&
        key == other.key &&
        node == other.node &&
        reason == other.reason &&
        service == other.service;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, error.hashCode);
    _$hash = $jc(_$hash, field.hashCode);
    _$hash = $jc(_$hash, key.hashCode);
    _$hash = $jc(_$hash, node.hashCode);
    _$hash = $jc(_$hash, reason.hashCode);
    _$hash = $jc(_$hash, service.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'Issue')
          ..add('error', error)
          ..add('field', field)
          ..add('key', key)
          ..add('node', node)
          ..add('reason', reason)
          ..add('service', service))
        .toString();
  }
}

class IssueBuilder implements Builder<Issue, IssueBuilder> {
  _$Issue? _$v;

  String? _error;
  String? get error => _$this._error;
  set error(String? error) => _$this._error = error;

  String? _field;
  String? get field => _$this._field;
  set field(String? field) => _$this._field = field;

  String? _key;
  String? get key => _$this._key;
  set key(String? key) => _$this._key = key;

  String? _node;
  String? get node => _$this._node;
  set node(String? node) => _$this._node = node;

  String? _reason;
  String? get reason => _$this._reason;
  set reason(String? reason) => _$this._reason = reason;

  String? _service;
  String? get service => _$this._service;
  set service(String? service) => _$this._service = service;

  IssueBuilder() {
    Issue._defaults(this);
  }

  IssueBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _error = $v.error;
      _field = $v.field;
      _key = $v.key;
      _node = $v.node;
      _reason = $v.reason;
      _service = $v.service;
      _$v = null;
    }
    return this;
  }

  @override
  void replace(Issue other) {
    _$v = other as _$Issue;
  }

  @override
  void update(void Function(IssueBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  Issue build() => _build();

  _$Issue _build() {
    final _$result = _$v ??
        _$Issue._(
          error: error,
          field: field,
          key: key,
          node: node,
          reason: reason,
          service: service,
        );
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

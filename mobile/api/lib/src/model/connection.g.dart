// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'connection.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

class _$Connection extends Connection {
  @override
  final String from;
  @override
  final String? output;
  @override
  final String to;

  factory _$Connection([void Function(ConnectionBuilder)? updates]) =>
      (ConnectionBuilder()..update(updates))._build();

  _$Connection._({required this.from, this.output, required this.to})
      : super._();
  @override
  Connection rebuild(void Function(ConnectionBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  ConnectionBuilder toBuilder() => ConnectionBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is Connection &&
        from == other.from &&
        output == other.output &&
        to == other.to;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, from.hashCode);
    _$hash = $jc(_$hash, output.hashCode);
    _$hash = $jc(_$hash, to.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'Connection')
          ..add('from', from)
          ..add('output', output)
          ..add('to', to))
        .toString();
  }
}

class ConnectionBuilder implements Builder<Connection, ConnectionBuilder> {
  _$Connection? _$v;

  String? _from;
  String? get from => _$this._from;
  set from(String? from) => _$this._from = from;

  String? _output;
  String? get output => _$this._output;
  set output(String? output) => _$this._output = output;

  String? _to;
  String? get to => _$this._to;
  set to(String? to) => _$this._to = to;

  ConnectionBuilder() {
    Connection._defaults(this);
  }

  ConnectionBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _from = $v.from;
      _output = $v.output;
      _to = $v.to;
      _$v = null;
    }
    return this;
  }

  @override
  void replace(Connection other) {
    _$v = other as _$Connection;
  }

  @override
  void update(void Function(ConnectionBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  Connection build() => _build();

  _$Connection _build() {
    final _$result = _$v ??
        _$Connection._(
          from: BuiltValueNullFieldError.checkNotNull(
              from, r'Connection', 'from'),
          output: output,
          to: BuiltValueNullFieldError.checkNotNull(to, r'Connection', 'to'),
        );
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

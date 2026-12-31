// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'list_services_output_body.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

class _$ListServicesOutputBody extends ListServicesOutputBody {
  @override
  final BuiltList<ServiceSummary>? services;

  factory _$ListServicesOutputBody(
          [void Function(ListServicesOutputBodyBuilder)? updates]) =>
      (ListServicesOutputBodyBuilder()..update(updates))._build();

  _$ListServicesOutputBody._({this.services}) : super._();
  @override
  ListServicesOutputBody rebuild(
          void Function(ListServicesOutputBodyBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  ListServicesOutputBodyBuilder toBuilder() =>
      ListServicesOutputBodyBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is ListServicesOutputBody && services == other.services;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, services.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'ListServicesOutputBody')
          ..add('services', services))
        .toString();
  }
}

class ListServicesOutputBodyBuilder
    implements Builder<ListServicesOutputBody, ListServicesOutputBodyBuilder> {
  _$ListServicesOutputBody? _$v;

  ListBuilder<ServiceSummary>? _services;
  ListBuilder<ServiceSummary> get services =>
      _$this._services ??= ListBuilder<ServiceSummary>();
  set services(ListBuilder<ServiceSummary>? services) =>
      _$this._services = services;

  ListServicesOutputBodyBuilder() {
    ListServicesOutputBody._defaults(this);
  }

  ListServicesOutputBodyBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _services = $v.services?.toBuilder();
      _$v = null;
    }
    return this;
  }

  @override
  void replace(ListServicesOutputBody other) {
    _$v = other as _$ListServicesOutputBody;
  }

  @override
  void update(void Function(ListServicesOutputBodyBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  ListServicesOutputBody build() => _build();

  _$ListServicesOutputBody _build() {
    _$ListServicesOutputBody _$result;
    try {
      _$result = _$v ??
          _$ListServicesOutputBody._(
            services: _services?.build(),
          );
    } catch (_) {
      late String _$failedField;
      try {
        _$failedField = 'services';
        _services?.build();
      } catch (e) {
        throw BuiltValueNestedFieldError(
            r'ListServicesOutputBody', _$failedField, e.toString());
      }
      rethrow;
    }
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

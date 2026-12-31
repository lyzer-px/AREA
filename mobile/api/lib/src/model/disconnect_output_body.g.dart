// GENERATED CODE - DO NOT MODIFY BY HAND

part of 'disconnect_output_body.dart';

// **************************************************************************
// BuiltValueGenerator
// **************************************************************************

class _$DisconnectOutputBody extends DisconnectOutputBody {
  @override
  final BuiltList<DisabledWorkflow>? disabledWorkflows;
  @override
  final bool disconnected;
  @override
  final bool revokeFailed;
  @override
  final String service;

  factory _$DisconnectOutputBody(
          [void Function(DisconnectOutputBodyBuilder)? updates]) =>
      (DisconnectOutputBodyBuilder()..update(updates))._build();

  _$DisconnectOutputBody._(
      {this.disabledWorkflows,
      required this.disconnected,
      required this.revokeFailed,
      required this.service})
      : super._();
  @override
  DisconnectOutputBody rebuild(
          void Function(DisconnectOutputBodyBuilder) updates) =>
      (toBuilder()..update(updates)).build();

  @override
  DisconnectOutputBodyBuilder toBuilder() =>
      DisconnectOutputBodyBuilder()..replace(this);

  @override
  bool operator ==(Object other) {
    if (identical(other, this)) return true;
    return other is DisconnectOutputBody &&
        disabledWorkflows == other.disabledWorkflows &&
        disconnected == other.disconnected &&
        revokeFailed == other.revokeFailed &&
        service == other.service;
  }

  @override
  int get hashCode {
    var _$hash = 0;
    _$hash = $jc(_$hash, disabledWorkflows.hashCode);
    _$hash = $jc(_$hash, disconnected.hashCode);
    _$hash = $jc(_$hash, revokeFailed.hashCode);
    _$hash = $jc(_$hash, service.hashCode);
    _$hash = $jf(_$hash);
    return _$hash;
  }

  @override
  String toString() {
    return (newBuiltValueToStringHelper(r'DisconnectOutputBody')
          ..add('disabledWorkflows', disabledWorkflows)
          ..add('disconnected', disconnected)
          ..add('revokeFailed', revokeFailed)
          ..add('service', service))
        .toString();
  }
}

class DisconnectOutputBodyBuilder
    implements Builder<DisconnectOutputBody, DisconnectOutputBodyBuilder> {
  _$DisconnectOutputBody? _$v;

  ListBuilder<DisabledWorkflow>? _disabledWorkflows;
  ListBuilder<DisabledWorkflow> get disabledWorkflows =>
      _$this._disabledWorkflows ??= ListBuilder<DisabledWorkflow>();
  set disabledWorkflows(ListBuilder<DisabledWorkflow>? disabledWorkflows) =>
      _$this._disabledWorkflows = disabledWorkflows;

  bool? _disconnected;
  bool? get disconnected => _$this._disconnected;
  set disconnected(bool? disconnected) => _$this._disconnected = disconnected;

  bool? _revokeFailed;
  bool? get revokeFailed => _$this._revokeFailed;
  set revokeFailed(bool? revokeFailed) => _$this._revokeFailed = revokeFailed;

  String? _service;
  String? get service => _$this._service;
  set service(String? service) => _$this._service = service;

  DisconnectOutputBodyBuilder() {
    DisconnectOutputBody._defaults(this);
  }

  DisconnectOutputBodyBuilder get _$this {
    final $v = _$v;
    if ($v != null) {
      _disabledWorkflows = $v.disabledWorkflows?.toBuilder();
      _disconnected = $v.disconnected;
      _revokeFailed = $v.revokeFailed;
      _service = $v.service;
      _$v = null;
    }
    return this;
  }

  @override
  void replace(DisconnectOutputBody other) {
    _$v = other as _$DisconnectOutputBody;
  }

  @override
  void update(void Function(DisconnectOutputBodyBuilder)? updates) {
    if (updates != null) updates(this);
  }

  @override
  DisconnectOutputBody build() => _build();

  _$DisconnectOutputBody _build() {
    _$DisconnectOutputBody _$result;
    try {
      _$result = _$v ??
          _$DisconnectOutputBody._(
            disabledWorkflows: _disabledWorkflows?.build(),
            disconnected: BuiltValueNullFieldError.checkNotNull(
                disconnected, r'DisconnectOutputBody', 'disconnected'),
            revokeFailed: BuiltValueNullFieldError.checkNotNull(
                revokeFailed, r'DisconnectOutputBody', 'revokeFailed'),
            service: BuiltValueNullFieldError.checkNotNull(
                service, r'DisconnectOutputBody', 'service'),
          );
    } catch (_) {
      late String _$failedField;
      try {
        _$failedField = 'disabledWorkflows';
        _disabledWorkflows?.build();
      } catch (e) {
        throw BuiltValueNestedFieldError(
            r'DisconnectOutputBody', _$failedField, e.toString());
      }
      rethrow;
    }
    replace(_$result);
    return _$result;
  }
}

// ignore_for_file: deprecated_member_use_from_same_package,type=lint

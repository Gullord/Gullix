// This is a generated file - do not edit.
//
// Generated from core_grpc/core_api.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports
// ignore_for_file: unused_import

import 'dart:convert' as $convert;
import 'dart:core' as $core;
import 'dart:typed_data' as $typed_data;

@$core.Deprecated('Use infoDTODescriptor instead')
const InfoDTO$json = {
  '1': 'InfoDTO',
  '2': [
    {'1': 'Name', '3': 1, '4': 1, '5': 9, '10': 'Name'},
    {'1': 'Status', '3': 2, '4': 1, '5': 9, '10': 'Status'},
    {'1': 'MasterName', '3': 3, '4': 1, '5': 9, '10': 'MasterName'},
    {'1': 'Addr', '3': 4, '4': 1, '5': 9, '10': 'Addr'},
    {'1': 'TunAddr', '3': 5, '4': 1, '5': 9, '10': 'TunAddr'},
    {'1': 'ConnectTime', '3': 6, '4': 1, '5': 9, '10': 'ConnectTime'},
    {'1': 'ActiveTime', '3': 7, '4': 1, '5': 9, '10': 'ActiveTime'},
    {'1': 'ForwardNum', '3': 8, '4': 1, '5': 5, '10': 'ForwardNum'},
    {'1': 'PublicKey', '3': 9, '4': 1, '5': 9, '10': 'PublicKey'},
  ],
};

/// Descriptor for `InfoDTO`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List infoDTODescriptor = $convert.base64Decode(
    'CgdJbmZvRFRPEhIKBE5hbWUYASABKAlSBE5hbWUSFgoGU3RhdHVzGAIgASgJUgZTdGF0dXMSHg'
    'oKTWFzdGVyTmFtZRgDIAEoCVIKTWFzdGVyTmFtZRISCgRBZGRyGAQgASgJUgRBZGRyEhgKB1R1'
    'bkFkZHIYBSABKAlSB1R1bkFkZHISIAoLQ29ubmVjdFRpbWUYBiABKAlSC0Nvbm5lY3RUaW1lEh'
    '4KCkFjdGl2ZVRpbWUYByABKAlSCkFjdGl2ZVRpbWUSHgoKRm9yd2FyZE51bRgIIAEoBVIKRm9y'
    'd2FyZE51bRIcCglQdWJsaWNLZXkYCSABKAlSCVB1YmxpY0tleQ==');

@$core.Deprecated('Use forwardDTODescriptor instead')
const ForwardDTO$json = {
  '1': 'ForwardDTO',
  '2': [
    {'1': 'Name', '3': 1, '4': 1, '5': 9, '10': 'Name'},
    {'1': 'Notice', '3': 2, '4': 1, '5': 9, '10': 'Notice'},
    {'1': 'Master', '3': 3, '4': 1, '5': 8, '10': 'Master'},
    {'1': 'TargetName', '3': 4, '4': 1, '5': 9, '10': 'TargetName'},
    {'1': 'LAddr', '3': 5, '4': 1, '5': 9, '10': 'LAddr'},
    {'1': 'RAddr', '3': 6, '4': 1, '5': 9, '10': 'RAddr'},
    {'1': 'Proto', '3': 7, '4': 1, '5': 9, '10': 'Proto'},
    {'1': 'TargetPublicKey', '3': 8, '4': 1, '5': 9, '10': 'TargetPublicKey'},
  ],
};

/// Descriptor for `ForwardDTO`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List forwardDTODescriptor = $convert.base64Decode(
    'CgpGb3J3YXJkRFRPEhIKBE5hbWUYASABKAlSBE5hbWUSFgoGTm90aWNlGAIgASgJUgZOb3RpY2'
    'USFgoGTWFzdGVyGAMgASgIUgZNYXN0ZXISHgoKVGFyZ2V0TmFtZRgEIAEoCVIKVGFyZ2V0TmFt'
    'ZRIUCgVMQWRkchgFIAEoCVIFTEFkZHISFAoFUkFkZHIYBiABKAlSBVJBZGRyEhQKBVByb3RvGA'
    'cgASgJUgVQcm90bxIoCg9UYXJnZXRQdWJsaWNLZXkYCCABKAlSD1RhcmdldFB1YmxpY0tleQ==');

@$core.Deprecated('Use appConfigDTODescriptor instead')
const AppConfigDTO$json = {
  '1': 'AppConfigDTO',
  '2': [
    {'1': 'PublicKey', '3': 1, '4': 1, '5': 9, '10': 'PublicKey'},
    {'1': 'PassKey', '3': 2, '4': 1, '5': 9, '10': 'PassKey'},
    {'1': 'DaemonAddr', '3': 3, '4': 1, '5': 9, '10': 'DaemonAddr'},
    {'1': 'ListenPort', '3': 4, '4': 1, '5': 9, '10': 'ListenPort'},
    {'1': 'Name', '3': 5, '4': 1, '5': 9, '10': 'Name'},
    {'1': 'ForwardOn', '3': 6, '4': 1, '5': 8, '10': 'ForwardOn'},
    {'1': 'ForwardPath', '3': 7, '4': 1, '5': 9, '10': 'ForwardPath'},
    {'1': 'TunOn', '3': 8, '4': 1, '5': 8, '10': 'TunOn'},
    {'1': 'AutoForward', '3': 9, '4': 1, '5': 8, '10': 'AutoForward'},
    {'1': 'IPPool', '3': 10, '4': 1, '5': 9, '10': 'IPPool'},
    {'1': 'Gateway', '3': 11, '4': 1, '5': 9, '10': 'Gateway'},
    {'1': 'CopyNetWork', '3': 12, '4': 1, '5': 8, '10': 'CopyNetWork'},
    {'1': 'FirstTime', '3': 13, '4': 1, '5': 8, '10': 'FirstTime'},
    {'1': 'WhiteListMode', '3': 14, '4': 1, '5': 8, '10': 'WhiteListMode'},
    {
      '1': 'Whitelist',
      '3': 15,
      '4': 3,
      '5': 11,
      '6': '.JettyNat.AppConfigDTO.WhitelistEntry',
      '10': 'Whitelist'
    },
  ],
  '3': [AppConfigDTO_WhitelistEntry$json],
};

@$core.Deprecated('Use appConfigDTODescriptor instead')
const AppConfigDTO_WhitelistEntry$json = {
  '1': 'WhitelistEntry',
  '2': [
    {'1': 'key', '3': 1, '4': 1, '5': 9, '10': 'key'},
    {'1': 'value', '3': 2, '4': 1, '5': 9, '10': 'value'},
  ],
  '7': {'7': true},
};

/// Descriptor for `AppConfigDTO`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List appConfigDTODescriptor = $convert.base64Decode(
    'CgxBcHBDb25maWdEVE8SHAoJUHVibGljS2V5GAEgASgJUglQdWJsaWNLZXkSGAoHUGFzc0tleR'
    'gCIAEoCVIHUGFzc0tleRIeCgpEYWVtb25BZGRyGAMgASgJUgpEYWVtb25BZGRyEh4KCkxpc3Rl'
    'blBvcnQYBCABKAlSCkxpc3RlblBvcnQSEgoETmFtZRgFIAEoCVIETmFtZRIcCglGb3J3YXJkT2'
    '4YBiABKAhSCUZvcndhcmRPbhIgCgtGb3J3YXJkUGF0aBgHIAEoCVILRm9yd2FyZFBhdGgSFAoF'
    'VHVuT24YCCABKAhSBVR1bk9uEiAKC0F1dG9Gb3J3YXJkGAkgASgIUgtBdXRvRm9yd2FyZBIWCg'
    'ZJUFBvb2wYCiABKAlSBklQUG9vbBIYCgdHYXRld2F5GAsgASgJUgdHYXRld2F5EiAKC0NvcHlO'
    'ZXRXb3JrGAwgASgIUgtDb3B5TmV0V29yaxIcCglGaXJzdFRpbWUYDSABKAhSCUZpcnN0VGltZR'
    'IkCg1XaGl0ZUxpc3RNb2RlGA4gASgIUg1XaGl0ZUxpc3RNb2RlEkMKCVdoaXRlbGlzdBgPIAMo'
    'CzIlLkpldHR5TmF0LkFwcENvbmZpZ0RUTy5XaGl0ZWxpc3RFbnRyeVIJV2hpdGVsaXN0GjwKDl'
    'doaXRlbGlzdEVudHJ5EhAKA2tleRgBIAEoCVIDa2V5EhQKBXZhbHVlGAIgASgJUgV2YWx1ZToC'
    'OAE=');

@$core.Deprecated('Use forwardServerDTODescriptor instead')
const ForwardServerDTO$json = {
  '1': 'ForwardServerDTO',
  '2': [
    {'1': 'Name', '3': 1, '4': 1, '5': 9, '10': 'Name'},
    {'1': 'LAddr', '3': 2, '4': 1, '5': 9, '10': 'LAddr'},
    {'1': 'Proto', '3': 3, '4': 1, '5': 9, '10': 'Proto'},
    {'1': 'Notice', '3': 4, '4': 1, '5': 9, '10': 'Notice'},
  ],
};

/// Descriptor for `ForwardServerDTO`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List forwardServerDTODescriptor = $convert.base64Decode(
    'ChBGb3J3YXJkU2VydmVyRFRPEhIKBE5hbWUYASABKAlSBE5hbWUSFAoFTEFkZHIYAiABKAlSBU'
    'xBZGRyEhQKBVByb3RvGAMgASgJUgVQcm90bxIWCgZOb3RpY2UYBCABKAlSBk5vdGljZQ==');

@$core.Deprecated('Use baseResponseDescriptor instead')
const BaseResponse$json = {
  '1': 'BaseResponse',
  '2': [
    {'1': 'Success', '3': 1, '4': 1, '5': 8, '10': 'Success'},
    {'1': 'Message', '3': 2, '4': 1, '5': 9, '10': 'Message'},
  ],
};

/// Descriptor for `BaseResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List baseResponseDescriptor = $convert.base64Decode(
    'CgxCYXNlUmVzcG9uc2USGAoHU3VjY2VzcxgBIAEoCFIHU3VjY2VzcxIYCgdNZXNzYWdlGAIgAS'
    'gJUgdNZXNzYWdl');

@$core.Deprecated('Use coreMsgDescriptor instead')
const CoreMsg$json = {
  '1': 'CoreMsg',
  '2': [
    {'1': 'Level', '3': 1, '4': 1, '5': 5, '10': 'Level'},
    {'1': 'Message', '3': 2, '4': 1, '5': 9, '10': 'Message'},
  ],
};

/// Descriptor for `CoreMsg`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List coreMsgDescriptor = $convert.base64Decode(
    'CgdDb3JlTXNnEhQKBUxldmVsGAEgASgFUgVMZXZlbBIYCgdNZXNzYWdlGAIgASgJUgdNZXNzYW'
    'dl');

@$core.Deprecated('Use nullRequestDescriptor instead')
const NullRequest$json = {
  '1': 'NullRequest',
};

/// Descriptor for `NullRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List nullRequestDescriptor =
    $convert.base64Decode('CgtOdWxsUmVxdWVzdA==');

@$core.Deprecated('Use getAllConnectionsRequestDescriptor instead')
const GetAllConnectionsRequest$json = {
  '1': 'GetAllConnectionsRequest',
};

/// Descriptor for `GetAllConnectionsRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getAllConnectionsRequestDescriptor =
    $convert.base64Decode('ChhHZXRBbGxDb25uZWN0aW9uc1JlcXVlc3Q=');

@$core.Deprecated('Use getAllConnectionsResponseDescriptor instead')
const GetAllConnectionsResponse$json = {
  '1': 'GetAllConnectionsResponse',
  '2': [
    {
      '1': 'list',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.JettyNat.InfoDTO',
      '10': 'list'
    },
    {'1': 'total', '3': 2, '4': 1, '5': 5, '10': 'total'},
  ],
};

/// Descriptor for `GetAllConnectionsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getAllConnectionsResponseDescriptor =
    $convert.base64Decode(
        'ChlHZXRBbGxDb25uZWN0aW9uc1Jlc3BvbnNlEiUKBGxpc3QYASADKAsyES5KZXR0eU5hdC5Jbm'
        'ZvRFRPUgRsaXN0EhQKBXRvdGFsGAIgASgFUgV0b3RhbA==');

@$core.Deprecated('Use getOnForwardServersRequestDescriptor instead')
const GetOnForwardServersRequest$json = {
  '1': 'GetOnForwardServersRequest',
};

/// Descriptor for `GetOnForwardServersRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getOnForwardServersRequestDescriptor =
    $convert.base64Decode('ChpHZXRPbkZvcndhcmRTZXJ2ZXJzUmVxdWVzdA==');

@$core.Deprecated('Use getOnForwardServersResponseDescriptor instead')
const GetOnForwardServersResponse$json = {
  '1': 'GetOnForwardServersResponse',
  '2': [
    {
      '1': 'list',
      '3': 1,
      '4': 3,
      '5': 11,
      '6': '.JettyNat.ForwardDTO',
      '10': 'list'
    },
    {'1': 'total', '3': 2, '4': 1, '5': 5, '10': 'total'},
  ],
};

/// Descriptor for `GetOnForwardServersResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getOnForwardServersResponseDescriptor =
    $convert.base64Decode(
        'ChtHZXRPbkZvcndhcmRTZXJ2ZXJzUmVzcG9uc2USKAoEbGlzdBgBIAMoCzIULkpldHR5TmF0Lk'
        'ZvcndhcmREVE9SBGxpc3QSFAoFdG90YWwYAiABKAVSBXRvdGFs');

@$core.Deprecated('Use getCoreConfigRequestDescriptor instead')
const GetCoreConfigRequest$json = {
  '1': 'GetCoreConfigRequest',
};

/// Descriptor for `GetCoreConfigRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getCoreConfigRequestDescriptor =
    $convert.base64Decode('ChRHZXRDb3JlQ29uZmlnUmVxdWVzdA==');

@$core.Deprecated('Use getCoreConfigResponseDescriptor instead')
const GetCoreConfigResponse$json = {
  '1': 'GetCoreConfigResponse',
  '2': [
    {'1': 'Success', '3': 1, '4': 1, '5': 8, '10': 'Success'},
    {
      '1': 'data',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.JettyNat.AppConfigDTO',
      '10': 'data'
    },
  ],
};

/// Descriptor for `GetCoreConfigResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getCoreConfigResponseDescriptor = $convert.base64Decode(
    'ChVHZXRDb3JlQ29uZmlnUmVzcG9uc2USGAoHU3VjY2VzcxgBIAEoCFIHU3VjY2VzcxIqCgRkYX'
    'RhGAIgASgLMhYuSmV0dHlOYXQuQXBwQ29uZmlnRFRPUgRkYXRh');

@$core.Deprecated('Use updateConfigRequestDescriptor instead')
const UpdateConfigRequest$json = {
  '1': 'UpdateConfigRequest',
  '2': [
    {
      '1': 'data',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.JettyNat.AppConfigDTO',
      '10': 'data'
    },
  ],
};

/// Descriptor for `UpdateConfigRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List updateConfigRequestDescriptor = $convert.base64Decode(
    'ChNVcGRhdGVDb25maWdSZXF1ZXN0EioKBGRhdGEYASABKAsyFi5KZXR0eU5hdC5BcHBDb25maW'
    'dEVE9SBGRhdGE=');

@$core.Deprecated('Use getInfoByNameRequestDescriptor instead')
const GetInfoByNameRequest$json = {
  '1': 'GetInfoByNameRequest',
  '2': [
    {'1': 'Name', '3': 1, '4': 1, '5': 9, '10': 'Name'},
  ],
};

/// Descriptor for `GetInfoByNameRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getInfoByNameRequestDescriptor = $convert
    .base64Decode('ChRHZXRJbmZvQnlOYW1lUmVxdWVzdBISCgROYW1lGAEgASgJUgROYW1l');

@$core.Deprecated('Use getInfoByNameResponseDescriptor instead')
const GetInfoByNameResponse$json = {
  '1': 'GetInfoByNameResponse',
  '2': [
    {'1': 'Success', '3': 1, '4': 1, '5': 8, '10': 'Success'},
    {
      '1': 'data',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.JettyNat.InfoDTO',
      '10': 'data'
    },
  ],
};

/// Descriptor for `GetInfoByNameResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getInfoByNameResponseDescriptor = $convert.base64Decode(
    'ChVHZXRJbmZvQnlOYW1lUmVzcG9uc2USGAoHU3VjY2VzcxgBIAEoCFIHU3VjY2VzcxIlCgRkYX'
    'RhGAIgASgLMhEuSmV0dHlOYXQuSW5mb0RUT1IEZGF0YQ==');

@$core.Deprecated('Use getInfoConnectionsResponseDescriptor instead')
const GetInfoConnectionsResponse$json = {
  '1': 'GetInfoConnectionsResponse',
  '2': [
    {'1': 'Success', '3': 1, '4': 1, '5': 8, '10': 'Success'},
    {'1': 'list', '3': 2, '4': 3, '5': 9, '10': 'list'},
  ],
};

/// Descriptor for `GetInfoConnectionsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getInfoConnectionsResponseDescriptor =
    $convert.base64Decode(
        'ChpHZXRJbmZvQ29ubmVjdGlvbnNSZXNwb25zZRIYCgdTdWNjZXNzGAEgASgIUgdTdWNjZXNzEh'
        'IKBGxpc3QYAiADKAlSBGxpc3Q=');

@$core.Deprecated('Use getInfoForwardsResponseDescriptor instead')
const GetInfoForwardsResponse$json = {
  '1': 'GetInfoForwardsResponse',
  '2': [
    {'1': 'Success', '3': 1, '4': 1, '5': 8, '10': 'Success'},
    {
      '1': 'list',
      '3': 2,
      '4': 3,
      '5': 11,
      '6': '.JettyNat.ForwardServerDTO',
      '10': 'list'
    },
  ],
};

/// Descriptor for `GetInfoForwardsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getInfoForwardsResponseDescriptor =
    $convert.base64Decode(
        'ChdHZXRJbmZvRm9yd2FyZHNSZXNwb25zZRIYCgdTdWNjZXNzGAEgASgIUgdTdWNjZXNzEi4KBG'
        'xpc3QYAiADKAsyGi5KZXR0eU5hdC5Gb3J3YXJkU2VydmVyRFRPUgRsaXN0');

@$core.Deprecated('Use getInfoOnForwardsResponseDescriptor instead')
const GetInfoOnForwardsResponse$json = {
  '1': 'GetInfoOnForwardsResponse',
  '2': [
    {'1': 'Success', '3': 1, '4': 1, '5': 8, '10': 'Success'},
    {
      '1': 'list',
      '3': 2,
      '4': 3,
      '5': 11,
      '6': '.JettyNat.ForwardDTO',
      '10': 'list'
    },
  ],
};

/// Descriptor for `GetInfoOnForwardsResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getInfoOnForwardsResponseDescriptor =
    $convert.base64Decode(
        'ChlHZXRJbmZvT25Gb3J3YXJkc1Jlc3BvbnNlEhgKB1N1Y2Nlc3MYASABKAhSB1N1Y2Nlc3MSKA'
        'oEbGlzdBgCIAMoCzIULkpldHR5TmF0LkZvcndhcmREVE9SBGxpc3Q=');

@$core.Deprecated('Use setNewForwardRequestDescriptor instead')
const SetNewForwardRequest$json = {
  '1': 'SetNewForwardRequest',
  '2': [
    {'1': 'IP', '3': 1, '4': 1, '5': 9, '10': 'IP'},
    {'1': 'Proto', '3': 2, '4': 1, '5': 9, '10': 'Proto'},
    {'1': 'Ports', '3': 3, '4': 3, '5': 9, '10': 'Ports'},
    {'1': 'Notice', '3': 4, '4': 1, '5': 9, '10': 'Notice'},
  ],
};

/// Descriptor for `SetNewForwardRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List setNewForwardRequestDescriptor = $convert.base64Decode(
    'ChRTZXROZXdGb3J3YXJkUmVxdWVzdBIOCgJJUBgBIAEoCVICSVASFAoFUHJvdG8YAiABKAlSBV'
    'Byb3RvEhQKBVBvcnRzGAMgAygJUgVQb3J0cxIWCgZOb3RpY2UYBCABKAlSBk5vdGljZQ==');

@$core.Deprecated('Use stopOnForwardServerRequestDescriptor instead')
const StopOnForwardServerRequest$json = {
  '1': 'StopOnForwardServerRequest',
  '2': [
    {'1': 'InfoName', '3': 1, '4': 1, '5': 9, '10': 'InfoName'},
    {'1': 'ForwardName', '3': 2, '4': 1, '5': 9, '10': 'ForwardName'},
  ],
};

/// Descriptor for `StopOnForwardServerRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List stopOnForwardServerRequestDescriptor =
    $convert.base64Decode(
        'ChpTdG9wT25Gb3J3YXJkU2VydmVyUmVxdWVzdBIaCghJbmZvTmFtZRgBIAEoCVIISW5mb05hbW'
        'USIAoLRm9yd2FyZE5hbWUYAiABKAlSC0ZvcndhcmROYW1l');

@$core.Deprecated('Use deleteForwardServerRequestDescriptor instead')
const DeleteForwardServerRequest$json = {
  '1': 'DeleteForwardServerRequest',
  '2': [
    {'1': 'ForwardName', '3': 1, '4': 3, '5': 9, '10': 'ForwardName'},
  ],
};

/// Descriptor for `DeleteForwardServerRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List deleteForwardServerRequestDescriptor =
    $convert.base64Decode(
        'ChpEZWxldGVGb3J3YXJkU2VydmVyUmVxdWVzdBIgCgtGb3J3YXJkTmFtZRgBIAMoCVILRm9yd2'
        'FyZE5hbWU=');

@$core.Deprecated('Use directConnectRequestDescriptor instead')
const DirectConnectRequest$json = {
  '1': 'DirectConnectRequest',
  '2': [
    {'1': 'Addr', '3': 1, '4': 1, '5': 9, '10': 'Addr'},
  ],
};

/// Descriptor for `DirectConnectRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List directConnectRequestDescriptor = $convert
    .base64Decode('ChREaXJlY3RDb25uZWN0UmVxdWVzdBISCgRBZGRyGAEgASgJUgRBZGRy');

@$core.Deprecated('Use jettyConnectRequestDescriptor instead')
const JettyConnectRequest$json = {
  '1': 'JettyConnectRequest',
  '2': [
    {'1': 'From', '3': 1, '4': 1, '5': 9, '10': 'From'},
    {'1': 'Target', '3': 2, '4': 1, '5': 9, '10': 'Target'},
  ],
};

/// Descriptor for `JettyConnectRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List jettyConnectRequestDescriptor = $convert.base64Decode(
    'ChNKZXR0eUNvbm5lY3RSZXF1ZXN0EhIKBEZyb20YASABKAlSBEZyb20SFgoGVGFyZ2V0GAIgAS'
    'gJUgZUYXJnZXQ=');

@$core.Deprecated('Use subscribeConnectRequestDescriptor instead')
const SubscribeConnectRequest$json = {
  '1': 'SubscribeConnectRequest',
};

/// Descriptor for `SubscribeConnectRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List subscribeConnectRequestDescriptor =
    $convert.base64Decode('ChdTdWJzY3JpYmVDb25uZWN0UmVxdWVzdA==');

@$core.Deprecated('Use infoConnectedDescriptor instead')
const InfoConnected$json = {
  '1': 'InfoConnected',
  '2': [
    {'1': 'IsConnect', '3': 2, '4': 1, '5': 8, '10': 'IsConnect'},
    {
      '1': 'info',
      '3': 1,
      '4': 1,
      '5': 11,
      '6': '.JettyNat.InfoDTO',
      '10': 'info'
    },
  ],
};

/// Descriptor for `InfoConnected`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List infoConnectedDescriptor = $convert.base64Decode(
    'Cg1JbmZvQ29ubmVjdGVkEhwKCUlzQ29ubmVjdBgCIAEoCFIJSXNDb25uZWN0EiUKBGluZm8YAS'
    'ABKAsyES5KZXR0eU5hdC5JbmZvRFRPUgRpbmZv');

@$core.Deprecated('Use newForwardMsgDescriptor instead')
const NewForwardMsg$json = {
  '1': 'NewForwardMsg',
  '2': [
    {'1': 'IsStart', '3': 1, '4': 1, '5': 8, '10': 'IsStart'},
    {
      '1': 'forward',
      '3': 2,
      '4': 1,
      '5': 11,
      '6': '.JettyNat.ForwardDTO',
      '10': 'forward'
    },
  ],
};

/// Descriptor for `NewForwardMsg`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List newForwardMsgDescriptor = $convert.base64Decode(
    'Cg1OZXdGb3J3YXJkTXNnEhgKB0lzU3RhcnQYASABKAhSB0lzU3RhcnQSLgoHZm9yd2FyZBgCIA'
    'EoCzIULkpldHR5TmF0LkZvcndhcmREVE9SB2ZvcndhcmQ=');

@$core.Deprecated('Use currentSpeedMsgDescriptor instead')
const CurrentSpeedMsg$json = {
  '1': 'CurrentSpeedMsg',
  '2': [
    {'1': 'up', '3': 1, '4': 1, '5': 6, '10': 'up'},
    {'1': 'down', '3': 2, '4': 1, '5': 6, '10': 'down'},
  ],
};

/// Descriptor for `CurrentSpeedMsg`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List currentSpeedMsgDescriptor = $convert.base64Decode(
    'Cg9DdXJyZW50U3BlZWRNc2cSDgoCdXAYASABKAZSAnVwEhIKBGRvd24YAiABKAZSBGRvd24=');

@$core.Deprecated('Use getViewInfoResponseDescriptor instead')
const GetViewInfoResponse$json = {
  '1': 'GetViewInfoResponse',
  '2': [
    {'1': 'ConnectionNum', '3': 1, '4': 1, '5': 5, '10': 'ConnectionNum'},
    {'1': 'OnForwardNum', '3': 2, '4': 1, '5': 5, '10': 'OnForwardNum'},
  ],
};

/// Descriptor for `GetViewInfoResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List getViewInfoResponseDescriptor = $convert.base64Decode(
    'ChNHZXRWaWV3SW5mb1Jlc3BvbnNlEiQKDUNvbm5lY3Rpb25OdW0YASABKAVSDUNvbm5lY3Rpb2'
    '5OdW0SIgoMT25Gb3J3YXJkTnVtGAIgASgFUgxPbkZvcndhcmROdW0=');

@$core.Deprecated('Use toPubKeyConnectRequestDescriptor instead')
const ToPubKeyConnectRequest$json = {
  '1': 'ToPubKeyConnectRequest',
  '2': [
    {'1': 'PubKey', '3': 1, '4': 1, '5': 9, '10': 'PubKey'},
  ],
};

/// Descriptor for `ToPubKeyConnectRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List toPubKeyConnectRequestDescriptor =
    $convert.base64Decode(
        'ChZUb1B1YktleUNvbm5lY3RSZXF1ZXN0EhYKBlB1YktleRgBIAEoCVIGUHViS2V5');

@$core.Deprecated('Use openForwardRequestDescriptor instead')
const OpenForwardRequest$json = {
  '1': 'OpenForwardRequest',
  '2': [
    {'1': 'TargetName', '3': 1, '4': 1, '5': 9, '10': 'TargetName'},
    {'1': 'ForwardName', '3': 2, '4': 1, '5': 9, '10': 'ForwardName'},
    {'1': 'ListenAddr', '3': 3, '4': 1, '5': 9, '10': 'ListenAddr'},
  ],
};

/// Descriptor for `OpenForwardRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List openForwardRequestDescriptor = $convert.base64Decode(
    'ChJPcGVuRm9yd2FyZFJlcXVlc3QSHgoKVGFyZ2V0TmFtZRgBIAEoCVIKVGFyZ2V0TmFtZRIgCg'
    'tGb3J3YXJkTmFtZRgCIAEoCVILRm9yd2FyZE5hbWUSHgoKTGlzdGVuQWRkchgDIAEoCVIKTGlz'
    'dGVuQWRkcg==');

@$core.Deprecated('Use trustPeerRequestDescriptor instead')
const TrustPeerRequest$json = {
  '1': 'TrustPeerRequest',
  '2': [
    {'1': 'PublicKey', '3': 1, '4': 1, '5': 9, '10': 'PublicKey'},
    {'1': 'Label', '3': 2, '4': 1, '5': 9, '10': 'Label'},
    {'1': 'Remove', '3': 3, '4': 1, '5': 8, '10': 'Remove'},
  ],
};

/// Descriptor for `TrustPeerRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List trustPeerRequestDescriptor = $convert.base64Decode(
    'ChBUcnVzdFBlZXJSZXF1ZXN0EhwKCVB1YmxpY0tleRgBIAEoCVIJUHVibGljS2V5EhQKBUxhYm'
    'VsGAIgASgJUgVMYWJlbBIWCgZSZW1vdmUYAyABKAhSBlJlbW92ZQ==');

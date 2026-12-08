# Tests

| Test | Rule |
|---|---|
| [TestAccessIsOneDeclaration](../tests/rbac_typed_test.go) | AccessIsOneDeclaration |
| [TestAccumulation](../layoutscan/layoutscan_test.go) | Accumulation |
| [TestAllowCamera](../security/security_test.go) | AllowCamera opens the camera to the own origin only; default keeps it closed |
| [TestAllowFrameAncestors](../security/security_test.go) | AllowFrameAncestors |
| [TestAllowImages](../security/security_test.go) | AllowImages |
| [TestAllowancesAccumulate](../security/security_test.go) | AllowancesAccumulate |
| [TestBodyOverLimit](../security/security_test.go) | BodyOverLimit |
| [TestBodyRaisedLimit](../security/security_test.go) | BodyRaisedLimit |
| [TestCSPKeepsWasmUnsafeEval](../security/security_test.go) | CSPKeepsWasmUnsafeEval |
| [TestCallerContract](../tests/caller_test.go) | CallerContract |
| [TestCheckWebMains_OneMainPerFolder](../layoutscan/layoutscan_test.go) | CheckWebMains_OneMainPerFolder |
| [TestFileSender_IsACapabilityOfTheCaller](../tests/caller_test.go) | a caller that uploads is a router.FileSender; one that does not is seen |
| [TestCookies_TransportWithCookiesRoundTrips](../tests/cookies_test.go) | a transport with cookies answers through backend.Cookies |
| [TestCookies_TransportWithoutCookiesIsSeen](../tests/cookies_test.go) | a transport without cookies is seen and answered with ErrNoCookies |
| [TestDecodeArgs_BodyErrorIsReturned](../tests/query_codec_test.go) | DecodeArgs_BodyErrorIsReturned |
| [TestDecodeArgs_GetIgnoresTheBody](../tests/query_codec_test.go) | DecodeArgs_GetIgnoresTheBody |
| [TestDecodeArgs_GetUsesTheQuery](../tests/query_codec_test.go) | DecodeArgs_GetUsesTheQuery |
| [TestDecodeArgs_OtherMethodsUseTheBody](../tests/query_codec_test.go) | DecodeArgs_OtherMethodsUseTheBody |
| [TestDescribeOperationExposesDescription](../tests/describe_test.go) | DescribeOperationExposesDescription |
| [TestDescribeOrderDoesNotMatter](../tests/describe_test.go) | DescribeOrderDoesNotMatter |
| [TestEncodeFieldsIncludesDescriptionWhenNonEmpty](../tests/describe_test.go) | EncodeFieldsIncludesDescriptionWhenNonEmpty |
| [TestFromInternet_Internet](../tests/network_test.go) | FromInternet_Internet |
| [TestFromInternet_Local](../tests/network_test.go) | FromInternet_Local |
| [TestFromInternet_Unknown](../tests/network_test.go) | FromInternet_Unknown |
| [TestFromInternet_Unmarked](../tests/network_test.go) | FromInternet_Unmarked |
| [TestGatedFileIsJustARouteWithRequires](../tests/public_assets_test.go) | GatedFileIsJustARouteWithRequires |
| [TestGetIsPrivateByDefault](../tests/public_assets_test.go) | GetIsPrivateByDefault |
| [TestIntrospectionRead](../tests/introspection_read_test.go) | IntrospectionRead |
| [TestMatchPattern](../tests/pattern_test.go) | MatchPattern |
| [TestMockCaller_Call](../tests/caller_test.go) | MockCaller_Call |
| [TestMockCaller_Dispatch](../tests/caller_test.go) | MockCaller_Dispatch |
| [TestMockCaller_Error](../tests/caller_test.go) | MockCaller_Error |
| [TestMockCaller_NilInto](../tests/caller_test.go) | MockCaller_NilInto |
| [TestMockConformance](../tests/conformance_test.go) | the mock passes the Router contract |
| [TestMockOperationsConformance](../tests/conformance_test.go) | the mock passes the OperationRegistry contract: an operation is served by name, reports its argument schema, passes the access gate and surfaces a plain-text error body |
| [TestMoreSpecific](../tests/pattern_test.go) | MoreSpecific |
| [TestMountIntrospection](../tests/introspection_test.go) | MountIntrospection |
| [TestMountInvalidPrefixPanics](../tests/mount_test.go) | MountInvalidPrefixPanics |
| [TestMountJoinsPrefix](../tests/mount_test.go) | MountJoinsPrefix |
| [TestMountNested](../tests/mount_test.go) | MountNested |
| [TestMountPreservesAccess](../tests/mount_test.go) | MountPreservesAccess |
| [TestOperation_IsComparable](../tests/op_test.go) | Operation_IsComparable |
| [TestOperation_StringRendersModuleEntityVerb](../tests/op_test.go) | Operation_StringRendersModuleEntityVerb |
| [TestOperation_Valid](../tests/op_test.go) | Operation_Valid |
| [TestParseOperation_Rejects](../tests/op_test.go) | ParseOperation_Rejects |
| [TestParseOperation_RoundTrips](../tests/op_test.go) | ParseOperation_RoundTrips |
| [TestPathOf_StripsQueryAndFragment](../tests/query_codec_test.go) | PathOf_StripsQueryAndFragment |
| [TestPatternNames](../tests/pattern_test.go) | PatternNames |
| [TestPolicyDefaults](../security/security_test.go) | PolicyDefaults |
| [TestPolicyNoTLS](../security/security_test.go) | PolicyNoTLS |
| [TestPolicy_BlobMedia](../security/security_test.go) | Policy_BlobMedia |
| [TestPolicy_BodyTooLargeReportsSecurityEvent](../security/security_test.go) | Policy_BodyTooLargeReportsSecurityEvent |
| [TestPolicy_DefaultIncludesTrustedTypes](../security/security_test.go) | Policy_DefaultIncludesTrustedTypes |
| [TestPolicy_ReportEndpointEmitsHeaderAndDirective](../security/security_test.go) | Policy_ReportEndpointEmitsHeaderAndDirective |
| [TestPolicy_ScriptHashesUsesStrictDynamic](../security/security_test.go) | Policy_ScriptHashesUsesStrictDynamic |
| [TestPublicAssetIsPublicByConstruction](../tests/public_assets_test.go) | PublicAssetIsPublicByConstruction |
| [TestPublicDirIsPublicAndVisible](../tests/public_assets_test.go) | PublicDirIsPublicAndVisible |
| [TestPublicRoute](../tests/router_test.go) | PublicRoute |
| [TestQueryOf](../tests/query_codec_test.go) | QueryOf |
| [TestQueryParam](../tests/query_test.go) | QueryParam |
| [TestQueryParam_ValidatesAnOAuthRedirectURI](../tests/query_test.go) | QueryParam_ValidatesAnOAuthRedirectURI |
| [TestQueryUnescape](../tests/query_test.go) | QueryUnescape |
| [TestQuery_ArrayIsRefusedOnEncode](../tests/query_codec_test.go) | Query_ArrayIsRefusedOnEncode |
| [TestQuery_BoolForms](../tests/query_codec_test.go) | Query_BoolForms |
| [TestQuery_EscapeReservedBytes](../tests/query_codec_test.go) | Query_EscapeReservedBytes |
| [TestQuery_IntRejectsGarbage](../tests/query_codec_test.go) | Query_IntRejectsGarbage |
| [TestQuery_ObjectAbsentIsNotDecoded](../tests/query_codec_test.go) | Query_ObjectAbsentIsNotDecoded |
| [TestQuery_ObjectUsesPrefix](../tests/query_codec_test.go) | Query_ObjectUsesPrefix |
| [TestQuery_PresentButEmptyIsPresent](../tests/query_codec_test.go) | Query_PresentButEmptyIsPresent |
| [TestQuery_RoundTrip](../tests/query_codec_test.go) | Query_RoundTrip |
| [TestR1_ForbiddenFileName](../layoutscan/layoutscan_test.go) | R1_ForbiddenFileName |
| [TestR1_Negative](../layoutscan/layoutscan_test.go) | R1_Negative |
| [TestR2_DataNotExempt](../layoutscan/layoutscan_test.go) | R2_DataNotExempt |
| [TestR2_DocsExempt](../layoutscan/layoutscan_test.go) | R2_DocsExempt |
| [TestR2_SideFoldersExempt](../layoutscan/layoutscan_test.go) | backend/, frontend/ and buildassets/ are allowed in a module |
| [TestBuildTags_LeftToGotest](../layoutscan/layoutscan_test.go) | build tags are not reported here: gotest (sides) owns the rule |
| [TestR2_DocsNestedExempt](../layoutscan/layoutscan_test.go) | R2_DocsNestedExempt |
| [TestR2_DocsPrefixNotExempt](../layoutscan/layoutscan_test.go) | R2_DocsPrefixNotExempt |
| [TestR2_Subdirectory](../layoutscan/layoutscan_test.go) | R2_Subdirectory |
| [TestR5_Negative](../layoutscan/layoutscan_test.go) | R5_Negative |
| [TestR5_TestOutsideTests](../layoutscan/layoutscan_test.go) | R5_TestOutsideTests |
| [TestR6_UntypedResult](../layoutscan/layoutscan_test.go) | R6_UntypedResult |
| [TestR7_RegisterArity](../layoutscan/layoutscan_test.go) | R7_RegisterArity |
| [TestR7_ValidRegister](../layoutscan/layoutscan_test.go) | R7_ValidRegister |
| [TestResourceIntrospectionValue](../tests/introspection_test.go) | ResourceIntrospectionValue |
| [TestRouteInfoEncodesPublicAndAuthenticated](../tests/route_encode_test.go) | RouteInfoEncodesPublicAndAuthenticated |
| [TestRouteInfoEncodesThePostureAsWords](../tests/route_encode_test.go) | RouteInfoEncodesThePostureAsWords |
| [TestRouteMetadata](../tests/router_test.go) | RouteMetadata |
| [TestRouteRBACIsTyped](../tests/rbac_typed_test.go) | RouteRBACIsTyped |
| [TestRouteWithoutDescribeHasEmptyDescription](../tests/describe_test.go) | RouteWithoutDescribeHasEmptyDescription |
| [TestRouterContracts](../tests/router_test.go) | RouterContracts |
| [TestRoutertestAssertPublicRoutesDuplicate](../tests/routertest_test.go) | RoutertestAssertPublicRoutesDuplicate |
| [TestRoutertestAssertPublicRoutesExact](../tests/routertest_test.go) | RoutertestAssertPublicRoutesExact |
| [TestRoutertestAssertPublicRoutesMissing](../tests/routertest_test.go) | RoutertestAssertPublicRoutesMissing |
| [TestRoutertestAssertPublicRoutesUnexpected](../tests/routertest_test.go) | RoutertestAssertPublicRoutesUnexpected |
| [TestScanAliasedImport](../routescan/routescan_test.go) | ScanAliasedImport |
| [TestScanChainedCalls](../routescan/routescan_test.go) | ScanChainedCalls |
| [TestScanConstPath](../routescan/routescan_test.go) | ScanConstPath |
| [TestScanIgnoresHelpers](../routescan/routescan_test.go) | ScanIgnoresHelpers |
| [TestScanMethods](../routescan/routescan_test.go) | ScanMethods |
| [TestScanMissingFile](../routescan/routescan_test.go) | ScanMissingFile |
| [TestScanNoRouterFunc](../routescan/routescan_test.go) | ScanNoRouterFunc |
| [TestScanParamName](../routescan/routescan_test.go) | ScanParamName |
| [TestScanPathErrors](../routescan/routescan_test.go) | ScanPathErrors |
| [TestScanPublicDirIsPrefix](../routescan/routescan_test.go) | ScanPublicDirIsPrefix |
| [TestScanPublicDirNonLiteralPrefix](../routescan/routescan_test.go) | ScanPublicDirNonLiteralPrefix |
| [TestScanUnparseable](../routescan/routescan_test.go) | ScanUnparseable |
| [TestStatusOf_KindOfStatus_RoundTrip](../tests/problem_test.go) | StatusOf_KindOfStatus_RoundTrip |
| [TestStreamer_DoneEndsALoopingHandler](../tests/router_test.go) | Streamer_DoneEndsALoopingHandler |
| [TestT1](../layoutscan/layoutscan_test.go) | T1 |
| [TestT11](../layoutscan/layoutscan_test.go) | T11 |
| [TestT5](../layoutscan/layoutscan_test.go) | T5 |
| [TestTable_NoPolicy](../tests/table_test.go) | Table_NoPolicy |
| [TestTable_PublicWithoutArgs](../tests/table_test.go) | Table_PublicWithoutArgs |
| [TestTable_WireRoundTrip](../tests/table_test.go) | Table_WireRoundTrip |
| [TestTable_WithPolicy](../tests/table_test.go) | Table_WithPolicy |
| [TestUnannotatedRouteStaysPrivate](../tests/rbac_typed_test.go) | UnannotatedRouteStaysPrivate |
| [TestUserID](../tests/router_test.go) | UserID |
| [TestValidatePattern](../tests/pattern_test.go) | ValidatePattern |
| [TestWriteError_Conflict409](../tests/write_error_test.go) | WriteError_Conflict409 |
| [TestWriteError_InternalHidesText](../tests/write_error_test.go) | WriteError_InternalHidesText |
| [TestWriteError_InvalidIs400WithField](../tests/write_error_test.go) | WriteError_InvalidIs400WithField |
| [TestWriteError_NotFound404](../tests/write_error_test.go) | WriteError_NotFound404 |
| [TestMockContextConformance](../tests/conformance_test.go) | MockContextConformance |
| [TestMockContext_GetDecodesFromTheQuery](../tests/mock_decode_test.go) | MockContext GetDecodesFromTheQuery |
| [TestMockContext_GetIgnoresABody](../tests/mock_decode_test.go) | MockContext GetIgnoresABody |
| [TestMockContext_PathAndRawQuery](../tests/mock_decode_test.go) | MockContext PathAndRawQuery |
| [TestMockContext_PostDecodesTheJSONBody](../tests/mock_decode_test.go) | MockContext PostDecodesTheJSONBody |
| [TestServe_ServesAMockRouterOverHTTP](../tests/mock_decode_test.go) | Serve ServesAMockRouterOverHTTP |
| [TestHandler_CanBeWrappedByATest](../tests/mock_decode_test.go) | Handler CanBeWrappedByATest |
| [TestRequestByteLimit](../security/security_test.go) | the cap a transport enforces while reading the body: the default, or what MaxRequestBytes set |
| [TestPolicy_BlobWorkersAndCrossOriginIsolated](../security/security_test.go) | CSP policy allows blob workers and cross-origin isolation when configured |

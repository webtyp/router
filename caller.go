package router

import "webtyp.com/model"

// Caller is how a client-side view invokes a named server operation without
// knowing the wire protocol or transport. It mirrors APIModule: APIModule is
// the mount-side contract, Caller is the call-side contract.
//
// op is the typed operation — NEVER a wire-level method. Translating op to the
// concrete envelope is the adapter's job (e.g. mcp.NewCaller adapts *mcp.Client).
// Test doubles satisfy Caller with canned results and no transport.
type Caller interface {
	// Call invokes op and DECODES the response into `into` using the transport's
	// codec — the call-side mirror of Context.Decode/Encode on the mount side. A
	// caller (a view, a module) works in typed model values and NEVER imports a
	// codec package (json, jsvalue); which codec runs is the transport's decision.
	//
	// into may be nil when the caller does not care about the response body (a
	// save/delete that only needs the error). done reports the outcome; result/err
	// arrive asynchronously (works for wasm fetch and for in-process test doubles
	// alike). Implementations MUST propagate every error — never swallow.
	Call(op Operation, args model.Encodable, into model.Decodable, done func(err error))

	// Dispatch is fire-and-forget (no response expected).
	Dispatch(op Operation, args model.Encodable)
}

// FileSender is the capability of a Caller that uploads a file: the Create of an entity with a file field. fields are
// the record's other fields (they travel as the query), file is the raw bytes (the body), into receives the stored
// record. A Caller that cannot upload is not a FileSender, and the screen that needs one asks for it:
//
//	sender, ok := caller.(router.FileSender)
//	if !ok {
//		return ErrNoFileUpload // this transport does not upload files
//	}
//	sender.SendFile(router.Operation{Module: "clinical_encounter", Entity: "visit_photo", Action: model.Create}, &photo, data, &photo, done)
//
// rpc's Caller and crud's loopback implement it.
type FileSender interface {
	SendFile(op Operation, fields model.Encodable, file []byte, into model.Decodable, done func(err error))
}

// FileFetcher is the capability of a Caller that downloads a file: the Read of an entity's file operation (crud mounts
// it as "<entity>_file"), for the record with id. done receives the raw bytes and their type (the Content-Type the
// server sent). A Caller that cannot download is not a FileFetcher:
//
//	fetcher, ok := caller.(router.FileFetcher)
//	fetcher.FetchFile(router.Operation{Module: "clinical_encounter", Entity: "attachment_file", Action: model.Read}, id, done)
//
// rpc's Caller and crud's loopback implement it.
type FileFetcher interface {
	FetchFile(op Operation, id string, done func(file []byte, mime string, err error))
}

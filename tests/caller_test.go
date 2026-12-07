package router_test

import (
	"errors"
	"testing"

	"webtyp.com/model"
	"webtyp.com/router"
	"webtyp.com/router/backend/mock"
)

// callerProbe is a minimal model.Decodable so a test can prove Caller decodes the
// response into a typed target — the call-side mirror of Context.Decode.
type callerProbe struct{ Value string }

func (p *callerProbe) IsNil() bool { return p == nil }
func (p *callerProbe) DecodeFields(r model.FieldReader) {
	if v, ok := r.String("value"); ok {
		p.Value = v
	}
}

func TestCallerContract(t *testing.T) {
	var _ router.Caller = (*mock.Caller)(nil)
}

func TestMockCaller_Call(t *testing.T) {
	m := &mock.Caller{
		CannedResult: []byte(`{"value":"ok"}`),
	}

	var called bool
	var got callerProbe
	m.Call(router.Operation{Module: "m", Entity: "test_op", Action: model.Create}, nil, &got, func(err error) {
		called = true
		if err != nil {
			t.Errorf("expected no error, got %v", err)
		}
	})

	if !called {
		t.Error("done was not called")
	}
	if got.Value != "ok" {
		t.Errorf("expected the response decoded into the target (value=ok), got %q", got.Value)
	}
	if len(m.Calls) != 1 || m.Calls[0].Operation != (router.Operation{Module: "m", Entity: "test_op", Action: model.Create}) {
		t.Fatalf("expected one recorded call to 'test_op', got %+v", m.Calls)
	}
}

// TestMockCaller_NilInto: a caller that does not care about the response (a
// save/delete) passes into=nil and still gets its error/nil back.
func TestMockCaller_NilInto(t *testing.T) {
	m := &mock.Caller{CannedResult: []byte(`{"value":"ignored"}`)}

	var called bool
	m.Call(router.Operation{Module: "m", Entity: "save_op", Action: model.Update}, nil, nil, func(err error) {
		called = true
		if err != nil {
			t.Errorf("expected no error, got %v", err)
		}
	})
	if !called {
		t.Error("done was not called")
	}
}

func TestMockCaller_Dispatch(t *testing.T) {
	m := &mock.Caller{}
	m.Dispatch(router.Operation{Module: "m", Entity: "fire_and_forget", Action: model.Create}, nil)

	if len(m.Calls) != 1 {
		t.Fatalf("expected 1 call, got %d", len(m.Calls))
	}
	if m.Calls[0].Operation != (router.Operation{Module: "m", Entity: "fire_and_forget", Action: model.Create}) {
		t.Errorf("expected op 'fire_and_forget', got %q", m.Calls[0].Operation)
	}
}

func TestMockCaller_Error(t *testing.T) {
	errTest := errors.New("test error")
	m := &mock.Caller{CannedError: errTest}

	var called bool
	var got callerProbe
	m.Call(router.Operation{Module: "m", Entity: "fail_op", Action: model.Delete}, nil, &got, func(err error) {
		called = true
		if err != errTest {
			t.Errorf("expected %v, got %v", errTest, err)
		}
	})

	if !called {
		t.Error("done was not called")
	}
}

type fileSenderDouble struct{ fakeCallerForFiles }

type fakeCallerForFiles struct{}

func (fakeCallerForFiles) Call(router.Operation, model.Encodable, model.Decodable, func(error)) {}
func (fakeCallerForFiles) Dispatch(router.Operation, model.Encodable)                           {}
func (fileSenderDouble) SendFile(router.Operation, model.Encodable, []byte, model.Decodable, func(error)) {
}

// A screen asks a Caller for uploads as a capability: one that uploads is a FileSender, one that does not is seen.
func TestFileSender_IsACapabilityOfTheCaller(t *testing.T) {
	var uploads router.Caller = fileSenderDouble{}
	if _, ok := uploads.(router.FileSender); !ok {
		t.Fatal("a caller with SendFile must satisfy router.FileSender")
	}
	var plain router.Caller = fakeCallerForFiles{}
	if _, ok := plain.(router.FileSender); ok {
		t.Fatal("a caller without SendFile must not satisfy router.FileSender")
	}
}

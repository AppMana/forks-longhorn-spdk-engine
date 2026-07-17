package client

import (
	"errors"
	"testing"
)

func TestVerifyParams(t *testing.T) {
	if err := verifyParams(param{Name: "name", Value: "engine"}); err != nil {
		t.Fatal(err)
	}
	if err := verifyParams(param{Name: "name", Value: " "}, param{Name: "address", Value: ""}); err == nil || err.Error() != "missing required parameter(s): name, address" {
		t.Fatalf("unexpected validation error: %v", err)
	}
}

func TestTaskError(t *testing.T) {
	err := newTaskError()
	err.Append(newReplicaError("tcp://replica:10000", errors.New("failed")))
	if got := err.Error(); got != "tcp://replica:10000: failed" {
		t.Fatalf("unexpected task error: %s", got)
	}
}

package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/MetaRPC/GoCopier/copier"
)

func TestResultClassification(t *testing.T) {
	want := []struct {
		output string
		ok     bool
	}{
		{"request_failed\n", false},
		{"missing_reply\n", false},
		{"operation_failed\n", false},
		{"list_ok total=0 paused=0\n", true},
		{"list_ok total=2 paused=1\n", true},
		{"invalid_summary\n", false},
	}
	for i, f := range fixtures() {
		t.Run(f.name, func(t *testing.T) {
			var out bytes.Buffer
			if ok := inspect(context.Background(), f, &out); ok != want[i].ok || out.String() != want[i].output {
				t.Fatalf("got ok=%v output=%q", ok, out.String())
			}
		})
	}
}

func TestPrivateDataDoesNotReachOutput(t *testing.T) {
	const private = "DO-NOT-LOG-owner-key-account-and-server-details"
	for _, f := range []fixture{
		{err: errors.New(private)},
		{reply: &copier.ListReply{Ok: false, Error: private}},
		{reply: &copier.ListReply{Ok: true, Copiers: []*copier.CopierSummary{{Id: private, MasterServer: private, SlaveServer: private}}}},
	} {
		var out bytes.Buffer
		inspect(context.Background(), f, &out)
		if strings.Contains(out.String(), private) {
			t.Fatal("private details in output")
		}
	}
}

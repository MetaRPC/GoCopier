// list-status checks the result envelope without printing keys or account IDs.
// By default it runs local fixtures. --live makes one read-only List call.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/MetaRPC/GoCopier/copier"
)

type listClient interface {
	List(context.Context) (*copier.ListReply, error)
}

func inspect(ctx context.Context, client listClient, out io.Writer) bool {
	reply, err := client.List(ctx)
	if err != nil {
		fmt.Fprintln(out, "request_failed")
		return false
	}
	if reply == nil {
		fmt.Fprintln(out, "missing_reply")
		return false
	}
	if !reply.Ok {
		// GoCopier can put a transport failure into reply.Error and return nil err.
		// Do not echo raw service errors into public/shared logs.
		fmt.Fprintln(out, "operation_failed")
		return false
	}
	paused := 0
	for _, item := range reply.Copiers {
		if item == nil {
			fmt.Fprintln(out, "invalid_summary")
			return false
		}
		if item.Paused {
			paused++
		}
	}
	fmt.Fprintf(out, "list_ok total=%d paused=%d\n", len(reply.Copiers), paused)
	return true
}

type fixture struct {
	name  string
	reply *copier.ListReply
	err   error
}

func (f fixture) List(context.Context) (*copier.ListReply, error) { return f.reply, f.err }

func fixtures() []fixture {
	return []fixture{
		{name: "request error", err: errors.New("synthetic request failure")},
		{name: "nil reply"},
		{name: "refused with nil Go error", reply: &copier.ListReply{Ok: false, Error: "synthetic refusal"}},
		{name: "successful empty list", reply: &copier.ListReply{Ok: true}},
		{name: "successful list", reply: &copier.ListReply{Ok: true, Copiers: []*copier.CopierSummary{{Id: "fixture-one"}, {Id: "fixture-two", Paused: true}}}},
		{name: "malformed summary", reply: &copier.ListReply{Ok: true, Copiers: []*copier.CopierSummary{nil}}},
	}
}

func main() {
	live := flag.Bool("live", false, "make one read-only List call; requires MRPC_API_KEY")
	flag.Parse()
	if !*live {
		for _, f := range fixtures() {
			fmt.Printf("%s: ", f.name)
			inspect(context.Background(), f, os.Stdout)
		}
		return
	}
	service, err := copier.NewCopierService("copy.mrpc.pro:443", os.Getenv("MRPC_API_KEY"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "configuration_failed: set a real owner key in MRPC_API_KEY")
		os.Exit(1)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	ok := inspect(ctx, service, os.Stdout)
	cancel()
	service.Close()
	if !ok {
		os.Exit(1)
	}
}

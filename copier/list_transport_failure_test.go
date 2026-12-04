package copier

import (
	"context"
	"strings"
	"testing"

	pb "github.com/MetaRPC/GoCopier/copier/copierpb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type listTransportFailure struct {
	pb.CopierServiceClient
	code codes.Code
}

func (f listTransportFailure) List(context.Context, *pb.ListRequest, ...grpc.CallOption) (*pb.ListReply, error) {
	return nil, status.Error(f.code, "synthetic transport failure")
}

// This pins the existing wrapper contract for the educational example. It does
// not claim a successful live connection or change the public error contract.
func TestListTransportFailureEnvelope(t *testing.T) {
	for _, code := range []codes.Code{codes.Unauthenticated, codes.PermissionDenied, codes.DeadlineExceeded, codes.Unavailable} {
		t.Run(code.String(), func(t *testing.T) {
			s := &CopierService{Account: &CopierAccount{UserKey: "fixture-owner"}, grpcClient: listTransportFailure{code: code}}
			reply, err := s.List(context.Background())
			if err != nil || reply == nil || reply.Ok || !strings.Contains(reply.Error, code.String()) {
				t.Fatalf("unexpected wrapper result: reply=%+v err=%v", reply, err)
			}
		})
	}
}

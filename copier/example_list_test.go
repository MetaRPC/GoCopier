package copier_test

import (
	"fmt"
	"github.com/MetaRPC/GoCopier/copier"
)

// Check both the call error and the service result before counting copiers.
func ExampleCopierService_List() {
	render := func(reply *copier.ListReply, err error) {
		if err != nil || reply == nil || !reply.Ok || reply.Error != "" {
			fmt.Println("List unavailable")
			return
		}
		fmt.Println("Configured copiers", len(reply.Copiers))
	}
	// In a connected application, call render(service.List(ctx)).
	render(&copier.ListReply{Ok: true}, nil)
	render(&copier.ListReply{Ok: false, Error: "access denied"}, nil)
	// Output:
	// Configured copiers 0
	// List unavailable
}

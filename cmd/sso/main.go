package main

import (
	"fmt"

	ssov1 "github.com/uwikgo/sso-protos/gen/go/sso"
)

func main() {
	req := &ssov1.RegisterRequest{
		Email:    "test@test.com",
		Password: "123456",
	}
	fmt.Printf("SUCCESS: %+v\n", req)
}

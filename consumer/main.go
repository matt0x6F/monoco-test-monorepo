package main

import (
	"fmt"

	"github.com/matt0x6F/monoco-test-monorepo/modules/api"
)

func main() {
	fmt.Println(api.Fetch("demo"))
}

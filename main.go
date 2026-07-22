package main

import (
	"aggreGATOR/internal/config"
	"fmt"
)

func main() {
	myconfig := config.Read()
	myconfig.SetUser("Steven")
	myconfig = config.Read()
	fmt.Println(*myconfig)
}

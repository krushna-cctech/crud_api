package main

import (
	"flag"
	
	"github.com/go-kitt/kit/log"
)

func main() {
	var httpAddr = flag.String("http.addr", ":8080", "Http listen here")
	flag.parse()



}
package main

import (
	"flag"
	"os"
	"net/http"


	"github.com/go-kit/kit/log"
)

func main() {
	var httpAddr = flag.String("http.addr", ":8080", "Http listen here")
	flag.Parse()

	var logger log.Logger
	{
		logger = log.NewLogfmtLogger(os.Stderr)
		logger = log.With(logger, "ts", log.DefaultTimestampUTC)
		logger = log.With(logger, "caller", log.DefaultCaller)
	}

	err := make(chan error)
	go func() {
		logger.Log(*httpAddr)
		err <- http.ListenAndServe(*httpAddr )
	}()
}

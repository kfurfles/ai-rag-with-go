package api

import (
	"fmt"
	"net/http"

	"github.com/kfurfles/hfa/package/log"
)

type RegisterOutput struct {
	Get  func(path string, handler func(http.ResponseWriter, *http.Request))
	Post func(path string, handler func(http.ResponseWriter, *http.Request))
}

func Controller(mux *http.ServeMux) RegisterOutput {
	ouput := RegisterOutput{}
	for _, key := range []string{"GET", "POST"} {
		fn := func(path string, handler func(http.ResponseWriter, *http.Request)) {
			pattern := fmt.Sprintf("%s %s", key, path)
			mux.HandleFunc(pattern, handler)
			msg := fmt.Sprintf("Registered Route: %s", pattern)
			log.Info(msg, nil)
		}
		switch key {
		case "GET":
			ouput.Get = fn
		case "POST":
			ouput.Post = fn
		}
	}

	return ouput
}

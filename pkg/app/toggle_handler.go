package app

import (
	"fmt"
	"log"
	"net/http"
)

type ToggleHandler struct {
	Processor *Processor
}

func (h ToggleHandler) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	if req.Method != "GET" && req.Method != "HEAD" && req.Method != "POST" {
		log.Printf("%s /toggle received, MethodNotAllowed\n", req.Method)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	if req.Method == "POST" {
		if h.Processor.ticker != nil {
			h.Processor.Stop()
		} else {
			h.Processor.Start()
		}
	}

	w.Header().Add("Content-Type", "application/json")
	fmt.Fprintf(w, "{\"processing\": %t}", h.Processor.ticker != nil)
}

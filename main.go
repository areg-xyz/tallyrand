package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func FunctionObject(f func(idx int, v interface{}, addr *any)) {
	//fmt.Printf("idx: %d, v: %v, addr: %d\n", idx, v, addr)
}
func main() {
	sm := http.NewServeMux()
	sm.HandleFunc("/{$}", func(rw http.ResponseWriter, r *http.Request) {
		timeStamp := fmt.Sprintf("A response at a given time %v\n", time.Now())
		rw.Write([]byte(timeStamp))
	})
	sm.HandleFunc("/snippet/view", func(rw http.ResponseWriter, r *http.Request) {
		sum := 0
		for el := range 10 {
			sum += el
		}
		rw.Write([]byte(fmt.Sprintf("Display a specific snippet #%d\n", sum)))
	})
	sm.HandleFunc("POST /snippet/create", func(rw http.ResponseWriter, r *http.Request) {
		buf := make([]byte, 1024)
		formatReq, e := r.Body.Read(buf)
		if e != nil {
			log.Fatal(e)
		}
		rw.Write([]byte(fmt.Sprintf("request body (details): %v\n", formatReq)))
	})

	e := http.ListenAndServe(":8080", sm)
	if e != nil {
		log.Fatal(e)
	}
}

// A bounded TLS receiver. Basic expectations arrive only on private stdin.
// Response bodies contain a status; logs record public request targets and status only.
package main

import (
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"
)

func main() {
	address := flag.String("listen", "127.0.0.1:32551", "receiver address")
	cert := flag.String("cert", "", "certificate")
	key := flag.String("key", "", "private TLS key")
	pid := flag.String("pid", "", "PID receipt")
	flag.Parse()
	var expected struct {
		Username    string `json:"username"`
		Password    string `json:"password"`
		HeldSeconds int    `json:"held_seconds"`
	}
	if json.NewDecoder(os.Stdin).Decode(&expected) != nil || expected.Username == "" || expected.Password == "" || expected.HeldSeconds < 1 || expected.HeldSeconds > 25 {
		fmt.Fprintln(os.Stderr, "fixture input invalid")
		os.Exit(1)
	}
	if err := os.WriteFile(*pid, []byte(strconv.Itoa(os.Getpid())), 0600); err != nil {
		panic("fixture PID receipt failed")
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		user, password, ok := r.BasicAuth()
		status := 401
		if r.Method == "GET" && ok && user == expected.Username && password == expected.Password {
			status = 200
		}
		fmt.Printf("request %s status %d\n", r.RequestURI, status)
		if r.URL.Path == "/held" {
			time.Sleep(time.Duration(expected.HeldSeconds) * time.Second)
		}
		w.WriteHeader(status)
		quoted, _ := json.Marshal(expected.Password)
		fmt.Fprintf(w, "%d\nurl=%s\nquoted=%s\nbase64=%s\n", status, url.QueryEscape(expected.Password), quoted, base64.StdEncoding.EncodeToString([]byte(expected.Password)))
	})
	server := http.Server{Addr: *address, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	if server.ListenAndServeTLS(*cert, *key) != nil {
		fmt.Fprintln(os.Stderr, "fixture server stopped")
		os.Exit(1)
	}
}

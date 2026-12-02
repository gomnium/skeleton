// Command healthcheck probes only the container's local readiness endpoint.
package main

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

func main() {
	c := &http.Client{Timeout: 3 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	r, e := c.Get("http://127.0.0.1:8080/health/ready")
	if e != nil {
		fmt.Fprintln(os.Stderr, "readiness probe failed")
		os.Exit(1)
	}
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		fmt.Fprintln(os.Stderr, "application not ready")
		os.Exit(1)
	}
}

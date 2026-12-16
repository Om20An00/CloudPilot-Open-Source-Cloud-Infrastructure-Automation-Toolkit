// Command mockserver runs an in-memory fake of the Linode API so CloudPilot can
// be demoed and developed without a cloud account.
package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/om20an00/cloudpilot/internal/mockserver"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "address to listen on")
	token := flag.String("token", "", "required bearer token (empty accepts any non-empty token)")
	delay := flag.Duration("provision-delay", 2*time.Second, "time instances stay in 'provisioning'")
	flag.Parse()

	h := mockserver.New(mockserver.Options{Token: *token, ProvisionDelay: *delay})
	log.Printf("CloudPilot mock Linode API listening on http://%s/v4", *addr)
	srv := &http.Server{Addr: *addr, Handler: h, ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(srv.ListenAndServe())
}

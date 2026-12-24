package route

import (
	"encoding/json"
	"net/netip"
	"strings"

	"github.com/metacubex/chi"
	"github.com/metacubex/chi/render"
	"github.com/metacubex/http"
	"github.com/metacubex/mihomo/component/resolver"
)

// fakeIPRouter is an authenticated local control surface for the Fake-IP pool.
// It is mounted beside the other external-controller routes and therefore uses
// the same loopback binding and bearer-secret authentication.
func fakeIPRouter() http.Handler {
	r := chi.NewRouter()
	r.Post("/allocate", allocateFakeIP)
	r.Get("/lookup", lookupFakeIP)
	return r
}

type fakeIPAllocateRequest struct {
	Host string `json:"host"`
}

func allocateFakeIP(w http.ResponseWriter, r *http.Request) {
	var req fakeIPAllocateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && err.Error() != "EOF" {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, newError("invalid JSON body"))
		return
	}
	host := strings.TrimSuffix(strings.TrimSpace(req.Host), ".")
	if host == "" {
		host = strings.TrimSuffix(strings.TrimSpace(r.URL.Query().Get("host")), ".")
	}
	if host == "" {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, newError("host is required"))
		return
	}
	ipv4, ipv6, skipped, enabled := resolver.AllocateFakeIP(host)
	if !enabled {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, newError("Fake-IP mode is not enabled"))
		return
	}
	response := render.M{"host": host, "fakeIPEnabled": true, "skipped": skipped}
	if !skipped {
		if ipv4.IsValid() {
			response["ipv4"] = ipv4.String()
		}
		if ipv6.IsValid() {
			response["ipv6"] = ipv6.String()
		}
	}
	render.JSON(w, r, response)
}

func lookupFakeIP(w http.ResponseWriter, r *http.Request) {
	ip, err := netip.ParseAddr(strings.TrimSpace(r.URL.Query().Get("ip")))
	if err != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, newError("invalid ip"))
		return
	}
	host, existed := resolver.FindHostByIP(ip.Unmap())
	if !existed {
		render.JSON(w, r, render.M{"ip": ip.String(), "exist": false})
		return
	}
	render.JSON(w, r, render.M{"ip": ip.String(), "exist": true, "host": host})
}

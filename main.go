// Santa Walk — single-binary coordination server.
// Each monitor opens http://<host>:<PORT>/ and claims a screen slot (1..n).
// A slot held by one device cannot be claimed by another until it is released
// or its heartbeat goes stale.
package main

import (
	"embed"
	"encoding/json"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"sort"
	"strconv"
	"sync"
	"time"
)

//go:embed public
var publicFS embed.FS

const staleAfter = 15 * time.Second

type holder struct {
	deviceID string
	lastSeen time.Time
}

type takenSlot struct {
	Slot     int    `json:"slot"`
	DeviceID string `json:"deviceId"`
}

type stateResp struct {
	Error      string      `json:"error,omitempty"`
	Taken      []takenSlot `json:"taken"`
	Total      int         `json:"total"`
	MaxSlots   int         `json:"maxSlots"`
	ServerTime int64       `json:"serverTime"`
}

type slotReq struct {
	Slot     int    `json:"slot"`
	DeviceID string `json:"deviceId"`
}

var (
	mu       sync.Mutex
	slots    = map[int]*holder{} // slot number -> holder
	maxSlots = envInt("MAX_SLOTS", 16)
)

func envInt(key string, def int) int {
	if n, err := strconv.Atoi(os.Getenv(key)); err == nil && n > 0 {
		return n
	}
	return def
}

func nowMs() int64 { return time.Now().UnixMilli() }

// pruneStale must be called with mu held.
func pruneStale() {
	for s, h := range slots {
		if time.Since(h.lastSeen) > staleAfter {
			delete(slots, s)
		}
	}
}

// snapshot must be called with mu held.
func snapshot() stateResp {
	pruneStale()
	taken := make([]takenSlot, 0, len(slots))
	for s, h := range slots {
		taken = append(taken, takenSlot{s, h.deviceID})
	}
	sort.Slice(taken, func(i, j int) bool { return taken[i].Slot < taken[j].Slot })
	// The flight spans 1..highest claimed slot, so screens can be added in order.
	total := 0
	if len(taken) > 0 {
		total = taken[len(taken)-1].Slot
	}
	return stateResp{Taken: taken, Total: total, MaxSlots: maxSlots, ServerTime: nowMs()}
}

func sendJSON(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(body)
}

func readReq(r *http.Request) slotReq {
	var req slotReq
	json.NewDecoder(r.Body).Decode(&req)
	return req
}

func releaseDevice(deviceID string) {
	for s, h := range slots {
		if h.deviceID == deviceID {
			delete(slots, s)
		}
	}
}

// lanIPs lists this machine's IPv4 addresses that other devices on the network can reach.
func lanIPs() []string {
	var ips []string
	addrs, _ := net.InterfaceAddrs()
	for _, a := range addrs {
		if ipn, ok := a.(*net.IPNet); ok && !ipn.IP.IsLoopback() && ipn.IP.To4() != nil {
			ips = append(ips, ipn.IP.String())
		}
	}
	return ips
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/time", func(w http.ResponseWriter, r *http.Request) {
		sendJSON(w, 200, map[string]int64{"serverTime": nowMs()})
	})

	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		sendJSON(w, 200, snapshot())
	})

	mux.HandleFunc("POST /api/claim", func(w http.ResponseWriter, r *http.Request) {
		req := readReq(r)
		if req.DeviceID == "" || req.Slot < 1 || req.Slot > maxSlots {
			sendJSON(w, 400, map[string]string{"error": "invalid slot or deviceId"})
			return
		}
		mu.Lock()
		defer mu.Unlock()
		pruneStale()
		if h, ok := slots[req.Slot]; ok && h.deviceID != req.DeviceID {
			st := snapshot()
			st.Error = "slot already taken"
			sendJSON(w, 409, st)
			return
		}
		// A device owns at most one slot.
		releaseDevice(req.DeviceID)
		slots[req.Slot] = &holder{req.DeviceID, time.Now()}
		sendJSON(w, 200, snapshot())
	})

	mux.HandleFunc("POST /api/heartbeat", func(w http.ResponseWriter, r *http.Request) {
		req := readReq(r)
		mu.Lock()
		defer mu.Unlock()
		h, ok := slots[req.Slot]
		switch {
		case !ok:
			// Slot went stale or the server restarted: take it back.
			slots[req.Slot] = &holder{req.DeviceID, time.Now()}
		case h.deviceID != req.DeviceID:
			st := snapshot()
			st.Error = "slot lost"
			sendJSON(w, 409, st)
			return
		default:
			h.lastSeen = time.Now()
		}
		sendJSON(w, 200, snapshot())
	})

	mux.HandleFunc("POST /api/release", func(w http.ResponseWriter, r *http.Request) {
		req := readReq(r)
		mu.Lock()
		defer mu.Unlock()
		releaseDevice(req.DeviceID)
		sendJSON(w, 200, snapshot())
	})

	static, _ := fs.Sub(publicFS, "public")
	mux.Handle("/", http.FileServerFS(static))

	port := strconv.Itoa(envInt("PORT", 8080))
	log.Printf("Santa Walk listening on all interfaces, port %s. Open one of these on each monitor:", port)
	log.Printf("  http://localhost:%s/", port)
	for _, ip := range lanIPs() {
		log.Printf("  http://%s:%s/", ip, port)
	}
	log.Fatal(http.ListenAndServe("0.0.0.0:"+port, mux))
}

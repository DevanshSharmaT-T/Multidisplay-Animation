// Santa Walk — single-binary server for the multi-monitor wallpaper page.
package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strconv"
)

//go:embed public
var publicFS embed.FS

func envInt(key string, def int) int {
	if n, err := strconv.Atoi(os.Getenv(key)); err == nil && n > 0 {
		return n
	}
	return def
}

func main() {
	mux := http.NewServeMux()

	static, _ := fs.Sub(publicFS, "public")
	mux.Handle("/", http.FileServerFS(static))

	port := strconv.Itoa(envInt("PORT", 8080))
	log.Printf("Santa Walk listening on http://localhost:%s/", port)
	log.Fatal(http.ListenAndServe("0.0.0.0:"+port, mux))
}

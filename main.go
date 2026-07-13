package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/upaya-ovca/ptree-dns/internal/proctree"
)

func main() {
	name := flag.String("name", "", "case-insensitive process name filter")
	depth := flag.Int("depth", 0, "maximum depth below the root; 0 is unlimited")
	rootPID := flag.Int("root", 1, "root pid to render")
	listen := flag.String("listen", "", "optional host:port for an HTTP /tree endpoint")
	flag.Parse()

	if *depth < 0 {
		fmt.Fprintln(os.Stderr, "depth must be non-negative")
		os.Exit(2)
	}
	if *rootPID <= 0 {
		fmt.Fprintln(os.Stderr, "root must be a positive pid")
		os.Exit(2)
	}

	root, err := proctree.Load(*rootPID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load process tree: %v\n", err)
		os.Exit(1)
	}

	tree := proctree.Filter(root, *name, *depth)
	output := proctree.Render(tree)
	if *listen == "" {
		fmt.Print(output)
		return
	}
	if err := serve(*listen, output); err != nil {
		fmt.Fprintf(os.Stderr, "serve tree: %v\n", err)
		os.Exit(1)
	}
}

func serve(addr, tree string) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/tree", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprint(w, tree)
	})
	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("serving /tree on %s", addr)
	return srv.ListenAndServe()
}

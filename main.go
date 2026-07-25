package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"sort"
	"strings"

	railway "github.com/kartikgola/opentelemetry-resource-detector-railway"
	"go.opentelemetry.io/otel/sdk/resource"
)

func detectResource(ctx context.Context) (*resource.Resource, error) {
	return resource.New(ctx, resource.WithDetectors(railway.NewResourceDetector()))
}

func formatAttributes(res *resource.Resource) string {
	attrs := res.Attributes()
	sort.Slice(attrs, func(i, j int) bool { return attrs[i].Key < attrs[j].Key })

	if len(attrs) == 0 {
		return "(no attributes detected - not running on Railway?)"
	}

	var b strings.Builder
	for _, kv := range attrs {
		fmt.Fprintf(&b, "  %s = %s\n", kv.Key, kv.Value.Emit())
	}
	return b.String()
}

// formatRawRailwayEnv prints every RAILWAY_*-prefixed environment variable,
// regardless of whether the detector maps it to a resource attribute -
// useful for seeing what Railway injects vs. what the detector surfaces.
func formatRawRailwayEnv() string {
	var vars []string
	for _, e := range os.Environ() {
		if strings.HasPrefix(e, "RAILWAY_") {
			vars = append(vars, e)
		}
	}
	sort.Strings(vars)

	if len(vars) == 0 {
		return "(no RAILWAY_* environment variables found)"
	}

	var b strings.Builder
	for _, v := range vars {
		fmt.Fprintf(&b, "  %s\n", v)
	}
	return b.String()
}

func main() {
	ctx := context.Background()

	res, err := detectResource(ctx)
	if err != nil {
		log.Fatalf("failed to detect resource: %v", err)
	}

	log.Println("OTEL Railway resource detector - detected attributes:")
	log.Print(formatAttributes(res))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		res, err := detectResource(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintln(w, "OTEL Railway resource detector - detected attributes:")
		fmt.Fprint(w, formatAttributes(res))
	})

	http.HandleFunc("/debug", func(w http.ResponseWriter, r *http.Request) {
		res, err := detectResource(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintln(w, "Detected resource attributes:")
		fmt.Fprint(w, formatAttributes(res))
		fmt.Fprintln(w)
		fmt.Fprintln(w, "Raw RAILWAY_* environment variables:")
		fmt.Fprint(w, formatRawRailwayEnv())
	})

	log.Printf("listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

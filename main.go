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

	log.Printf("listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

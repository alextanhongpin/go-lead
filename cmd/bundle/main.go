// Command bundle bundles the multi-file OpenAPI spec in api/docs into a single
// document, then generates Go models, a Go client and an HTML docs page from it.
//
//	go run ./cmd/bundle -in api/docs/openapi.yaml -out api/gen
package main

import (
	"bytes"
	"flag"
	"fmt"
	"html/template"
	"log"
	"os"
	"path/filepath"

	"github.com/pb33f/libopenapi"
	"github.com/pb33f/libopenapi/bundler"
	"github.com/pb33f/libopenapi/datamodel"
	"github.com/pb33f/libopenapi/generator/golang"
	"github.com/pb33f/libopenapi/generator/sdk/gosdk"
)

func main() {
	in := flag.String("in", "api/docs/openapi.yaml", "root OpenAPI file")
	out := flag.String("out", "api/gen", "output directory")
	pkg := flag.String("pkg", "apiclient", "package name for generated Go code")
	flag.Parse()

	if err := run(*in, *out, *pkg); err != nil {
		log.Fatal(err)
	}
}

func run(in, out, pkg string) error {
	spec, err := os.ReadFile(in)
	if err != nil {
		return err
	}

	// 1. Bundle. BasePath must be the directory holding the root file, so
	// relative $refs like paths/users.yaml resolve against it.
	cfg := &datamodel.DocumentConfiguration{
		BasePath:            filepath.Dir(in),
		AllowFileReferences: true,
	}
	// Composed (not inline) bundling lifts every external file into
	// #/components/*, keeping names like User and Error. The generators
	// need named components to produce named Go types.
	bundled, err := bundler.BundleBytesComposed(spec, cfg, &bundler.BundleCompositionConfig{
		StrictValidation: true,
	})
	if err != nil {
		return fmt.Errorf("bundle: %w", err)
	}

	// 2. Rebuild a model from the self-contained bundle for the generators.
	doc, err := libopenapi.NewDocument(bundled)
	if err != nil {
		return err
	}
	v3, err := doc.BuildV3Model()
	if err != nil {
		return fmt.Errorf("build model: %w", err)
	}
	specJSON, err := v3.Model.RenderJSON("  ")
	if err != nil {
		return err
	}

	files := map[string][]byte{
		"openapi.yaml": bundled,
		"openapi.json": specJSON,
	}

	// Shared model options for both generators.
	modelOpts := []golang.Option{
		golang.WithFormatMapping("date-time", "time.Time", "time"),
	}

	// 3a. Models only (component schemas -> Go structs).
	models, err := golang.NewGenerator(append(modelOpts, golang.WithPackageName(pkg+"model"))...).
		RenderSchemas(v3.Model.Components.Schemas)
	if err != nil {
		return fmt.Errorf("models: %w", err)
	}
	files[filepath.Join(pkg+"model", "models.gen.go")] = models.Source
	for _, d := range models.Diagnostics {
		log.Printf("models: %+v", d)
	}

	// 3b. Full client SDK (models + resource-oriented HTTP client).
	client, err := gosdk.Generate(&v3.Model, gosdk.Options{PackageName: pkg, Models: modelOpts})
	if err != nil {
		return fmt.Errorf("client: %w", err)
	}
	for _, f := range client.Files {
		files[filepath.Join(pkg, f.Path)] = f.Content
	}
	for _, d := range client.Diagnostics {
		log.Printf("client: %+v", d)
	}

	// 4. HTML docs. libopenapi has no HTML renderer, so embed the bundled
	// spec in a static Redoc page (no server or network fetch for the spec).
	var html bytes.Buffer
	if err := docsTmpl.Execute(&html, map[string]any{
		"Title": v3.Model.Info.Title,
		"Spec":  template.JS(specJSON),
	}); err != nil {
		return err
	}
	files["index.html"] = html.Bytes()

	for name, b := range files {
		p := filepath.Join(out, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, b, 0o644); err != nil {
			return err
		}
		log.Printf("wrote %s", p)
	}
	return nil
}

var docsTmpl = template.Must(template.New("docs").Parse(`<!doctype html>
<html>
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>{{.Title}}</title>
</head>
<body>
  <div id="redoc"></div>
  <script src="https://cdn.jsdelivr.net/npm/redoc@2.5.0/bundles/redoc.standalone.js"></script>
  <script>Redoc.init({{.Spec}}, {}, document.getElementById("redoc"));</script>
</body>
</html>
`))

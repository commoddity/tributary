package contract_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/commoddity/tributary/backend/contract"
)

func TestPublishedSchema(t *testing.T) {
	src, err := os.ReadFile("../schemas/document.v1.json")
	if err != nil {
		t.Fatal(err)
	}
	published, err := os.ReadFile("../../docs/public/schemas/document.v1.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(src, published) {
		t.Fatal("docs/public/schemas/document.v1.json differs from backend/schemas/document.v1.json")
	}
}

func TestSchemaAgrees(t *testing.T) {
	path, err := filepath.Abs("../schemas/document.v1.json")
	if err != nil {
		t.Fatal(err)
	}
	schema, err := jsonschema.NewCompiler().Compile(path)
	if err != nil {
		t.Fatalf("compile schema: %v", err)
	}
	for _, dir := range []string{"accept", "reject"} {
		files, err := filepath.Glob(filepath.Join("testdata", dir, "*.json"))
		if err != nil || len(files) == 0 {
			t.Fatalf("no fixtures in %s: %v", dir, err)
		}
		for _, file := range files {
			t.Run(dir+"/"+filepath.Base(file), func(t *testing.T) {
				raw, err := os.ReadFile(file)
				if err != nil {
					t.Fatal(err)
				}
				inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
				if err != nil {
					t.Fatal(err)
				}
				schemaErr := schema.Validate(inst)
				_, goErr := contract.Validate(raw, maxBytes)
				wantValid := dir == "accept"
				if (schemaErr == nil) != wantValid {
					t.Fatalf("schema valid = %v, want %v: %v", schemaErr == nil, wantValid, schemaErr)
				}
				if (goErr == nil) != wantValid {
					t.Fatalf("Validate valid = %v, want %v: %v", goErr == nil, wantValid, goErr)
				}
			})
		}
	}
}

package schema

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/xeipuuv/gojsonschema"
)

func TestFileSpecSchema(t *testing.T) {
	// Load File Spec schema
	schema, err := os.ReadFile("filespec-schema.json")
	assert.NoError(t, err)
	schemaLoader := gojsonschema.NewBytesLoader(schema)

	// Validate all specs in ../testdata/filespecs against the filespec-schema.json
	assert.NoError(t,
		filepath.Walk(filepath.Join("..", "testdata", "filespecs"), func(path string, info os.FileInfo, err error) error {
			assert.NoError(t, err)
			if info.IsDir() {
				return nil
			}

			//#nosec G122 -- test code walking controlled testdata directory
			specFileContent, err := os.ReadFile(path)
			assert.NoError(t, err)
			documentLoader := gojsonschema.NewBytesLoader(specFileContent)
			result, err := gojsonschema.Validate(schemaLoader, documentLoader)
			assert.NoError(t, err)
			assert.True(t, result.Valid(), result.Errors())
			return nil
		}))
}

const draft07MetaSchemaURI = "http://json-schema.org/draft-07/schema#"

func loadSchemaMap(t *testing.T) map[string]interface{} {
	content, err := os.ReadFile("filespec-schema.json")
	assert.NoError(t, err)
	var schemaMap map[string]interface{}
	assert.NoError(t, json.Unmarshal(content, &schemaMap))
	return schemaMap
}

// The schema must itself be a valid JSON Schema of the draft it declares, otherwise editors such as VS Code reject it.
func TestFileSpecSchemaIsValidDraft07(t *testing.T) {
	schemaMap := loadSchemaMap(t)
	assert.Equal(t, draft07MetaSchemaURI, schemaMap["$schema"], "$schema must be the canonical draft-07 URI")

	// Compiling validates the schema against the draft-07 meta-schema and resolves every $ref.
	sl := gojsonschema.NewSchemaLoader()
	sl.Validate = true
	_, err := sl.Compile(gojsonschema.NewGoLoader(schemaMap))
	assert.NoError(t, err)

	// Draft-07 root keywords only; custom roots like "$file" are not resolvable by strict validators.
	allowed := map[string]bool{"$schema": true, "$id": true, "type": true, "title": true, "description": true,
		"additionalProperties": true, "properties": true, "definitions": true, "required": true}
	for key := range schemaMap {
		assert.True(t, allowed[key], "unexpected root keyword %q in schema", key)
	}
}

// Every $ref must be a local JSON pointer that points to an existing node under "definitions".
func TestFileSpecSchemaRefsResolve(t *testing.T) {
	schemaMap := loadSchemaMap(t)
	refs := collectRefs(schemaMap, nil)
	assert.NotEmpty(t, refs)
	for _, ref := range refs {
		assert.True(t, strings.HasPrefix(ref, "#/definitions/"), "$ref %q must point into #/definitions", ref)
		var node interface{} = schemaMap
		for _, part := range strings.Split(strings.TrimPrefix(ref, "#/"), "/") {
			m, ok := node.(map[string]interface{})
			assert.True(t, ok, "$ref %q does not resolve", ref)
			if !ok {
				break
			}
			node, ok = m[part]
			assert.True(t, ok, "$ref %q does not resolve (missing %q)", ref, part)
			if !ok {
				break
			}
		}
	}
}

func collectRefs(node interface{}, refs []string) []string {
	switch v := node.(type) {
	case map[string]interface{}:
		for key, child := range v {
			if ref, ok := child.(string); ok && key == "$ref" {
				refs = append(refs, ref)
			} else {
				refs = collectRefs(child, refs)
			}
		}
	case []interface{}:
		for _, child := range v {
			refs = collectRefs(child, refs)
		}
	}
	return refs
}

// The schema must actually enforce the file item rules, i.e. the $ref'd definition is applied.
func TestFileSpecSchemaRejectsInvalidSpecs(t *testing.T) {
	schemaContent, err := os.ReadFile("filespec-schema.json")
	assert.NoError(t, err)
	schemaLoader := gojsonschema.NewBytesLoader(schemaContent)

	testCases := []struct {
		name  string
		spec  string
		valid bool
	}{
		{"valid pattern", `{"files":[{"pattern":"repo/*","target":"out/"}]}`, true},
		{"unknown file property", `{"files":[{"pattern":"repo/*","bogus":"x"}]}`, false},
		{"pattern and aql together", `{"files":[{"pattern":"a","aql":{"items.find":{}}}]}`, false},
		{"no pattern, aql, build or bundle", `{"files":[{"target":"out/"}]}`, false},
		{"unknown root property", `{"files":[{"pattern":"a"}],"bogus":1}`, false},
		{"empty files", `{"files":[]}`, false},
		{"files not an array", `{"files":{"pattern":"a"}}`, false},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := gojsonschema.Validate(schemaLoader, gojsonschema.NewStringLoader(tc.spec))
			assert.NoError(t, err)
			assert.Equal(t, tc.valid, result.Valid(), result.Errors())
		})
	}
}

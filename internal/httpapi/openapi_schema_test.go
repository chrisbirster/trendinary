package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

type contractObject = map[string]any

const (
	maxContractSpecBytes     = 2 << 20
	maxContractResponseBytes = 4 << 20
	maxContractDepth         = 64
)

func decodeContractJSON(
	data []byte,
) (any, error) {
	decoder := json.NewDecoder(
		bytes.NewReader(data),
	)

	decoder.UseNumber()

	var value any

	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}

	var trailing any

	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf(
				"multiple JSON values",
			)
		}

		return nil, err
	}

	return value, nil
}

func contractMap(
	value any,
) (contractObject, error) {
	object, ok := value.(map[string]any)

	if !ok {
		return nil, fmt.Errorf(
			"expected object, got %T",
			value,
		)
	}

	return object, nil
}

func loadOpenAPIContract(
	t *testing.T,
) contractObject {
	t.Helper()

	path := filepath.Join(
		"..",
		"..",
		"docs",
		"openapi.yaml",
	)

	info, err := os.Stat(path)

	if err != nil {
		t.Fatal(err)
	}

	if info.Size() > maxContractSpecBytes {
		t.Fatal(
			"OpenAPI document exceeds test byte budget",
		)
	}

	data, err := os.ReadFile(path)

	if err != nil {
		t.Fatal(err)
	}

	value, err := decodeContractJSON(data)

	if err != nil {
		t.Fatalf(
			"OpenAPI must use JSON-compatible YAML: %v",
			err,
		)
	}

	document, err := contractMap(value)

	if err != nil {
		t.Fatal(err)
	}

	if document["openapi"] != "3.1.0" {
		t.Fatalf(
			"unsupported OpenAPI version: %v",
			document["openapi"],
		)
	}

	return document
}

func contractReference(
	document contractObject,
	ref string,
) (any, error) {
	if !strings.HasPrefix(ref, "#/") {
		return nil, fmt.Errorf(
			"external reference not supported: %q",
			ref,
		)
	}

	var current any = document

	for _, part := range strings.Split(
		strings.TrimPrefix(ref, "#/"),
		"/",
	) {
		part = strings.ReplaceAll(
			part,
			"~1",
			"/",
		)

		part = strings.ReplaceAll(
			part,
			"~0",
			"~",
		)

		object, err := contractMap(current)

		if err != nil {
			return nil, fmt.Errorf(
				"invalid reference %q: %w",
				ref,
				err,
			)
		}

		value, exists := object[part]

		if !exists {
			return nil, fmt.Errorf(
				"unresolved reference %q",
				ref,
			)
		}

		current = value
	}

	return current, nil
}

func resolveContractObject(
	document contractObject,
	value any,
) (contractObject, error) {
	for depth := 0; depth < maxContractDepth; depth++ {
		object, err := contractMap(value)

		if err != nil {
			return nil, err
		}

		ref, exists := object["$ref"]

		if !exists {
			return object, nil
		}

		path, ok := ref.(string)

		if !ok {
			return nil, fmt.Errorf(
				"invalid reference type",
			)
		}

		value, err = contractReference(
			document,
			path,
		)

		if err != nil {
			return nil, err
		}
	}

	return nil, fmt.Errorf(
		"reference depth exceeded",
	)
}

func contractChild(
	parent contractObject,
	key string,
) (contractObject, error) {
	value, exists := parent[key]

	if !exists {
		return nil, fmt.Errorf(
			"missing object %q",
			key,
		)
	}

	return contractMap(value)
}

func contractNumber(
	value any,
) (*big.Rat, bool) {
	number, ok := value.(json.Number)

	if !ok {
		return nil, false
	}

	// Prevent unreasonable exponent or precision
	// requests from allocating enormous integers.
	if len(number.String()) > 128 {
		return nil, false
	}

	if index := strings.IndexAny(
		number.String(),
		"eE",
	); index >= 0 {
		exponent, err := strconv.Atoi(
			number.String()[index+1:],
		)

		if err != nil ||
			exponent > 308 ||
			exponent < -308 {
			return nil, false
		}
	}

	return new(big.Rat).SetString(
		number.String(),
	)
}

func contractTypeMatches(
	expected string,
	value any,
) bool {
	switch expected {
	case "null":
		return value == nil

	case "object":
		_, ok := value.(map[string]any)
		return ok

	case "array":
		_, ok := value.([]any)
		return ok

	case "string":
		_, ok := value.(string)
		return ok

	case "boolean":
		_, ok := value.(bool)
		return ok

	case "number":
		_, ok := contractNumber(value)
		return ok

	case "integer":
		number, ok := contractNumber(value)

		return ok && number.IsInt()

	default:
		return false
	}
}

func validateContractType(
	expected any,
	value any,
) bool {
	switch types := expected.(type) {
	case string:
		return contractTypeMatches(
			types,
			value,
		)

	case []any:
		for _, item := range types {
			name, ok := item.(string)

			if ok &&
				contractTypeMatches(name, value) {
				return true
			}
		}
	}

	return false
}

func equalContractValue(
	left any,
	right any,
) bool {
	leftNumber, leftOK := contractNumber(left)
	rightNumber, rightOK := contractNumber(right)

	if leftOK && rightOK {
		return leftNumber.Cmp(rightNumber) == 0
	}

	return reflect.DeepEqual(left, right)
}

// validateContractSchema validates the deliberately
// limited JSON Schema vocabulary used by openapi.yaml.
//
// Unsupported keywords fail closed instead of silently
// weakening future contract assertions.
func validateContractSchema(
	document contractObject,
	schema contractObject,
	value any,
	path string,
	depth int,
) error {
	if depth > maxContractDepth {
		return fmt.Errorf(
			"%s: schema depth exceeded",
			path,
		)
	}

	for keyword := range schema {
		switch keyword {
		case "$ref",
			"type",
			"required",
			"properties",
			"items",
			"additionalProperties",
			"allOf",
			"const",
			"enum",
			"minimum",
			"maximum",
			"minLength",
			"maxLength",
			"format",
			"description",
			"title",
			"default",
			"examples",
			"deprecated",
			"readOnly",
			"writeOnly":

		default:
			return fmt.Errorf(
				"%s: unsupported schema keyword %q",
				path,
				keyword,
			)
		}
	}

	if ref, exists := schema["$ref"]; exists {
		reference, ok := ref.(string)

		if !ok {
			return fmt.Errorf(
				"%s: invalid reference",
				path,
			)
		}

		target, err := contractReference(
			document,
			reference,
		)

		if err != nil {
			return err
		}

		resolved, err := contractMap(target)

		if err != nil {
			return err
		}

		if err := validateContractSchema(
			document,
			resolved,
			value,
			path,
			depth+1,
		); err != nil {
			return err
		}
	}

	if expected, exists := schema["type"]; exists {
		if !validateContractType(
			expected,
			value,
		) {
			return fmt.Errorf(
				"%s: expected type %v, got %T",
				path,
				expected,
				value,
			)
		}
	}

	if constant, exists := schema["const"]; exists {
		if !equalContractValue(
			constant,
			value,
		) {
			return fmt.Errorf(
				"%s: unexpected constant value",
				path,
			)
		}
	}

	if raw, exists := schema["enum"]; exists {
		values, ok := raw.([]any)

		if !ok {
			return fmt.Errorf(
				"%s: invalid enum",
				path,
			)
		}

		found := false

		for _, allowed := range values {
			if equalContractValue(
				allowed,
				value,
			) {
				found = true
				break
			}
		}

		if !found {
			return fmt.Errorf(
				"%s: value outside enum",
				path,
			)
		}
	}

	if raw, exists := schema["allOf"]; exists {
		children, ok := raw.([]any)

		if !ok {
			return fmt.Errorf(
				"%s: invalid allOf",
				path,
			)
		}

		for _, child := range children {
			object, err := contractMap(child)

			if err != nil {
				return err
			}

			if err := validateContractSchema(
				document,
				object,
				value,
				path,
				depth+1,
			); err != nil {
				return err
			}
		}
	}

	if number, ok := contractNumber(value); ok {
		for _, keyword := range []string{
			"minimum",
			"maximum",
		} {
			raw, exists := schema[keyword]

			if !exists {
				continue
			}

			bound, ok := contractNumber(raw)

			if !ok {
				return fmt.Errorf(
					"%s: invalid numeric bound",
					path,
				)
			}

			comparison := number.Cmp(bound)

			if keyword == "minimum" &&
				comparison < 0 {
				return fmt.Errorf(
					"%s: number below minimum",
					path,
				)
			}

			if keyword == "maximum" &&
				comparison > 0 {
				return fmt.Errorf(
					"%s: number above maximum",
					path,
				)
			}
		}
	}

	if text, ok := value.(string); ok {
		length := utf8.RuneCountInString(text)

		for _, keyword := range []string{
			"minLength",
			"maxLength",
		} {
			raw, exists := schema[keyword]

			if !exists {
				continue
			}

			bound, ok := raw.(json.Number)

			if !ok {
				return fmt.Errorf(
					"%s: invalid length bound",
					path,
				)
			}

			n, err := bound.Int64()

			if err != nil || n < 0 {
				return fmt.Errorf(
					"%s: invalid length bound",
					path,
				)
			}

			if keyword == "minLength" &&
				int64(length) < n {
				return fmt.Errorf(
					"%s: string too short",
					path,
				)
			}

			if keyword == "maxLength" &&
				int64(length) > n {
				return fmt.Errorf(
					"%s: string too long",
					path,
				)
			}
		}

		if raw, exists := schema["format"]; exists {
			switch raw {
			case "date-time":
				if _, err := time.Parse(
					time.RFC3339Nano,
					text,
				); err != nil {
					return fmt.Errorf(
						"%s: invalid RFC3339 timestamp",
						path,
					)
				}

			default:
				return fmt.Errorf(
					"%s: unsupported format %v",
					path,
					raw,
				)
			}
		}
	}

	if object, ok := value.(map[string]any); ok {
		if err := validateContractProperties(
			document,
			schema,
			object,
			path,
			depth,
		); err != nil {
			return err
		}
	}

	if array, ok := value.([]any); ok {
		if raw, exists := schema["items"]; exists {
			itemSchema, err := contractMap(raw)

			if err != nil {
				return err
			}

			for index, item := range array {
				if err := validateContractSchema(
					document,
					itemSchema,
					item,
					fmt.Sprintf(
						"%s[%d]",
						path,
						index,
					),
					depth+1,
				); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

func validateContractProperties(
	document contractObject,
	schema contractObject,
	value contractObject,
	path string,
	depth int,
) error {
	if raw, exists := schema["required"]; exists {
		fields, ok := raw.([]any)

		if !ok {
			return fmt.Errorf(
				"%s: invalid required fields",
				path,
			)
		}

		for _, field := range fields {
			name, ok := field.(string)

			if !ok {
				return fmt.Errorf(
					"%s: invalid required field",
					path,
				)
			}

			if _, exists := value[name]; !exists {
				return fmt.Errorf(
					"%s.%s: required field missing",
					path,
					name,
				)
			}
		}
	}

	properties := contractObject{}

	if raw, exists := schema["properties"]; exists {
		var err error

		properties, err = contractMap(raw)

		if err != nil {
			return err
		}
	}

	for name, actual := range value {
		if raw, exists := properties[name]; exists {
			property, err := contractMap(raw)

			if err != nil {
				return err
			}

			if err := validateContractSchema(
				document,
				property,
				actual,
				path+"."+name,
				depth+1,
			); err != nil {
				return err
			}

			continue
		}

		additional, exists :=
			schema["additionalProperties"]

		if !exists {
			continue
		}

		switch rule := additional.(type) {
		case bool:
			if !rule {
				return fmt.Errorf(
					"%s.%s: unexpected property",
					path,
					name,
				)
			}

		case map[string]any:
			if err := validateContractSchema(
				document,
				rule,
				actual,
				path+"."+name,
				depth+1,
			); err != nil {
				return err
			}

		default:
			return fmt.Errorf(
				"%s: invalid additionalProperties",
				path,
			)
		}
	}

	return nil
}

func validateContractReferences(
	document contractObject,
	value any,
	depth int,
) error {
	if depth > maxContractDepth {
		return fmt.Errorf(
			"document depth exceeded",
		)
	}

	switch current := value.(type) {
	case map[string]any:
		if raw, exists := current["$ref"]; exists {
			ref, ok := raw.(string)

			if !ok {
				return fmt.Errorf(
					"invalid reference",
				)
			}

			if _, err := contractReference(
				document,
				ref,
			); err != nil {
				return err
			}
		}

		for _, child := range current {
			if err := validateContractReferences(
				document,
				child,
				depth+1,
			); err != nil {
				return err
			}
		}

	case []any:
		for _, child := range current {
			if err := validateContractReferences(
				document,
				child,
				depth+1,
			); err != nil {
				return err
			}
		}
	}

	return nil
}

func TestOpenAPIReferencesResolve(
	t *testing.T,
) {
	document := loadOpenAPIContract(t)

	if err := validateContractReferences(
		document,
		document,
		0,
	); err != nil {
		t.Fatal(err)
	}
}

func TestOpenAPIValidatorRejectsResponseDrift(
	t *testing.T,
) {
	document := loadOpenAPIContract(t)

	schema := contractObject{
		"type": "object",

		"required": []any{
			"data",
		},

		"properties": contractObject{
			"data": contractObject{
				"type": "object",

				"required": []any{
					"score",
					"name",
				},

				"properties": contractObject{
					"score": contractObject{
						"$ref": "#/components/schemas/ScoreValue",
					},

					"name": contractObject{
						"type": "string",
					},
				},
			},
		},
	}

	tests := []struct {
		name  string
		value string
		valid bool
	}{
		{
			"valid response",
			`{"data":{"score":80,"name":"Trend"}}`,
			true,
		},
		{
			"additive response field",
			`{"data":{"score":80,"name":"Trend","new_field":true}}`,
			true,
		},
		{
			"renamed field",
			`{"data":{"rating":80,"name":"Trend"}}`,
			false,
		},
		{
			"removed envelope",
			`{"score":80,"name":"Trend"}`,
			false,
		},
		{
			"wrong numeric type",
			`{"data":{"score":"80","name":"Trend"}}`,
			false,
		},
		{
			"fractional integer",
			`{"data":{"score":80.5,"name":"Trend"}}`,
			false,
		},
		{
			"score out of range",
			`{"data":{"score":101,"name":"Trend"}}`,
			false,
		},
		{
			"null required string",
			`{"data":{"score":80,"name":null}}`,
			false,
		},
		{
			"wrong nested type",
			`{"data":[]}`,
			false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			value, err := decodeContractJSON(
				[]byte(test.value),
			)

			if err != nil {
				t.Fatal(err)
			}

			err = validateContractSchema(
				document,
				schema,
				value,
				"$",
				0,
			)

			if (err == nil) != test.valid {
				t.Fatalf(
					"valid=%t, error=%v",
					test.valid,
					err,
				)
			}
		})
	}
}

func TestOpenAPIValidatorSupportsNullCollections(
	t *testing.T,
) {
	document := loadOpenAPIContract(t)

	schema := contractObject{
		"type": []any{
			"array",
			"null",
		},

		"items": contractObject{
			"type": "string",
		},
	}

	for _, raw := range []string{
		`null`,
		`[]`,
		`["Bluesky","Mastodon"]`,
	} {
		value, err := decodeContractJSON(
			[]byte(raw),
		)

		if err != nil {
			t.Fatal(err)
		}

		if err := validateContractSchema(
			document,
			schema,
			value,
			"$",
			0,
		); err != nil {
			t.Fatal(err)
		}
	}
}

func TestOpenAPIValidatorPreservesLargeIntegers(
	t *testing.T,
) {
	document := loadOpenAPIContract(t)

	value, err := decodeContractJSON(
		[]byte("18446744073709551615"),
	)

	if err != nil {
		t.Fatal(err)
	}

	schema := contractObject{
		"type": "integer",
	}

	if err := validateContractSchema(
		document,
		schema,
		value,
		"$",
		0,
	); err != nil {
		t.Fatal(err)
	}
}

func TestOpenAPIValidatorRejectsUnsupportedKeywords(
	t *testing.T,
) {
	document := loadOpenAPIContract(t)

	schema := contractObject{
		"type": "string",

		"unsupported_constraint": true,
	}

	if err := validateContractSchema(
		document,
		schema,
		"hello",
		"$",
		0,
	); err == nil {
		t.Fatal(
			"unsupported constraint silently ignored",
		)
	}
}

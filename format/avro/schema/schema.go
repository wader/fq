package schema

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

const (
	ARRAY   = "array"
	BOOLEAN = "boolean"
	BYTES   = "bytes"
	DOUBLE  = "double"
	ENUM    = "enum"
	FIXED   = "fixed"
	FLOAT   = "float"
	INT     = "int"
	LONG    = "long"
	MAP     = "map"
	NULL    = "null"
	RECORD  = "record"
	STRING  = "string"
	UNION   = "union" // avro spec doesn't treat unions like this, but makes it easier for us
	NAMED   = "named" // reference to a record, enum or fixed by name, see SimplifiedSchema.Named
)

type SimplifiedSchema struct {
	Type        string            `json:"type"`
	Name        string            `json:"name"`
	LogicalType string            `json:"logicalType,omitempty"`
	Size        int               `json:"size,omitempty"`
	Scale       int               `json:"scale,omitempty"`
	Precision   int               `json:"precision,omitempty"`
	Items       *SimplifiedSchema `json:"items,omitempty"`
	Fields      []Field           `json:"fields,omitempty"`
	Symbols     []string          `json:"symbols,omitempty"`
	Values      *SimplifiedSchema `json:"values,omitempty"`
	UnionTypes  []SimplifiedSchema
	// Schema that a named reference refers to. Can refer to a schema that it is part of, for example the next field of
	// a linked list, so has to be used lazily.
	Named *SimplifiedSchema `json:"-"`
	// Choosing not to handle Default as it adds a lot of complexity and this is used for showing the binary
	// representation of the data, not fully parsing it. See https://github.com/linkedin/goavro/blob/master/record.go
	// for how it could be handled.
}

type Field struct {
	Name string
	Type SimplifiedSchema
}

func FromSchemaString(schemaString string) (SimplifiedSchema, error) {
	var jsonSchema any
	if err := json.Unmarshal([]byte(schemaString), &jsonSchema); err != nil {
		return SimplifiedSchema{}, fmt.Errorf("failed to unmarshal header schema: %w", err)
	}

	return From(jsonSchema)
}

func From(schema any) (SimplifiedSchema, error) {
	return parser{names: map[string]*SimplifiedSchema{}}.from(schema, "")
}

type parser struct {
	names map[string]*SimplifiedSchema // full name to record, enum or fixed
}

// fullName returns full name including namespace. A name with dots is already a full name.
func fullName(name string, namespace string) string {
	if namespace == "" || strings.Contains(name, ".") {
		return name
	}
	return namespace + "." + name
}

func isPrimitive(typ string) bool {
	switch typ {
	case BOOLEAN, BYTES, DOUBLE, FLOAT, INT, LONG, NULL, STRING:
		return true
	default:
		return false
	}
}

// from parses schema, namespace is the namespace of the closest enclosing named type
func (p parser) from(schema any, namespace string) (SimplifiedSchema, error) {
	if schema == nil {
		return SimplifiedSchema{}, errors.New("schema cannot be nil")
	}
	var s SimplifiedSchema
	switch v := schema.(type) {
	case []any:
		s.Type = UNION
		for _, i := range v {
			unionType, err := p.from(i, namespace)
			if err != nil {
				return s, fmt.Errorf("failed parsing union type: %w", err)
			}
			if unionType.Type == UNION {
				return s, errors.New("sub-unions are not supported")
			}
			s.UnionTypes = append(s.UnionTypes, unionType)
		}
	case string:
		if isPrimitive(v) {
			s.Type = v
			return s, nil
		}
		named, ok := p.names[fullName(v, namespace)]
		if !ok {
			return s, fmt.Errorf("unknown type: %s", v)
		}
		s.Type = NAMED
		s.Named = named
	case map[string]any:
		var err error
		if s.Type, err = getString(v, "type", true); err != nil {
			return s, err
		}
		switch s.Type {
		case ARRAY, ENUM, FIXED, MAP, RECORD:
		default:
			if !isPrimitive(s.Type) {
				return p.from(s.Type, namespace)
			}
		}
		if s.Name, err = getString(v, "name", false); err != nil {
			return s, err
		}
		if s.LogicalType, err = getString(v, "logicalType", false); err != nil {
			return s, err
		}
		if s.Scale, err = getInt(v, "scale", false); err != nil {
			return s, err
		}
		if s.Precision, err = getInt(v, "precision", false); err != nil {
			return s, err
		}
		if s.Size, err = getInt(v, "size", false); err != nil {
			return s, err
		}

		var named *SimplifiedSchema
		if s.Type == RECORD || s.Type == ENUM || s.Type == FIXED {
			if s.Name == "" {
				return s, fmt.Errorf("name is required for %s", s.Type)
			}
			ns, err := getString(v, "namespace", false)
			if err != nil {
				return s, err
			}
			if ns == "" {
				ns = namespace
			}
			name := fullName(s.Name, ns)
			namespace = name[:max(strings.LastIndex(name, "."), 0)]

			// add before parsing fields as they can refer to this type
			named = &SimplifiedSchema{}
			p.names[name] = named
			defer func() { *named = s }()
		}

		if s.Type == RECORD {
			if s.Fields, err = p.getFields(v, namespace); err != nil {
				return s, fmt.Errorf("failed parsing fields: %w", err)
			}
			if hasField(s, named, map[*SimplifiedSchema]bool{}) {
				return s, fmt.Errorf("record %s always contains itself", s.Name)
			}
		} else if s.Type == ENUM {
			if s.Symbols, err = getSymbols(v); err != nil {
				return s, fmt.Errorf("failed parsing symbols: %w", err)
			}
		} else if s.Type == ARRAY {
			if s.Items, err = p.getSchema(v, "items", namespace); err != nil {
				return s, fmt.Errorf("failed parsing items: %w", err)
			}
		} else if s.Type == MAP {
			if s.Values, err = p.getSchema(v, "values", namespace); err != nil {
				return s, fmt.Errorf("failed parsing values: %w", err)
			}
		}
	default:
		return s, errors.New("unknown schema")
	}
	return s, nil
}

// hasField returns true if a value of record s always has a value of named in it. Unions, arrays and maps are not
// followed as they can end a recursion.
func hasField(s SimplifiedSchema, named *SimplifiedSchema, seen map[*SimplifiedSchema]bool) bool {
	for _, f := range s.Fields {
		t := f.Type
		if t.Type == NAMED {
			if t.Named == named {
				return true
			}
			if seen[t.Named] {
				continue
			}
			seen[t.Named] = true
			t = *t.Named
		}
		if hasField(t, named, seen) {
			return true
		}
	}
	return false
}

func (p parser) getSchema(m map[string]any, key string, namespace string) (*SimplifiedSchema, error) {
	vI, ok := m[key]
	if !ok {
		return nil, fmt.Errorf("%s not found", key)
	}
	v, err := p.from(vI, namespace)
	if err != nil {
		return nil, fmt.Errorf("failed parsing %s: %w", key, err)
	}
	return &v, nil
}

func getSymbols(m map[string]any) ([]string, error) {
	vI, ok := m["symbols"]
	if !ok {
		return nil, errors.New("symbols required for enum")
	}
	vA, ok := vI.([]any)
	if !ok {
		return nil, errors.New("symbols must be an array")
	}
	symbols := make([]string, len(vA))
	for i, entry := range vA {
		v, ok := entry.(string)
		if !ok {
			return nil, errors.New("symbols must be an array of strings")
		}
		symbols[i] = v
	}
	return symbols, nil
}

func (p parser) getFields(m map[string]any, namespace string) ([]Field, error) {
	var fields []Field
	var err error

	fieldsI, ok := m["fields"]
	if !ok {
		return fields, errors.New("no fields")
	}
	fieldsAI, ok := fieldsI.([]any)
	if !ok {
		return fields, errors.New("fields is not an array")
	}

	for _, fieldI := range fieldsAI {
		field, ok := fieldI.(map[string]any)
		if !ok {
			return fields, errors.New("field is not a json object")
		}
		var f Field
		f.Name, err = getString(field, "name", true)
		if err != nil {
			return fields, fmt.Errorf("failed parsing field name: %w", err)
		}
		t, ok := field["type"]
		if !ok {
			return fields, errors.New("field type must be a object")
		}

		if f.Type, err = p.from(t, namespace); err != nil {
			return fields, fmt.Errorf("failed parsing field %s type: %w", f.Name, err)
		}
		fields = append(fields, f)
	}
	return fields, nil
}

func getString(m map[string]any, key string, required bool) (string, error) {
	v, ok := m[key]
	if !ok {
		if required {
			return "", fmt.Errorf("%s is required", key)
		}
		return "", nil
	}
	s, ok := v.(string)
	if !ok {
		return "", fmt.Errorf("%s must be a string", key)
	}
	return s, nil
}

func getInt(m map[string]any, key string, required bool) (int, error) {
	v, ok := m[key]
	if !ok {
		if required {
			return 0, fmt.Errorf("%s is required", key)
		}
		return 0, nil
	}
	switch v := v.(type) {
	case int:
		return v, nil
	case int32:
		return int(v), nil
	case int64:
		return int(v), nil
	case float32:
		return int(v), nil
	case float64:
		return int(v), nil
	default:
		return 0, fmt.Errorf("%s must be a int", key)

	}
}

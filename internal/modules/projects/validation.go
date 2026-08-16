package projects

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

const (
	MaxProjectNameLength = 140
	MaxDocBytes          = 15 * 1024 * 1024
	MaxThumbnailBytes    = 350 * 1024
	MaxPages             = 100
	MaxNodes             = 5000
	MaxEdges             = 10000
)

var (
	ErrValidation = errors.New("validacion de proyecto fallida")
	ErrConflict   = errors.New("revision en conflicto")
)

type validationError struct {
	message string
}

func (e validationError) Error() string {
	return e.message
}

func newValidationError(message string) error {
	return fmt.Errorf("%w: %w", ErrValidation, validationError{message: message})
}

func validationMessage(err error) string {
	var detail validationError
	if errors.As(err, &detail) {
		return detail.message
	}
	return err.Error()
}

func normalizeName(name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", newValidationError("name requerido")
	}
	if len(trimmed) > MaxProjectNameLength {
		return "", newValidationError("name demasiado largo")
	}
	return trimmed, nil
}

func validateThumbnailURL(value *string) error {
	if value == nil || *value == "" {
		return nil
	}
	if len(*value) > MaxThumbnailBytes {
		return newValidationError("thumbnail demasiado grande")
	}
	if !strings.HasPrefix(*value, "data:image/jpeg;base64,") &&
		!strings.HasPrefix(*value, "data:image/png;base64,") &&
		!strings.HasPrefix(*value, "data:image/webp;base64,") {
		return newValidationError("thumbnail debe ser data URL de imagen")
	}
	return nil
}

func validateProjectDoc(doc json.RawMessage) error {
	if len(doc) == 0 {
		return newValidationError("doc requerido")
	}
	if len(doc) > MaxDocBytes {
		return newValidationError("doc demasiado grande")
	}

	var envelope map[string]any
	if err := json.Unmarshal(doc, &envelope); err != nil {
		return newValidationError("doc debe ser JSON valido")
	}
	if envelope["format"] != "drwy" {
		return newValidationError("format debe ser drwy")
	}
	if version, ok := envelope["formatVersion"].(float64); !ok || version != 1 {
		return newValidationError("formatVersion no soportado")
	}
	if envelope["app"] != "drawwwy" {
		return newValidationError("app debe ser drawwwy")
	}

	document, ok := envelope["document"].(map[string]any)
	if !ok {
		return newValidationError("document requerido")
	}
	docObject, ok := document["doc"].(map[string]any)
	if !ok {
		return newValidationError("document.doc requerido")
	}
	pages, ok := docObject["pages"].([]any)
	if !ok || len(pages) == 0 {
		return newValidationError("document.doc.pages requerido")
	}
	if len(pages) > MaxPages {
		return newValidationError("demasiadas paginas")
	}
	cur, ok := docObject["cur"].(float64)
	if !ok || cur < 0 || int(cur) >= len(pages) || cur != float64(int(cur)) {
		return newValidationError("pagina actual invalida")
	}

	totalNodes := 0
	totalEdges := 0
	for pageIndex, pageValue := range pages {
		page, ok := pageValue.(map[string]any)
		if !ok {
			return newValidationError(fmt.Sprintf("pagina %d invalida", pageIndex))
		}
		nodes, ok := page["nodes"].([]any)
		if !ok {
			return newValidationError(fmt.Sprintf("nodes invalidos en pagina %d", pageIndex))
		}
		edges, ok := page["edges"].([]any)
		if !ok {
			return newValidationError(fmt.Sprintf("edges invalidos en pagina %d", pageIndex))
		}
		totalNodes += len(nodes)
		totalEdges += len(edges)
		if totalNodes > MaxNodes {
			return newValidationError("demasiados nodos")
		}
		if totalEdges > MaxEdges {
			return newValidationError("demasiadas conexiones")
		}
		if err := validatePageReferences(pageIndex, nodes, edges); err != nil {
			return err
		}
	}

	return nil
}

func validatePageReferences(pageIndex int, nodes []any, edges []any) error {
	nodeIDs := make(map[int64]struct{}, len(nodes))
	for nodeIndex, nodeValue := range nodes {
		node, ok := nodeValue.(map[string]any)
		if !ok {
			return newValidationError(fmt.Sprintf("nodo %d invalido en pagina %d", nodeIndex, pageIndex))
		}
		id, ok := integerField(node, "id")
		if !ok {
			return newValidationError(fmt.Sprintf("id invalido en nodo %d", nodeIndex))
		}
		if _, exists := nodeIDs[id]; exists {
			return newValidationError(fmt.Sprintf("id duplicado en nodo %d", nodeIndex))
		}
		nodeIDs[id] = struct{}{}
		if _, ok := stringField(node, "shape"); !ok {
			return newValidationError(fmt.Sprintf("shape invalido en nodo %d", nodeIndex))
		}
		for _, field := range []string{"x", "y", "w", "h"} {
			value, ok := numberField(node, field)
			if !ok || (field == "w" || field == "h") && value <= 0 {
				return newValidationError(fmt.Sprintf("%s invalido en nodo %d", field, nodeIndex))
			}
		}
	}

	for edgeIndex, edgeValue := range edges {
		edge, ok := edgeValue.(map[string]any)
		if !ok {
			return newValidationError(fmt.Sprintf("edge %d invalido en pagina %d", edgeIndex, pageIndex))
		}
		from, ok := integerField(edge, "from")
		if !ok {
			return newValidationError(fmt.Sprintf("from invalido en edge %d", edgeIndex))
		}
		to, ok := integerField(edge, "to")
		if !ok {
			return newValidationError(fmt.Sprintf("to invalido en edge %d", edgeIndex))
		}
		if _, ok := nodeIDs[from]; !ok {
			return newValidationError(fmt.Sprintf("edge %d referencia from inexistente", edgeIndex))
		}
		if _, ok := nodeIDs[to]; !ok {
			return newValidationError(fmt.Sprintf("edge %d referencia to inexistente", edgeIndex))
		}
		for _, field := range []string{"fromAnchor", "toAnchor"} {
			if value, exists := edge[field]; exists {
				anchor, ok := value.(float64)
				if !ok || anchor < 0 || anchor > 1 {
					return newValidationError(fmt.Sprintf("%s invalido en edge %d", field, edgeIndex))
				}
			}
		}
		for _, field := range []string{"fromAnchorManual", "toAnchorManual"} {
			if value, exists := edge[field]; exists {
				if _, ok := value.(bool); !ok {
					return newValidationError(fmt.Sprintf("%s invalido en edge %d", field, edgeIndex))
				}
			}
		}
	}

	return nil
}

func stringField(obj map[string]any, key string) (string, bool) {
	value, ok := obj[key].(string)
	return value, ok
}

func numberField(obj map[string]any, key string) (float64, bool) {
	value, ok := obj[key].(float64)
	return value, ok
}

func integerField(obj map[string]any, key string) (int64, bool) {
	value, ok := obj[key].(float64)
	if !ok || value != float64(int64(value)) {
		return 0, false
	}
	return int64(value), true
}

func defaultDrwyDoc(name string) json.RawMessage {
	payload := map[string]any{
		"format":        "drwy",
		"formatVersion": 1,
		"app":           "drawwwy",
		"document": map[string]any{
			"version": 3,
			"app":     "drawwwy",
			"doc": map[string]any{
				"name":  name,
				"theme": "dark",
				"pages": []any{
					map[string]any{
						"name":   "Pagina 1",
						"nodes":  []any{},
						"edges":  []any{},
						"nextId": 1,
					},
				},
				"cur": 0,
			},
			"settings": map[string]any{
				"speed":   0.5,
				"dots":    3,
				"build":   false,
				"stagger": 0.45,
				"grid":    true,
			},
		},
	}
	raw, _ := json.Marshal(payload)
	return raw
}

package projects

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestValidateProjectDocAcceptsDefaultDoc(t *testing.T) {
	if err := validateProjectDoc(defaultDrwyDoc("Test")); err != nil {
		t.Fatalf("expected valid default doc, got %v", err)
	}
}

func TestValidateProjectDocRejectsBrokenEdgeReference(t *testing.T) {
	doc := map[string]any{
		"format":        "drwy",
		"formatVersion": 1,
		"app":           "drawwwy",
		"document": map[string]any{
			"doc": map[string]any{
				"theme": "dark",
				"cur":   0,
				"pages": []any{
					map[string]any{
						"name":   "Pagina 1",
						"nextId": 3,
						"nodes": []any{
							map[string]any{"id": 1, "shape": "rect", "x": 0, "y": 0, "w": 100, "h": 50},
						},
						"edges": []any{
							map[string]any{"id": 2, "from": 1, "to": 99},
						},
					},
				},
			},
		},
	}
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}

	err = validateProjectDoc(raw)
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected validation error, got %v", err)
	}
	if !strings.Contains(validationMessage(err), "referencia to inexistente") {
		t.Fatalf("unexpected validation message: %v", err)
	}
}

func TestValidateProjectDocRejectsWrongFormat(t *testing.T) {
	err := validateProjectDoc([]byte(`{"format":"other","formatVersion":1,"app":"drawwwy","document":{}}`))
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestValidateProjectDocRejectsOversizedDoc(t *testing.T) {
	err := validateProjectDoc(json.RawMessage(strings.Repeat(" ", MaxDocBytes+1)))
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestValidateThumbnailURLAcceptsImageDataURL(t *testing.T) {
	thumbnail := "data:image/jpeg;base64,/9j/4AAQSkZJRg=="
	if err := validateThumbnailURL(&thumbnail); err != nil {
		t.Fatalf("expected valid thumbnail, got %v", err)
	}
}

func TestValidateThumbnailURLRejectsNonImageDataURL(t *testing.T) {
	thumbnail := "data:text/html;base64,PGgxPm5vcGU8L2gxPg=="
	err := validateThumbnailURL(&thumbnail)
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected validation error, got %v", err)
	}
}

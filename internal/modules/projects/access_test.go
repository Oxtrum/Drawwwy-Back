package projects

import "testing"

func TestAuthorizeOwnerGetsAllPhaseZeroCapabilities(t *testing.T) {
	project := &Project{UserID: 42}
	if err := authorize(project, 42, "", permissionManageSharing); err != nil {
		t.Fatalf("owner should be authorized: %v", err)
	}
	if project.Access != ProjectAccessOwner {
		t.Fatalf("unexpected access: %q", project.Access)
	}
	if !project.Capabilities.Read || !project.Capabilities.Edit || !project.Capabilities.Duplicate {
		t.Fatalf("owner capabilities were incomplete: %#v", project.Capabilities)
	}
}

func TestAuthorizeDoesNotRevealForeignProject(t *testing.T) {
	project := &Project{UserID: 42}
	if err := authorize(project, 99, "", permissionRead); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestDocumentWithNameUpdatesEnvelopeAndDocument(t *testing.T) {
	doc, err := documentWithName(defaultDrwyDoc("Original"), "Renombrado")
	if err != nil {
		t.Fatal(err)
	}
	if err := validateProjectDoc(doc); err != nil {
		t.Fatalf("renamed document should remain valid: %v", err)
	}
	if string(doc) == string(defaultDrwyDoc("Original")) {
		t.Fatal("document was not changed")
	}
}

func TestDuplicateNameRespectsProjectNameLimit(t *testing.T) {
	name := duplicateName(string(make([]byte, MaxProjectNameLength)))
	if len(name) > MaxProjectNameLength {
		t.Fatalf("duplicate name exceeded limit: %d", len(name))
	}
}

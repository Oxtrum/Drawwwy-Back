package projects

import "errors"

var ErrNotFound = errors.New("proyecto no encontrado")

type projectPermission string

const (
	permissionRead          projectPermission = "read"
	permissionEdit          projectPermission = "edit"
	permissionManageSharing projectPermission = "manage_sharing"
	permissionDelete        projectPermission = "delete"
	permissionDuplicate     projectPermission = "duplicate"
)

// accessFor centralizes authorization. Membership roles will extend this
// function in phase 2; handlers and services must not perform role checks.
func accessFor(project *Project, userID int64, memberRole ProjectAccess) (ProjectAccess, Capabilities, bool) {
	if project.UserID != userID {
		switch memberRole {
		case ProjectAccessEditor:
			return ProjectAccessEditor, Capabilities{Read: true, Edit: true, Duplicate: true}, true
		case ProjectAccessViewer:
			return ProjectAccessViewer, Capabilities{Read: true, Duplicate: true}, true
		default:
			return "", Capabilities{}, false
		}
	}
	return ProjectAccessOwner, Capabilities{
		Read: true, Edit: true, ManageSharing: true, Delete: true, Duplicate: true,
	}, true
}

func authorize(project *Project, userID int64, memberRole ProjectAccess, permission projectPermission) error {
	access, capabilities, ok := accessFor(project, userID, memberRole)
	if !ok || !allows(capabilities, permission) {
		// Do not disclose whether a project exists to a caller without access.
		return ErrNotFound
	}
	project.Access = access
	project.Capabilities = capabilities
	return nil
}

func allows(capabilities Capabilities, permission projectPermission) bool {
	switch permission {
	case permissionRead:
		return capabilities.Read
	case permissionEdit:
		return capabilities.Edit
	case permissionManageSharing:
		return capabilities.ManageSharing
	case permissionDelete:
		return capabilities.Delete
	case permissionDuplicate:
		return capabilities.Duplicate
	default:
		return false
	}
}

func applyPresentation(project *Project, userID int64, memberRole ProjectAccess) {
	access, capabilities, ok := accessFor(project, userID, memberRole)
	if ok {
		project.Access = access
		project.Capabilities = capabilities
	}
}

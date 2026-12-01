package vault

import "strings"

// The vault contract is written in English, and a French vault is read the same way.
// A card, a session, and a journal line may use either vocabulary, even in the same vault.
// Everything is mapped to the English names the rest of Vantage uses.

// projectFolders are the first-level folders that hold `<Name>/<Name>.md` project cards.
var projectFolders = []string{"Projects", "Projets"}

// projectTypes are the `type:` values of a project card.
var projectTypes = []string{"project", "projet"}

// sessionTypes are the `type:` values of a session note.
var sessionTypes = []string{"session"}

// sessionFolders are the first-level folders that hold session notes.
var sessionFolders = []string{"Sessions"}

// keyAliases lists, for each English front matter key, the other names accepted for it.
// The English name is always tried first.
var keyAliases = map[string][]string{
	"source_path":     {"chemin_source"},
	"status":          {"statut"},
	"technologies":    {"technos", "technologies"},
	"verified_commit": {"verifie_commit"},
	"verified_on":     {"verifie_le"},
	"updated":         {"maj"},
	"project":         {"projet"},
	"ai":              {"ia"},
	"branch":          {"branche"},
	"expected_notes":  {"notes_attendues"},
	"repos":           {"depots"},
}

func inList(list []string, value string) bool {
	value = strings.ToLower(strings.TrimSpace(value))
	for _, item := range list {
		if strings.ToLower(item) == value {
			return true
		}
	}
	return false
}

// looksLikeCard reports whether a path is shaped like a project card, whatever its front matter says.
func looksLikeCard(parts []string) bool {
	if len(parts) != 3 || parts[2] != parts[1]+".md" {
		return false
	}
	for _, folder := range projectFolders {
		if parts[0] == folder {
			return true
		}
	}
	return false
}

// projectCardFolder returns the folder of a project card path `<Folder>/<Name>/<Name>.md`.
func projectCardFolder(parts []string, noteType string) (string, bool) {
	if len(parts) != 3 || parts[2] != parts[1]+".md" || !inList(projectTypes, noteType) {
		return "", false
	}
	for _, folder := range projectFolders {
		if parts[0] == folder {
			return folder, true
		}
	}
	return "", false
}

func isSession(folder, noteType string) bool {
	for _, name := range sessionFolders {
		if folder == name {
			return inList(sessionTypes, noteType)
		}
	}
	return false
}

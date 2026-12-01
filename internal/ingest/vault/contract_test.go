package vault

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/Anarchiejs/Vantage/internal/model"
)

func write(t *testing.T, root, rel, body string) {
	t.Helper()
	file := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
}

// A French vault: folder, type, and front matter keys are read like their English twins.
func TestReadFrenchVault(t *testing.T) {
	root := t.TempDir()
	write(t, root, "Projets/Alpha/Alpha.md", "---\ntype: projet\nchemin_source: C:/Depots/Alpha\nstatut: en cours\nbranche: main\ntechnos:\n  - \"[[Go]]\"\n  - \"[[CSharp|C#]]\"\nmaj: 2026-11-01\nverifie_le: 2026-11-02\nverifie_commit: abc1234 (relu)\nnotes_attendues:\n  - Alpha - Resume\ndepots:\n  - C:/Depots/Alpha-bis\n---\n# Alpha\n")
	write(t, root, "Projets/Alpha/Alpha - Resume.md", "Projet : [[Alpha]]\n")
	write(t, root, "Sessions/2026-11-03 - Alpha - essai.md", "---\ntype: session\ndate: 2026-11-03\nprojet: \"[[Alpha]]\"\nia: \"[[Claude Code|Claude]]\"\n---\n# Essai\n")
	write(t, root, "Journal.md", "---\ntype: journal\n---\n- 2026-11-03 - [[Claude Code|Claude]] - [[Alpha]] : premier essai.\n")
	result, err := Read(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []model.ProjectCard{{Name: "Alpha", Folder: "Projets", Status: "en cours", SourcePath: "C:/Depots/Alpha", Branch: "main",
		Updated: "2026-11-01", VerifiedOn: "2026-11-02", VerifiedCommit: "abc1234", Technologies: []string{"Go", "CSharp"},
		ExpectedNotes: []string{"Alpha - Resume"}, Extra: []model.RepoRef{{Path: `C:/Depots/Alpha-bis`}}}}
	if !reflect.DeepEqual(result.Cards, want) {
		t.Fatalf("cards: %#v", result.Cards)
	}
	if len(result.Sessions) != 1 || result.Sessions[0].Project != "Alpha" || result.Sessions[0].AI != "Claude Code" || result.Sessions[0].Date != "2026-11-03" {
		t.Fatalf("sessions: %#v", result.Sessions)
	}
	if len(result.Journal) != 1 || result.Journal[0].AI != "Claude Code" {
		t.Fatalf("journal: %#v", result.Journal)
	}
}

// An English card in a French folder (or the reverse) is not a card.
func TestCardNeedsMatchingFolderAndType(t *testing.T) {
	root := t.TempDir()
	write(t, root, "Autres/Beta/Beta.md", "---\ntype: projet\n---\n")
	write(t, root, "Projets/Gamma/Gamma.md", "---\ntype: note\n---\n")
	write(t, root, "Projects/Delta/Delta.md", "---\ntype: project\nstatus: active\n---\n")
	result, err := Read(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Cards) != 1 || result.Cards[0].Name != "Delta" || result.Cards[0].Folder != "Projects" {
		t.Fatalf("cards: %#v", result.Cards)
	}
}

func TestWatchedStatuses(t *testing.T) {
	for _, status := range []string{"in progress", "En cours", " ACTIVE ", "ongoing", "actif"} {
		if !model.IsWatchedStatus(status) {
			t.Errorf("%q should be watched", status)
		}
	}
	for _, status := range []string{"", "paused", "en pause", "terminé", "idée"} {
		if model.IsWatchedStatus(status) {
			t.Errorf("%q should not be watched", status)
		}
	}
}

// A card whose front matter is not valid YAML is skipped, and the import says so.
func TestUnreadableCardWarns(t *testing.T) {
	root := t.TempDir()
	write(t, root, "Projets/Broken/Broken.md", "---\ntype: projet\nstatut: en cours\ndeploiement: build 1 : en ligne : oui\n---\n# Broken\n")
	result, err := Read(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Cards) != 0 || len(result.Warnings) != 1 {
		t.Fatalf("cards=%d warnings=%v", len(result.Cards), result.Warnings)
	}
}

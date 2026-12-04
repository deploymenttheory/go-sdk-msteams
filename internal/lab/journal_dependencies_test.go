package lab_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/deploymenttheory/go-sdk-msteams/internal/lab"
)

type dependencyBackend struct {
	failKind  string
	ambiguous bool
	deletes   []string
}

func (b *dependencyBackend) Resolve(_ context.Context, entry lab.Entry) (string, error) {
	if b.ambiguous && entry.Kind == "agent" {
		return "", lab.ErrUnresolved
	}
	return entry.Fixture, nil
}

func (b *dependencyBackend) Delete(_ context.Context, entry lab.Entry) error {
	b.deletes = append(b.deletes, entry.Kind)
	if entry.Kind == b.failKind {
		return lab.ErrUnresolved
	}
	return nil
}

func (*dependencyBackend) Restore(context.Context, lab.Entry) error { return lab.ErrUnresolved }

func TestUnitJournalDependenciesSurviveLostReceiptsAndReopening(t *testing.T) {
	t.Parallel()
	for _, receipt := range []bool{false, true} {
		t.Run(map[bool]string{false: "lost-receipt", true: "known-receipt"}[receipt], func(t *testing.T) {
			directory := filepath.Join(t.TempDir(), "private")
			journal, err := lab.NewJournal(directory, "fixture")
			if err != nil {
				t.Fatal(err)
			}
			closeJournal(t, journal)
			plan := func(kind string, dependencies ...string) string {
				t.Helper()
				name, err := journal.FixtureName(kind)
				if err != nil {
					t.Fatal(err)
				}
				id, err := journal.PlanCreateWithDependencies(kind, name, dependencies...)
				if err != nil {
					t.Fatal(err)
				}
				if kind != "agent" || receipt {
					if err := journal.Applied(id, kind+"-remote-id"); err != nil {
						t.Fatal(err)
					}
				}
				return id
			}
			parent := plan("template")
			parents := []string{parent}
			plan("agent", parents...)
			parents[0] = "caller-mutated"
			plan("independent")
			backend := &dependencyBackend{failKind: "agent", ambiguous: !receipt}
			handlers := map[string]lab.Handler{"template": backend, "agent": backend, "independent": backend}
			results, err := journal.Recover(t.Context(), handlers)
			if !errors.Is(err, lab.ErrCleanup) || len(results) != 3 || results[0].Outcome != "cleaned" || results[1].Outcome != "unresolved" || results[2].Outcome != "unresolved" || strings.Contains(strings.Join(backend.deletes, ","), "template") {
				t.Fatal("dependent failure did not protect template or preserve independent cleanup")
			}
			file := filepath.Join(directory, journal.FileName())
			if err := journal.Close(); err != nil {
				t.Fatal(err)
			}
			reopened, err := lab.OpenJournal(file, "fixture")
			if err != nil {
				t.Fatal(err)
			}
			closeJournal(t, reopened)
			backend.failKind, backend.ambiguous, backend.deletes = "", false, nil
			if _, err := reopened.Recover(t.Context(), handlers); err != nil || strings.Join(backend.deletes, ",") != "agent,template" {
				t.Fatal("reopened recovery lost dependency order or repeated independent cleanup")
			}
		})
	}
}

func TestUnitJournalDependenciesHonorAlreadyCleanedDependents(t *testing.T) {
	t.Parallel()
	directory := filepath.Join(t.TempDir(), "private")
	journal, err := lab.NewJournal(directory, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	closeJournal(t, journal)
	parentName, _ := journal.FixtureName("template")
	parent, err := journal.PlanCreate("template", parentName)
	if err != nil {
		t.Fatal(err)
	}
	childName, _ := journal.FixtureName("agent")
	if _, err := journal.PlanCreateWithDependencies("agent", childName, parent); err != nil {
		t.Fatal(err)
	}
	backend := &dependencyBackend{failKind: "template"}
	handlers := map[string]lab.Handler{"template": backend, "agent": backend}
	if _, err := journal.Recover(t.Context(), handlers); !errors.Is(err, lab.ErrCleanup) {
		t.Fatal("template failure not retained")
	}
	file := filepath.Join(directory, journal.FileName())
	if err := journal.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := lab.OpenJournal(file, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	closeJournal(t, reopened)
	backend.failKind, backend.deletes = "", nil
	if _, err := reopened.Recover(t.Context(), handlers); err != nil || strings.Join(backend.deletes, ",") != "template" {
		t.Fatal("persisted dependent cleanup did not allow parent recovery")
	}
}

func TestUnitJournalRejectsUnknownDuplicateAndRestoreDependencies(t *testing.T) {
	t.Parallel()
	journal, err := lab.NewJournal(filepath.Join(t.TempDir(), "private"), "fixture")
	if err != nil {
		t.Fatal(err)
	}
	closeJournal(t, journal)
	parentName, _ := journal.FixtureName("template")
	parent, err := journal.PlanCreate("template", parentName)
	if err != nil {
		t.Fatal(err)
	}
	restore, err := journal.PlanRestore("settings", "Global", json.RawMessage(`{"value":true}`))
	if err != nil {
		t.Fatal(err)
	}
	name, _ := journal.FixtureName("agent")
	for _, dependencies := range [][]string{{"unknown"}, {parent, parent}, {restore}, {""}} {
		if _, err := journal.PlanCreateWithDependencies("agent", name, dependencies...); !errors.Is(err, lab.ErrJournal) {
			t.Fatal("invalid dependency was persisted")
		}
	}
}

func TestUnitDependencyJournalUpgradesLegacyVersionBeforePersisting(t *testing.T) {
	t.Parallel()
	directory := filepath.Join(t.TempDir(), "private")
	journal, err := lab.NewJournal(directory, "fixture")
	if err != nil {
		t.Fatal(err)
	}
	closeJournal(t, journal)
	name, err := journal.FixtureName("template")
	if err != nil {
		t.Fatal(err)
	}
	parent, err := journal.PlanCreate("template", name)
	if err != nil {
		t.Fatal(err)
	}
	fileName := journal.FileName()
	if err := journal.Close(); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(directory)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := root.Close(); err != nil {
			t.Error(err)
		}
	}()
	readVersion := func() int {
		t.Helper()
		raw, err := root.ReadFile(fileName)
		if err != nil {
			t.Fatal(err)
		}
		var header struct {
			Version int `json:"version"`
		}
		if err := json.Unmarshal(raw, &header); err != nil {
			t.Fatal(err)
		}
		return header.Version
	}
	if readVersion() != 1 {
		t.Fatal("legacy dependency-free journal changed format")
	}
	reopened, err := lab.OpenJournal(filepath.Join(directory, fileName), "fixture")
	if err != nil {
		t.Fatal(err)
	}
	closeJournal(t, reopened)
	child, err := reopened.FixtureName("agent")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := reopened.PlanCreateWithDependencies("agent", child, parent); err != nil {
		t.Fatal(err)
	}
	// The historical reader's version==1 guard must reject the new file even
	// though encoding/json on that reader ignores unknown entry properties.
	if readVersion() != 2 {
		t.Fatal("dependency journal remains readable by unsafe legacy recovery")
	}
	if err := reopened.Close(); err != nil {
		t.Fatal(err)
	}
	current, err := lab.OpenJournal(filepath.Join(directory, fileName), "fixture")
	if err != nil {
		t.Fatal("current recovery cannot reopen its upgraded dependency journal")
	}
	closeJournal(t, current)
}

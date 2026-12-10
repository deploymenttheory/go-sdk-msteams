package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestUnitRequestHelpersPreserveMethodAndItemRoute(t *testing.T) {
	root := t.TempDir()
	directory := filepath.Join(root, "msteams", "teams_admin_api", "configuration_diagnostics")
	if err := os.MkdirAll(directory, 0750); err != nil {
		t.Fatal(err)
	}
	source := `package diagnostics
const root = "Skype.Policy"
func path(kind, id string) []string {
 p := []string{root,"configurations",kind}
 if id != "" { p=append(p,"configuration",id) }
 return p
}
func (s *Service) write(ctx context.Context, method, kind, id string) {
 s.client.Do(ctx,client.Request{Method:method,Path:path(kind,id)},nil)
}
func (s *Service) Update(ctx context.Context, kind, id string) { s.write(ctx,http.MethodPut,kind,id) }
func (s *Service) Get(ctx context.Context, kind, id string) {
 s.client.Do(ctx,client.Request{Method:http.MethodGet,Path:path(kind,id)},nil)
}
func (s *Service) List(ctx context.Context, kind string) {
 s.client.Do(ctx,client.Request{Method:http.MethodGet,Path:path(kind,"")},nil)
}
func (s *Service) Dynamic(ctx context.Context) { s.shared.External(ctx) }
`
	if err := os.WriteFile(filepath.Join(directory, "service.go"), []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	result, err := collect(root)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, op := range result.Operations {
		seen[op.Method+" "+op.Route] = true
		if op.Line == 0 || op.Source == "" {
			t.Fatal("source evidence missing")
		}
	}
	for _, expected := range []string{"PUT /Skype.Policy/configurations/{kind}/configuration/{id}", "GET /Skype.Policy/configurations/{kind}/configuration/{id}", "GET /Skype.Policy/configurations/{kind}"} {
		if !seen[expected] {
			t.Fatalf("missing %q: %+v", expected, result.Operations)
		}
	}
	if seen["PATCH /Skype.Policy/configurations/{kind}/configuration/{id}"] {
		t.Fatal("invented PATCH coverage")
	}
	if len(result.Unresolved) != 1 {
		t.Fatalf("unresolved entrypoints: %+v", result.Unresolved)
	}
}

func TestUnitVariadicRouteHelper(t *testing.T) {
	root := t.TempDir()
	directory := filepath.Join(root, "msteams", "teams_admin_api", "shifts_connections")
	if err := os.MkdirAll(directory, 0750); err != nil {
		t.Fatal(err)
	}
	source := `package shifts
const root="Teams.ShiftsConnector"
func path(parts ...string) []string { return append([]string{root,"api","v2"},parts...) }
func (s *Service) read(ctx context.Context,parts ...string) { s.client.Do(ctx,client.Request{Method:http.MethodGet,Path:path(parts...)},nil) }
func (s *Service) Get(ctx context.Context,id string) { s.read(ctx,"connections",id) }
`
	if err := os.WriteFile(filepath.Join(directory, "service.go"), []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	result, err := collect(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Operations) != 1 || result.Operations[0].Route != "/Teams.ShiftsConnector/api/v2/connections/{id}" {
		t.Fatalf("bad variadic path: %+v", result)
	}
}

package proctree

import (
	"os"
	"path/filepath"
	"testing"
)

func sampleTree() *Process {
	return &Process{
		PID:  1,
		PPID: 0,
		Name: "systemd",
		Children: []*Process{
			{
				PID:  842,
				PPID: 1,
				Name: "named",
				Children: []*Process{
					{PID: 901, PPID: 842, Name: "named"},
				},
			},
			{PID: 1103, PPID: 1, Name: "coredns"},
			{PID: 1200, PPID: 1, Name: "sshd"},
		},
	}
}

func TestFilterKeepsMatchingBranches(t *testing.T) {
	filtered := Filter(sampleTree(), "named", 0)
	if filtered == nil {
		t.Fatal("expected root")
	}
	if len(filtered.Children) != 1 {
		t.Fatalf("expected one child, got %d", len(filtered.Children))
	}
	if filtered.Children[0].Name != "named" {
		t.Fatalf("unexpected child %q", filtered.Children[0].Name)
	}
	if len(filtered.Children[0].Children) != 1 {
		t.Fatalf("expected matching grandchild")
	}
}

func TestFilterRespectsDepth(t *testing.T) {
	filtered := Filter(sampleTree(), "named", 1)
	if filtered == nil {
		t.Fatal("expected root")
	}
	if len(filtered.Children) != 1 {
		t.Fatalf("expected one child, got %d", len(filtered.Children))
	}
	if len(filtered.Children[0].Children) != 0 {
		t.Fatalf("depth should trim grandchildren")
	}
}

func TestRender(t *testing.T) {
	got := Render(sampleTree())
	want := "systemd (1)\n├─ named (842)\n│  └─ named (901)\n├─ coredns (1103)\n└─ sshd (1200)\n"
	if got != want {
		t.Fatalf("render mismatch:\nwant:\n%s\ngot:\n%s", want, got)
	}
}

func TestReadProcessFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "status")
	status := "Name: resolver\nPPid: 1\n"
	if err := os.WriteFile(path, []byte(status), 0o644); err != nil {
		t.Fatal(err)
	}
	process, err := readProcessFile(path, 4242)
	if err != nil {
		t.Fatal(err)
	}
	if process.Name != "resolver" || process.PPID != 1 {
		t.Fatalf("unexpected process: %+v", process)
	}
}

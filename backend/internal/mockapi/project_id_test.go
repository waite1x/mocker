package mockapi

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestEncodeBase62(t *testing.T) {
	tests := []struct {
		value uint64
		want  string
	}{
		{value: 0, want: "0"},
		{value: 9, want: "9"},
		{value: 10, want: "A"},
		{value: 35, want: "Z"},
		{value: 36, want: "a"},
		{value: 61, want: "z"},
		{value: 62, want: "10"},
		{value: 3843, want: "zz"},
		{value: 3844, want: "100"},
	}

	for _, test := range tests {
		if got := encodeBase62(test.value); got != test.want {
			t.Errorf("encodeBase62(%d) = %q, want %q", test.value, got, test.want)
		}
	}
}

func TestNewProjectID(t *testing.T) {
	seen := make(map[string]struct{}, 1000)
	for range 1000 {
		id := newProjectID()
		if len(id) == 0 || len(id) > 11 {
			t.Fatalf("project ID %q should contain 1 to 11 characters", id)
		}
		if strings.Trim(id, base62Alphabet) != "" {
			t.Fatalf("project ID %q contains a non-base62 character", id)
		}
		if _, exists := seen[id]; exists {
			t.Fatalf("duplicate project ID %q", id)
		}
		seen[id] = struct{}{}
	}
}

func TestProjectIDsUseBase62SnowflakeEncoding(t *testing.T) {
	store, err := OpenStore(filepath.Join(t.TempDir(), "projects.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	created, err := store.SaveProject("", "Short ID")
	if err != nil {
		t.Fatal(err)
	}
	projects, err := store.ListProjects()
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != 2 {
		t.Fatalf("got %d projects, want 2", len(projects))
	}

	for _, project := range []Project{projects[0], created} {
		if len(project.ID) == 0 || len(project.ID) > 11 {
			t.Fatalf("project ID %q should contain 1 to 11 characters", project.ID)
		}
		if strings.Trim(project.ID, base62Alphabet) != "" {
			t.Fatalf("project ID %q contains a non-base62 character", project.ID)
		}
	}
}

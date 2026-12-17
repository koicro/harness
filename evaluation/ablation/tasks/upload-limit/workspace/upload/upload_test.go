package upload

import (
	"strings"
	"testing"

	"example.com/files/storage"
)

func TestSave(t *testing.T) {
	s := New(storage.NewMemStore())
	info, err := s.Save("report.pdf", strings.NewReader("%PDF"))
	if err != nil || info.Size != 4 {
		t.Fatalf("Save = %+v, %v", info, err)
	}
	if got, _ := s.Open("report.pdf"); string(got) != "%PDF" {
		t.Fatalf("Open = %q", got)
	}
}

func TestSaveRejectsInvalidName(t *testing.T) {
	s := New(storage.NewMemStore())
	for _, name := range []string{"", "../x", "a/b", ".hidden"} {
		if _, err := s.Save(name, strings.NewReader("x")); err != ErrInvalidName {
			t.Errorf("Save(%q) err = %v", name, err)
		}
	}
}

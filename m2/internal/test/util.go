package test

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

type TestDir struct {
	Path string

	t *testing.T
}

func Workdir(t *testing.T) *TestDir {
	t.Helper()
	return &TestDir{
		Path: t.TempDir(),
		t:    t,
	}
}

func (d *TestDir) TouchFile(name string) string {
	d.t.Helper()
	path := d.Path + "/" + name
	if _, err := os.OpenFile(path, os.O_RDONLY|os.O_CREATE, 0o644); err != nil {
		d.t.Fatalf("failed to create file '%s': %v", path, err)
	}
	return path
}

func (d *TestDir) WriteFile(name, content string, mode os.FileMode) string {
	d.t.Helper()
	path := d.Path + "/" + name

	content = strings.TrimSpace(content)
	if len(content) > 0 {
		content += "\n"
	}

	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		d.t.Fatalf("failed to write file '%s': %v", path, err)
	}
	return path
}

func AssertEqual[T any](t *testing.T, a, b T) bool {
	t.Helper()
	if !reflect.DeepEqual(a, b) {
		t.Errorf("\n   a: %#v\n!= b: %#v", a, b)
		return false
	}
	return true
}

func AssertNotEqual[T any](t *testing.T, a, b T) bool {
	t.Helper()
	if reflect.DeepEqual(a, b) {
		t.Errorf("\n   a: %#v\n== b: %#v", a, b)
		return false
	}
	return true
}

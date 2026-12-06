package apiindex

import (
	"bytes"
	"os"
	"testing"
)

func TestRenderTestdata(t *testing.T) {
	got, err := Render("testdata/p", "example.com/p")
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("testdata/p.md")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("index differs from testdata/p.md:\n--- got ---\n%s\n--- want ---\n%s", got, want)
	}
}

func TestRenderDeterministic(t *testing.T) {
	a, err := Render("testdata/p", "example.com/p")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Render("testdata/p", "example.com/p")
	if !bytes.Equal(a, b) {
		t.Fatal("two renders differ")
	}
}

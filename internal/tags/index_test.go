package tags

import (
	"reflect"
	"testing"
)

func TestIndexReplacementAndRemoval(t *testing.T) {
	i := New()
	i.Set("k", []string{"a", "b", "a"})
	if !reflect.DeepEqual(i.Keys("a"), []string{"k"}) {
		t.Fatal(i.Keys("a"))
	}
	i.Set("k", []string{"c"})
	if len(i.Keys("a")) != 0 || !reflect.DeepEqual(i.Tags(), []string{"c"}) {
		t.Fatalf("tags=%v", i.Tags())
	}
	i.Remove("k")
	if len(i.Tags()) != 0 {
		t.Fatal(i.Tags())
	}
}

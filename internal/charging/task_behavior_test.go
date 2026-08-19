package charging

import (
	"context"
	"testing"
)

type recorder struct{ order []string }

func (r *recorder) Commit(context.Context) error { r.order = append(r.order, "commit"); return nil }
func (r *recorder) Publish(context.Context, string) error {
	r.order = append(r.order, "publish")
	return nil
}
func TestTaskBehavior(t *testing.T) {
	r := &recorder{}
	if err := RunTask(context.Background(), r); err != nil {
		t.Fatal(err)
	}
	if len(r.order) != 2 || r.order[0] != "commit" || r.order[1] != "publish" {
		t.Fatalf("order=%v", r.order)
	}
}

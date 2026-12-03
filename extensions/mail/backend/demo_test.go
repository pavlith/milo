package backend

import "testing"

func TestDemoIsExplicitAndIdempotent(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	empty, err := s.ListFolders(ctx, "", 10)
	if err != nil || len(empty.Folders) != 0 {
		t.Fatalf("unexpected initial folders: %+v, %v", empty, err)
	}
	for i := 0; i < 2; i++ {
		if err := s.SeedDemo(ctx); err != nil {
			t.Fatal(err)
		}
	}
	first, err := s.ListFolders(ctx, "", 1)
	if err != nil || len(first.Folders) != 1 || first.Next == "" {
		t.Fatalf("first: %+v, %v", first, err)
	}
	second, err := s.ListFolders(ctx, first.Next, 1)
	if err != nil || len(second.Folders) != 1 || second.Next != "" {
		t.Fatalf("second: %+v, %v", second, err)
	}
	messages, err := s.ListMessages(ctx, "milo-demo-inbox", 0, 10)
	if err != nil || len(messages.Messages) != 2 {
		t.Fatalf("messages: %+v, %v", messages, err)
	}
}

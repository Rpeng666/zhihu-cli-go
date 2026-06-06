package paginate

import (
	"context"
	"errors"
	"testing"
)

func TestAll_basic(t *testing.T) {
	data := []int{1, 2, 3, 4, 5}
	fetch := func(_ context.Context, offset, limit int) ([]int, bool, error) {
		end := offset + limit
		if end >= len(data) {
			return data[offset:], true, nil
		}
		return data[offset:end], false, nil
	}

	got, err := All(context.Background(), fetch, 2, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 5 {
		t.Errorf("expected 5 items, got %d", len(got))
	}
}

func TestAll_maxItems(t *testing.T) {
	data := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	fetch := func(_ context.Context, offset, limit int) ([]int, bool, error) {
		end := offset + limit
		if end >= len(data) {
			return data[offset:], true, nil
		}
		return data[offset:end], false, nil
	}

	got, err := All(context.Background(), fetch, 3, 5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 5 {
		t.Errorf("expected 5 items, got %d", len(got))
	}
}

func TestAll_error(t *testing.T) {
	errTest := errors.New("fetch failed")
	fetch := func(_ context.Context, offset, limit int) ([]int, bool, error) {
		return nil, false, errTest
	}

	_, err := All(context.Background(), fetch, 10, 0)
	if !errors.Is(err, errTest) {
		t.Errorf("expected errTest, got %v", err)
	}
}

func TestAll_empty(t *testing.T) {
	fetch := func(_ context.Context, offset, limit int) ([]int, bool, error) {
		return nil, true, nil
	}

	got, err := All(context.Background(), fetch, 10, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected 0 items, got %d", len(got))
	}
}

func TestChan_basic(t *testing.T) {
	data := []string{"a", "b", "c"}
	fetch := func(_ context.Context, offset, limit int) ([]string, bool, error) {
		if offset >= len(data) {
			return nil, true, nil
		}
		end := offset + limit
		if end >= len(data) {
			return data[offset:], true, nil
		}
		return data[offset:end], false, nil
	}

	ch := Chan(context.Background(), fetch, 2)
	var got []string
	for s := range ch {
		got = append(got, s)
	}
	if len(got) != 3 {
		t.Errorf("expected 3 items, got %d: %v", len(got), got)
	}
}

func TestChan_cancelContext(t *testing.T) {
	data := make([]int, 100)
	fetch := func(_ context.Context, offset, limit int) ([]int, bool, error) {
		end := offset + limit
		if end >= len(data) {
			return data[offset:], true, nil
		}
		return data[offset:end], false, nil
	}

	ctx, cancel := context.WithCancel(context.Background())
	ch := Chan(ctx, fetch, 5)
	<-ch   // read one
	cancel() // cancel before all items consumed
	// drain to ensure no goroutine leak
	for range ch {
	}
}

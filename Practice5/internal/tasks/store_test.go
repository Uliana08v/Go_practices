package tasks

import (
	"errors"
	"testing"
)

func TestAdd(t *testing.T) {
	store := NewMemoryStore()

	task, err := store.Add("Изучить Go", 2)
	if err != nil {
		t.Fatal(err)
	}

	if task.ID != 1 || task.Title != "Изучить Go" ||
		task.Status != "new" || task.Priority != 2 {
		t.Fatalf("неверная задача: %+v", task)
	}
}

func TestAddInvalid(t *testing.T) {
	store := NewMemoryStore()

	_, err := store.Add("", 2)
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("ожидалась ErrInvalid, получено: %v", err)
	}

	_, err = store.Add("Задача", 4)
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("ожидалась ErrInvalid, получено: %v", err)
	}
}

func TestComplete(t *testing.T) {
	store := NewMemoryStore()

	task, _ := store.Add("Изучить Go", 1)

	if err := store.Complete(task.ID); err != nil {
		t.Fatal(err)
	}

	got, err := store.Get(task.ID)
	if err != nil {
		t.Fatal(err)
	}

	if got.Status != "done" {
		t.Fatalf("ожидался статус done, получено: %s", got.Status)
	}
}

func TestDelete(t *testing.T) {
	store := NewMemoryStore()

	task, _ := store.Add("Изучить Go", 1)

	if err := store.Delete(task.ID); err != nil {
		t.Fatal(err)
	}

	if len(store.List()) != 0 {
		t.Fatal("задача не была удалена")
	}
}

func TestRestore(t *testing.T) {
	store := NewMemoryStore()

	state := State{
		NextID: 3,
		Tasks: []Task{
			{ID: 2, Title: "Написать API", Status: "new", Priority: 3},
		},
	}

	if err := store.Restore(state); err != nil {
		t.Fatal(err)
	}

	task, err := store.Add("Третья задача", 1)
	if err != nil {
		t.Fatal(err)
	}

	if task.ID != 3 {
		t.Fatalf("ожидался ID 3, получен %d", task.ID)
	}
}

func TestValidateState(t *testing.T) {
	state := State{
		NextID: 2,
		Tasks: []Task{
			{ID: 1, Title: "Изучить Go", Status: "new", Priority: 2},
		},
	}

	if err := ValidateState(state); err != nil {
		t.Fatalf("состояние должно быть корректным: %v", err)
	}
}

func TestListReturnsIndependentSlice(t *testing.T) {
	store := NewMemoryStore()

	task, _ := store.Add("Оригинал", 2)

	got := store.List()
	got[0].Title = "Изменённый заголовок"

	again := store.List()
	if again[0].Title != task.Title {
		t.Fatal("внутреннее хранилище изменилось")
	}
}
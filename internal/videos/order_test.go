package videos

import (
	"testing"
	"time"
)

func at(day int) time.Time {
	return time.Date(2026, 11, day, 12, 0, 0, 0, time.UTC)
}

// The real feed publishes module 1 after module 4 and lists 9 first, so neither
// feed order nor publication date gives a usable course sequence.
func TestCourseOrder(t *testing.T) {
	items := []Video{
		{ID: "9", Title: "Modulo 9: Finalización y Contención", Published: at(16)},
		{ID: "4", Title: "Modulo 4: Caso en plataforma", Published: at(9)},
		{ID: "1", Title: "Modulo 1: Bienvenidos a A-linea Academy", Published: at(3)},
		{ID: "2", Title: "Modulo 2: Flujos del Proceso", Published: at(3)},
		{ID: "3", Title: "Módulo 3: Registros y Escaneo", Published: at(3)},
	}

	got := make([]string, 0, len(items))
	for _, v := range CourseOrder(items) {
		got = append(got, v.ID)
	}
	want := []string{"1", "2", "3", "4", "9"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestCourseOrderPutsLooseVideosLastNewestFirst(t *testing.T) {
	items := []Video{
		{ID: "taller-viejo", Title: "Taller de escaneo", Published: at(1)},
		{ID: "mod2", Title: "Modulo 2: Flujos", Published: at(2)},
		{ID: "taller-nuevo", Title: "Taller de planificación", Published: at(20)},
		{ID: "mod1", Title: "Modulo 1: Bienvenida", Published: at(3)},
	}

	got := make([]string, 0, len(items))
	for _, v := range CourseOrder(items) {
		got = append(got, v.ID)
	}
	want := []string{"mod1", "mod2", "taller-nuevo", "taller-viejo"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestCourseOrderDoesNotMutateInput(t *testing.T) {
	items := []Video{
		{ID: "2", Title: "Modulo 2: B"},
		{ID: "1", Title: "Modulo 1: A"},
	}
	CourseOrder(items)
	if items[0].ID != "2" {
		t.Fatalf("input was reordered: %v", items)
	}
}

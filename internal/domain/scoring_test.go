package domain

import "testing"

func TestScore(t *testing.T) {
	for _, tc := range []struct {
		name                        string
		correct                     bool
		elapsedMS, durationMS, want int
	}{
		{"incorrecta inmediata", false, 0, 20000, 0},
		{"incorrecta al final", false, 20000, 20000, 0},
		{"inicio", true, 0, 20000, 1500},
		{"cinco segundos de veinte", true, 5000, 20000, 1375},
		{"mitad", true, 15000, 30000, 1250},
		{"vencimiento", true, 20000, 20000, 1000},
		{"antes del inicio", true, -1, 20000, 1500},
		{"después del vencimiento", true, 20001, 20000, 1000},
		{"justo sobre medio punto", true, 19979, 20000, 1001},
		{"medio punto exacto", true, 19980, 20000, 1001},
		{"justo bajo medio punto", true, 19981, 20000, 1000},
		{"duración impar", true, 1, 3, 1333},
		{"duración nula", true, 0, 0, 0},
		{"duración negativa", true, 0, -1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := Score(tc.correct, tc.elapsedMS, tc.durationMS); got != tc.want {
				t.Errorf("Score(%t, %d, %d) = %d, esperado %d", tc.correct, tc.elapsedMS, tc.durationMS, got, tc.want)
			}
		})
	}
}

func TestScoreNeverIncreasesWithElapsedTime(t *testing.T) {
	const durationMS = 120000
	previous := 1500
	for elapsed := 0; elapsed <= durationMS; elapsed++ {
		got := Score(true, elapsed, durationMS)
		if got < 1000 || got > previous {
			t.Fatalf("a los %d ms el puntaje pasó de %d a %d", elapsed, previous, got)
		}
		previous = got
	}
}

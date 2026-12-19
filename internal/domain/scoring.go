package domain

// Score devuelve los puntos de una respuesta ya aceptada por el servidor.
// elapsedMS se mide hasta la recepción de la respuesta. durationMS es la
// duración programada de la pregunta, incluso si el docente la cerró antes.
func Score(correct bool, elapsedMS, durationMS int) int {
	const base, maxBonus = 1000, 500
	if !correct || durationMS <= 0 {
		return 0
	}

	remainingMS := durationMS - min(max(elapsedMS, 0), durationMS)
	// Redondear al entero más cercano sin perder medios puntos por precisión.
	bonus := (maxBonus*remainingMS + durationMS/2) / durationMS
	return base + bonus
}

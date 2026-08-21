package main

import (
	"fmt"
	"sync"
)

// EvaluacionDocente incluye un nuevo criterio: Claridad.
type EvaluacionDocente struct {
	DominioTema int
	Claridad    int
	Puntualidad int
}

var mu sync.Mutex
var historial []string

// CalcularPromedio incorpora Claridad como nuevo elemento de evaluación.
func CalcularPromedio(e EvaluacionDocente) float64 {
	total := e.DominioTema + e.Claridad + e.Puntualidad
	return float64(total) / 3.0
}

// GuardarEvaluacion protege el historial ante accesos concurrentes.
func GuardarEvaluacion(nombre string, promedio float64) {
	mu.Lock()
	defer mu.Unlock()
	historial = append(historial, fmt.Sprintf("%s => %.2f", nombre, promedio))
}

func main() {
	evaluacion := EvaluacionDocente{
		DominioTema: 5,
		Claridad:    4,
		Puntualidad: 5,
	}

	promedio := CalcularPromedio(evaluacion)
	GuardarEvaluacion("Docente", promedio)

	fmt.Printf("Promedio de evaluación: %.2f\n", promedio)
	fmt.Println("Historial:", historial)
}

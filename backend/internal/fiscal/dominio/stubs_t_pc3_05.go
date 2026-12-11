package dominio

import "pos/backend/internal/shared/dinero"

// STUBS de T-PC3-05 (QA): firmas vacías para que compilen las pruebas; dev-backend las llena y borra este archivo.

// HabilitaRubros dice si los rubros habilitados cubren los del ticket y cuáles faltan; sin habilitados = todos.
func HabilitaRubros(habilitados, delTicket []int64) (bool, []int64) { return false, nil }

// ExigeIdentificacion: monto igual o superior al tope (tope 0 = nunca).
func ExigeIdentificacion(monto, tope dinero.Centavos) bool { return false }

// ValidarReceptor valida documento y condición; condiciones nil o vacío = respaldo {1,4,5,6}.
func ValidarReceptor(r Receptor, condiciones []int) error { return nil }

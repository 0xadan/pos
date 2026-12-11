package dominio

import (
	"encoding/xml"
	"strings"
	"testing"
	"time"
)

// RF-09 (el TA se reutiliza hasta vencer, con margen de renovación).
func TestTASirve_RF09(t *testing.T) {
	vence := time.Date(2026, 12, 12, 3, 0, 0, 0, time.UTC)
	ta := TA{Token: "tok", Sign: "sig", Vence: vence}
	margen := 10 * time.Minute
	casos := []struct {
		nombre string
		ahora  time.Time
		sirve  bool
	}{
		{"vigente, a una hora", vence.Add(-time.Hour), true},
		{"11 minutos antes del vencimiento", vence.Add(-11 * time.Minute), true},
		{"justo en el margen de 10 minutos", vence.Add(-margen), false},
		{"dentro del margen (9 minutos)", vence.Add(-9 * time.Minute), false},
		{"justo al vencer", vence, false},
		{"vencido", vence.Add(time.Minute), false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if got := ta.Sirve(c.ahora, margen); got != c.sirve {
				t.Fatalf("Sirve(%v) = %v; se esperaba %v", c.ahora, got, c.sirve)
			}
		})
	}
}

type traXML struct {
	XMLName xml.Name `xml:"loginTicketRequest"`
	Header  struct {
		UniqueID       string `xml:"uniqueId"`
		GenerationTime string `xml:"generationTime"`
		ExpirationTime string `xml:"expirationTime"`
	} `xml:"header"`
	Service string `xml:"service"`
}

// RF-09, RNF-15 (el TRA va en hora de Buenos Aires, ±10 minutos).
func TestArmarTRA_RF09_RNF15(t *testing.T) {
	ahora := time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC) // 12:00 -03:00
	s, err := ArmarTRA("wsfe", ahora)
	if err != nil {
		t.Fatalf("ArmarTRA: %v", err)
	}
	var tra traXML
	if err := xml.Unmarshal([]byte(s), &tra); err != nil {
		t.Fatalf("el TRA no es XML válido: %v\n%s", err, s)
	}
	if tra.Service != "wsfe" {
		t.Errorf("service = %q; se esperaba wsfe", tra.Service)
	}
	if tra.Header.GenerationTime != "2026-12-11T11:50:00-03:00" {
		t.Errorf("generationTime = %q; se esperaba 2026-12-11T11:50:00-03:00", tra.Header.GenerationTime)
	}
	if tra.Header.ExpirationTime != "2026-12-11T12:10:00-03:00" {
		t.Errorf("expirationTime = %q; se esperaba 2026-12-11T12:10:00-03:00", tra.Header.ExpirationTime)
	}
	if strings.TrimSpace(tra.Header.UniqueID) == "" {
		t.Errorf("uniqueId vacío")
	}
	otro, err := ArmarTRA("wsfe", ahora.Add(time.Second))
	if err != nil {
		t.Fatalf("ArmarTRA: %v", err)
	}
	var tra2 traXML
	if err := xml.Unmarshal([]byte(otro), &tra2); err != nil {
		t.Fatalf("XML inválido: %v", err)
	}
	if tra2.Header.UniqueID == tra.Header.UniqueID {
		t.Errorf("uniqueId repetido para instantes distintos: %q", tra.Header.UniqueID)
	}
}

// RF-09 (servicio obligatorio; nunca se arma un TRA sin servicio).
func TestArmarTRA_ServicioVacio_RF09(t *testing.T) {
	if _, err := ArmarTRA("", time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC)); err == nil {
		t.Fatal("ArmarTRA con servicio vacío debe fallar")
	}
}

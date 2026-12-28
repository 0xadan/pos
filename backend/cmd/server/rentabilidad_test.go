package main

import (
	"testing"

	pagosdominio "pos/backend/internal/pagos/dominio"
	posdom "pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

// RF-22 (T-PC5-06): config/rentabilidad.json, defectos y errores.
func TestConfigRentabilidad_DefectoEInvalida(t *testing.T) {
	c, err := cargarConfigRentabilidad(t.TempDir() + "/no-existe.json")
	if err != nil || c != posdom.ConfigRentabilidadPorDefecto() {
		t.Fatalf("%+v %v", c, err)
	}
	c, err = decodificarConfigRentabilidad([]byte(`{"margen_alto_pb": 3000}`))
	if err != nil || c.MargenAltoPB != 3000 || c.MargenBajoPB != 1000 {
		t.Fatalf("%+v %v", c, err)
	}
	if c.ComisionAvisoDias != 30 || c.ComisionAvisoPagos != 10 || c.ComisionAvisoPB != 10 {
		t.Errorf("sin los números del aviso de comisión rigen los de RN-26: %+v", c)
	}
	for _, mal := range []string{`{"comision_aviso_dias": 0}`, `{"comision_aviso_pagos": 0}`, `{"comision_aviso_pb": 0}`, `{`, `{"margen_bajo_pb": 9000}`, `{"frecuencia_corte_pb": 0}`, `{"otro": 1}`, `{} {}`} {
		if _, err := decodificarConfigRentabilidad([]byte(mal)); err == nil {
			t.Errorf("%s debería fallar", mal)
		}
	}
}

// RN-26, RF-75 (T-NUE-132): el aviso de «Hoy» por la comisión que cobra Mercado Pago.
func TestAvisoComision_Texto(t *testing.T) {
	seis, cargada := 6, dinero.PuntosBasicos(80)
	base := pagosdominio.ComparacionComision{CuentaCobroID: 7, CuentaNombre: "Almacén MP", Medio: "QR", Pagos: 23, PromedioPB: 120, CargadaPB: &cargada}
	con := func(f func(*pagosdominio.ComparacionComision)) pagosdominio.ComparacionComision {
		c := base
		f(&c)
		return c
	}
	for _, c := range []struct {
		comparacion pagosdominio.ComparacionComision
		texto       string
	}{
		{base, "En QR te cobran 1,2 % y tenés cargado 0,8 %. Cuenta Almacén MP."},
		{con(func(c *pagosdominio.ComparacionComision) { c.CargadaPB = nil }), "En QR te cobran 1,2 % y no tenés cargada la comisión. Cuenta Almacén MP."},
		{con(func(c *pagosdominio.ComparacionComision) { c.Medio, c.PromedioPB = "TRANSFERENCIA", 99 }), "En transferencia te cobran 0,99 % y tenés cargado 0,8 %. Cuenta Almacén MP."},
		{con(func(c *pagosdominio.ComparacionComision) { c.Medio = "TARJETA" }), "En tarjeta en 1 pago te cobran 1,2 % y tenés cargado 0,8 %. Cuenta Almacén MP."},
		{con(func(c *pagosdominio.ComparacionComision) { c.Medio, c.Cuotas = "TARJETA", &seis }), "En tarjeta en 6 cuotas te cobran 1,2 % y tenés cargado 0,8 %. Cuenta Almacén MP."},
	} {
		a := avisoComision(c.comparacion)
		if a.Texto != c.texto || a.Codigo != "COMISION_DISTINTA" || a.Nivel != "advertencia" || a.Datos["cuenta_id"] != int64(7) {
			t.Errorf("aviso = %+v; quiero %q", a, c.texto)
		}
	}
}

# Revisión — T-PC5-06

Modo backend, riesgo alto. Revisores: `revisor-pruebas` (con revisión de dinero) y `revisor-datos`. Sin bloqueantes.

| # | Severidad | Hallazgo | Resolución |
| :--- | :--- | :--- | :--- |
| 1 | IMPORTANTE | 10 de 13 mutaciones sobrevivían: bordes del mapa (`>=` margen alto y ticket Gancho, corte 20 % superior e inferior, alta en el límite de 60 días), empate de vigencia, devolución sin líneas, `repartir` sin peso | Corregido: `TestMapa_BordesExactos`, `TestTarifaVigente_EmpateYBorde`, `TestRepartir_SinPesoVaTodoALaPrimera`, `TestRentabilidad_DevolucionSinLineasRevierteComision`; se volvieron a probar 4 mutaciones y mueren |
| 2 | IMPORTANTE | Valor esperado de CP-66 calculado con la misma función que el código | Corregido: valores escritos a mano (1.980 en total; 659 y 1.321 por línea) |
| 3 | MENOR | `time.Now()` en pruebas del mapa | Corregido: fecha fija |
| 4 | IMPORTANTE (rendimiento) | `cobro_recibido` se filtra por `fecha_pago` sin índice global | Diferido: tabla chica (cobros sin venta); si crece, índice en una migración nueva (no se edita la 0041) |
| 5 | MENOR | Sumas crudas (`+=`) y productos de margen sin chequeo de desborde | Aceptado: importes acotados por CHECK (≤ $100.000.000) |
| 6 | MENOR | Unicidad «primera fila» solo en el servicio | Aceptado: una conexión de escritura, transacción única |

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

## Pantalla (modo frontend, 2026-12-17)

Revisores: alcance, dinero, pruebas, caja, disenador, pagos

| # | Revisor | Severidad | Hallazgo | Resolución |
| :--- | :--- | :--- | :--- | :--- |
| P1 | alcance | IMPORTANTE | Faltaba la entrada de la pantalla en `CHANGELOG.md` (y la del texto «La comisión va de 0 % a 100 %.») | Corregido (F6 adelantada) |
| P2 | alcance | MENOR | `FRONTEND-PENDIENTE.md` y la marca del plan sin actualizar | Corregido en el cierre |
| P3 | dinero | MENOR | `textoPb` (comisiones) y `textoPorcentajePb` (rentabilidad) duplicadas; `pasoBarra` seguro hasta 10^10 centavos | Aceptado (las dos son aritmética entera probada; idea de unificarlas, sin efecto en importes) |
| P4 | pruebas | IMPORTANTE | `hayEstimadasMapa` sin caso `false` (SIN_CLASIFICAR estimado único; todo real) | Corregido: dos casos nuevos en `rentabilidad.test.ts` |
| P5 | pruebas | MENOR | `pasoBarraNeta(0, 0)` sin prueba | Corregido |
| P6 | pruebas | — | 6 mutaciones: 3 muertas, 2 vivas equivalentes (regex de cuotas; neta 0 = barra 0), 1 viva (P4) que ahora muere | — |
| P7 | caja | IMPORTANTE (aceptable) | Ráfaga del lector con foco en un campo de fecha: Chromium dispara `change` por tecla y salen GET intermedios | Aceptado por el revisor: solo lectura, `crearCargaRentabilidad` descarta respuestas viejas y el período final se restaura; la e2e lo comprueba. Anotado en `ESTADO.md` |
| P8 | caja | MENOR | Rentabilidad deshabilitada sin turno, como el Informe de control | Aceptado (mismo criterio que su vecino) |
| P9 | disenador (ronda 1) | IMPORTANTE ×10 | Filas 61 px, franja 45 px, círculo de error 64 px, fechas 158 px, tabla de Comisiones compacta, campos 56 px, Cuotas y Comisión en dos columnas, vacío vertical, foco inicial en Comisión, capturas en el estado del dibujo; prueba del lector inestable | Corregido (props opcionales apagadas por defecto en `PildorasPeriodo`, `TablaGestion`, `FilaGestion`, `EstadoVacio`); e2e del lector determinista (6/6 con `--repeat-each=6`) |
| P10 | disenador (ronda 2) | MENOR | Ícono del vacío de Comisiones; orden del fixture «Por producto» distinto del backend (neta descendente) | Corregido (`icono="rayas"`; fixture en el orden del backend) |
| P11 | disenador (ronda 2) | MENOR | Foco en Comisión en las capturas de `Comisiones`/`Historial`, anillo de foco del marco en `ComisionesErrorFecha`, columnas de Historial corridas 7–10 px y «Cargada» en gris, fechas 6 px a la derecha; en `CuentasCobroComisiones` la línea bajo el título, «Comercio» resaltado, «Probar» ausente en cuentas manuales y el marco viejo de Gestión | Listado como diferencias para el Dueño en `ESTADO.md` (lo de Configuración es de la pantalla existente, fuera de esta tarea) |
| P12 | pagos | IMPORTANTE | Tras un error de red o 5xx al guardar, si el GET de control también fallaba, el botón seguía activo y un segundo clic mandaba el POST a ciegas (sin clave idempotente: fila y auditoría duplicadas); si el GET mostraba la fila, el formulario no se limpiaba | Corregido: guardar exige la lista cargada; `filaGuardadaDe` reconoce la fila nueva igual y la da por guardada (también al «Reintentar»); 400/403/404/409 son rechazos seguros sin GET. Vitest 4 casos; e2e 2 casos (POST que se guarda y se corta; con y sin GET caído), `comisiones.spec.ts` 13/13 |
| P13 | pagos | MENOR | Tras un guardado ok con el GET caído saltaba a «Historial» | Corregido en la misma tanda (queda en error de carga) |

# Implementación — T-PC3-05

## Tandas 1 y 2a (resumen)
- Tanda 1 (dominio): `rubros.go`, `receptor.go`, `politica.go` en verde; stubs borrados.
- Tanda 2a (integración): migración 0021, `validacion_fiscal.go` (rubros → tope congelado → receptor, misma tx y antes de MP), puerto `CuitsFacturables` + `RubrosHabilitados`/`CondicionesIVA`, `tope_centavos` en `VentaConfirmada`. Todo en verde.
- Desvíos de 2a: dec. 11 afinada (en `EnCurso` sin receptor nuevo se conserva el guardado solo si algún comprobante llega al tope); `adaptadores/fiscal` lee las tablas directo (provisorio, 2b lo pasa a `fiscal/servicio`); `Repartidor` no propaga el tope y `ConTopeReceptor` no está en `main.go` (2b).
- `TestMigracion0021_TopeCongelado_Inmutable_Dec12` ya pasa hoy (`go test ./migrations` en verde).

## Tanda 2b — pruebas (QA) — en rojo
`go vet ./...` limpio; `go test ./...` falla solo en las pruebas nuevas (aserción, 404 de ruta o función stub vacía).

| Archivo | Pruebas | Cubre | Rojo por |
| :--- | :--- | :--- | :--- |
| `fiscal/servicio/condiciones_test.go` | `TestCondiciones_Refresco` (7: respaldo sin llamar a ARCA, persiste clase C con plazo ≤ 10 s, 1 vez/día, +24 h reemplaza entera, falla conserva, no bloquea) | RN-11, dec. 8 | stub `Listar` vacío y `Disparar` no llama |
| `fiscal/servicio/facturacion_receptor_test.go` | `TestFacturacion_ConReceptor` (96/DNI/5 y 80/CUIT/6, reentrega 2× = 1 fila, inmutable, sin documento en logs), `_SobreTopeSinReceptor` (los demás se crean, Warn con venta_id y pago_id) | RN-09, RN-11, dec. 16 | comprobante sale 99/"0"/5; crea el que no debía |
| mismo | `TestFacturacion_ExistentesSinRubros` (CP-07 y CP-35, con/sin/0 tope, `cuit_rubro` cargado), `_CobroCCSinCambios` (99/"0"/5 aunque el evento traiga tope) | regresión, dec. 17 | **ya pasan** (guardas de regresión) |
| `fiscal/adaptadores/http/rubros_test.go` | `TestRubrosCUIT_PINyAuditoria` (401, 409 `pin_requerido`, 403, 400 `rubros_vacios`/`datos_invalidos`, 404, guarda, audita sin PIN, sin cambios no audita, Origin ajeno), `TestCondicionesIVA_API` | RN-21, dec. 2, 8 | 404: la ruta no existe |
| `pos/servicio/repartidor_tope_test.go` | `TestRepartidor_PropagaTopeCentavos` (valor, 0, ausente) | dec. 12 | el payload derivado no lleva el tope |
| `pos/servicio/apertura_cobro_comprobante_test.go` | `TestAperturaCobro_TopeCongelado_HastaElComprobante`: QR con DNI → comprobante 96/DNI/5 con el tope subido; el tope congelado manda si baja | dec. 12 | comprobante 99/"0"/5 (sin receptor); el 2.º caso ya pasa |
| `pos/adaptadores/http/aptitud_cobro_test.go` | `GET /api/caja/ticket/aptitud-cobro`: `_CP28_RN09`, `_TopeCero`, `_Condiciones`, `_PrecargaInvalida` (DV malo e inventado → null), `_ReceptorFijado`, `_Errores` | CP-28, CP-08, dec. 10, 11 | 404: la ruta no existe |
| `pos/adaptadores/fiscal/adaptador_test.go` | `_CondicionesIVA_OfflineNoLlamaAWSFE` (respaldo sin caché, 0 llamadas a WSFE), `_RubrosHabilitados` | dec. 2, 8 | adaptador devuelve vacío; rubros ya pasa |

### Contratos y stubs (dev-backend los llena)
- `fiscal/servicio/stubs_t_pc3_05_2b.go` (borrar al implementar `condiciones.go`): `FuenteCondiciones`, `Condiciones`, `NuevasCondiciones(base, fuente, reloj)`, `Listar(ctx, q)`, `Disparar(cuit)` (no bloquea), `Esperar()`, `(*Servicio).ConCondiciones`. `ClienteWSFE` ya cumple `FuenteCondiciones`.
- Rutas nuevas: `GET`/`PUT /api/fiscal/cuits/{cuit}/rubros` (`{rubro_ids, pin}`), `GET /api/fiscal/condiciones-iva` → `{"condiciones":[{id,descripcion}]}`, `GET /api/caja/ticket/aptitud-cobro` (forma en el encabezado del test). Códigos como las rutas fiscales actuales: 409 `pin_requerido` (no 401/403 del plan), 403 `pin_incorrecto`, 400 `rubros_vacios`.
- `VentaFacturacionPedida` suma `tope_centavos` y el manejador copia el receptor de `venta.receptor_*` al comprobante. `pos/adaptadores/fiscal` debe devolver el respaldo {1,4,5,6} cuando no hay caché.
- Cambios en pruebas existentes: `cobro_test.go` (http) suma opciones `puertoFiscal` y `topeReceptor`. `conReceptor` baja el trigger `venta_receptor_estado` solo en la base temporal (el fixture nace Confirmada).
- Pendiente: Vitest y Playwright (tanda 3). Faltó probar la señal de refresco tras la emisión (`emision.go`): `Disparar` se prueba aparte.

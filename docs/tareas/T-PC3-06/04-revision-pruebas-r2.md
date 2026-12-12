# Revisión de pruebas, ronda 2 — T-PC3-06 (revisor-pruebas)

Alcance: pruebas nuevas de `git diff 3e0e948..HEAD`. Mutación a mano en worktrees temporales (borrados). Backend con `go test`, frontend con Vitest y el e2e `consultar-ventas-factura.spec.ts`.

Mutaciones: 45 probadas, 30 murieron, 15 sobrevivieron (2 equivalentes o de bajo valor, 1 detectada solo a veces).

## Hallazgos

### BLOQUEANTE
Ninguno.

### IMPORTANTE
1. **Cableado del error "sin CAE" no probado** (`backend/internal/hardware/adaptadores/fiscal/fuente.go:120`, mutación F6). Cambiar `hwdominio.ErrFacturaSinCAE` por `fiscaldominio.ErrSinCAE` deja todo en verde. El manejador (probado con un falso) depende de ese error exacto para no reintentar. `TestFuente_FacturaSinCAE` (`fuente_test.go:150`) solo comprueba `err != nil`. Agregar `errors.Is(err, hwdominio.ErrFacturaSinCAE)` para el comprobante PendienteCAE.
2. **Plazo total de Emitir: dos tramos sin prueba** (`emision.go`). P5/P7: con `FECAESolicitar` rechazado y el `FECompConsultar` posterior colgado, usar `ctx` en vez de `red` (o escribir el incierto con `red`) sobrevive. P6: `puntoVenta(ctx, …)` (el TA de WSAA) sobrevive; el comentario de `PlazoEmision` dice que el TA entra en el plazo. Los tres casos colgantes existentes solo cubren `UltimoAutorizado`, `SolicitarCAE` y `ConsultarComprobante` directo. Faltan: rechazo + consulta colgada (esperado: queda incierto, no libera el número) y TA colgado.
3. **Modal Alt+T sin pruebas de las correcciones de carrera** (`ModalConsultarVentas.svelte`). Sobreviven, con el e2e entero en verde:
   - M3: aplicar la lista de una venta vieja (sin `esVigente`).
   - M7: no limpiar `comprobantes`, `telefono` y `detalle` al cambiar de venta.
   - M4: sin la guarda `registrandoEntrega` (doble clic en WhatsApp / "No la quiere").
   - M6: `ocupado` sin `registrandoEntrega`.
   - M5: sin `limpiarTemporizadorFacturas` antes del `setTimeout`.
   `vigencia.test.ts` prueba solo la utilidad, no su uso. El riesgo es que Imprimir o "No la quiere" caigan sobre el comprobante de otra venta (entrega fiscal mal registrada). Agregar un test de componente con `listar` diferido (resuelve en orden inverso) o un e2e con `page.route` demorado.
4. **Prueba de snapshot único probabilística** (`fuente_test.go`, `TestFuente_EventoYListaDelMismoSnapshot`). Con la lista leída antes y en lectura aparte (el defecto original) falló en 3 de 10 corridas con `-count=10`, y en 0 de 3 corridas sueltas. En CI puede pasar en verde con el defecto. Subir la presión (más ciclos o ventas por lector) o forzar el intercalado de forma determinista (un falso `ComprobantesDeVentaEn` que escribe entre las dos lecturas).
5. **Índice 0024 sin discriminar la columna** (`0024_comprobante_fiscal_venta.sql`, T3). Un índice sobre `(id) WHERE venta_id IS NOT NULL` pasa `TestComprobanteFiscalVenta0024_Indice` y `…ConsultaUsaElIndice` (solo buscan el nombre y "venta_id" en el WHERE). Exigir `(venta_id=?)` en el plan de `EXPLAIN QUERY PLAN`.

### MENOR
6. F2: la cláusula `ultimo_error IS NOT NULL` del `ConError` previo a reservar no se prueba sola (el caso la acompaña con `intentos = 1`). El outbox sube `intentos` junto con el error, así que es casi equivalente. Un caso `intentos = 0, ultimo_error = 'x'` lo fija.
7. F5: sacar el `continue` para comprobantes que no son PendienteCAE sobrevive (un comprobante con CAE y evento de emisión en error no ocurre en la práctica). Equivalente en la práctica.
8. C4: el clic de Reintentar (`alReintentar`) solo lo cubre el e2e (M1 murió ahí), no Vitest, porque el test de componente es de render del servidor.
9. C6: la condición "Sin teléfono" sin `fechaCbte !== null` sobrevive; agregar un caso con `fechaCbte: null`.

## Lo que murió (30)
- `PlazoEmision` (10 s, 0) y `UltimoAutorizado`, `SolicitarCAE`, `consultar` de `Emitir` con `ctx`; incierto de `enviar` y de `Emitir` con `red` (P1-P4, P8-P10).
- Orden cajón → facturación → ticket (O1).
- `ConError`: sin `estado='ERROR'`, sin `intentos`, sin filtro por `comprobante_id`; evento 0 siempre resuelta (F1, F3, F4, F7).
- `sinResolver` y `ConError` en el manejador; borde igual de la espera (`<=`); `ErrFacturaSinCAE` en `bytesSoloFactura` (H1-H3).
- QR: fecha de Buenos Aires con cruce de día, `MontoCentavos <= 0`, `cae <= 0` (Q1-Q3).
- Migración 0024: trigger de alta (dos variantes) y índice no parcial (T1, T2, T4).
- `vigencia.ts` (V1-V3); Reintentar en el componente, texto "Abierta en WhatsApp", condición "Sin teléfono" con QR (C1, C2, C3, C5); Reintentar e2e y mostrar el bloque con error (M1, M2).

## Checklist
- Valores exactos, sin `time.Now` ni `Sleep` en las pruebas Go nuevas, sin `t.Skip` nuevo.
- Excepción: `emitirAcotado` mide con `time.Now` real (ventana 150 ms a 1,5 s); riesgo de falso rojo en CI cargado, no de falso verde.
- Transiciones inválidas y entrega sin CAE cubiertas (trigger de alta y de actualización).
- Los 3 hallazgos IMPORTANTES de la ronda 1 (`sinResolver`, fecha del QR en BA, borde de la espera) quedaron cerrados: sus mutaciones ahora mueren.

Mutaciones: 45 probadas, 15 sobrevivieron: `emision.go` (consultar tras rechazo, P5; `puntoVenta`, P6; incierto tras rechazo, P7), `fuente.go:120` (F6), `fuente.go` (`ultimo_error`, F2; `continue`, F5), `0024_comprobante_fiscal_venta.sql` (T3), `ComprobantesVenta.svelte` (C4, C6), `ModalConsultarVentas.svelte` (M3, M4, M5, M6, M7); más la del snapshot en `fuente.go` detectada solo a veces (contada aparte, hallazgo 4).

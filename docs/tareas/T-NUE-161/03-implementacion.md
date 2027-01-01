# Implementación — T-NUE-161

Commit base `1f0b989d`.

## Tanda 3 — pantalla (pruebas primero)
- qa-pruebas, en rojo: `frontend/src/lib/sorteos{Api,Vista,Detalle,Dialogos,Cupon}.test.ts` (unas 96), `lib/fixtures/sorteo.ts`, `e2e/sorteo.spec.ts` (2, sin correr).
- Módulos que esperan (firmas al principio de cada prueba): `lib/sorteosApi.ts`, `lib/sorteosVista.ts`, `lib/sorteosDialogos.ts` (`pidePinSorteo`), `lib/sorteosCupon.ts`; el Cajero entra a `ofertas` en `gestion.ts`. `data-testid` en la cabecera de la spec.
- Los nombres del JSON (`situacion`, `anteriores[].motivo`, `detalle.campo`…) están en la cabecera de `fixtures/sorteo.ts` y valen para el servidor.
- Pruebas viejas que cambian: `lib/gestion.cajero.test.ts` y `e2e/carteles.spec.ts` «RN-21 el Cajero no ve carteles».
- En la e2e, elegir ganador y retiro van con rutas simuladas y `page.clock` (el reloj del servidor de e2e no se adelanta).
- Decidido: se puede suspender mientras no haya ganador (fila 78); con `otro_en_marcha` se muestra el texto del servidor.

## Tandas 1, 2a y 2b — servidor (pruebas primero)
- qa-pruebas, en rojo por símbolos, tablas y `relojSorteo`/`azarSorteo` que faltan. T1: 11 (`ofertas/dominio/sorteo{,_numeros,_situacion,_enlace}_test.go`, `shared/dinero`, `pos/dominio`, golden con 7 volcados `testdata/escpos/cupon_sorteo_*.txt`). T2a: 19 (`migrations/sorteo_test.go`, `cmd/server/sorteo_test.go`, `sorteo_ganador_test.go`, ayudas en `sorteo_ayudas_test.go`). T2b: 19 (`sorteo_venta_test.go`, `sorteo_outbox_test.go`). Editados: `esquema_test`, `cruces_tablas_test`, `flags_test` (`sorteos`, `sorteo_gratis_por_dia`), `ayudas_test` (volcado de `GS B`), `rutas-sin-celular.txt` (13 rutas).
- Dominio: `NumerosPorCompra(base,monto,tope)(int,bool)`, `QuedanTrasDevolver(tenia,base,devuelto,monto,tope)int`, `ValidarSorteo(DatosSorteo,activar,ahora)[]ErrorSorteo{Campo,Mensaje}`, `SituacionDelSorteo(estado,desde,hasta,*GanadorSorteo,ahora)`, `RetiraHasta(fechaSorteo,elegido,plazo)string`, `PuedeElegirOtro(g,ahora)`, `NormalizarEnlaceGrupo(s)(string,bool)`, `dinero.VentasDeMas(costo,pb)(Centavos,bool)`, `pos.BaseSorteo(items,fiado)`, `pos.DevueltoSorteo(items,map[itemID]Centavos)`.
- Cupón: `ImpresoCuponSorteo(DatosCuponSorteo,columnas)`; `Linea.Tamano` (3 → `GS ! 34`), `QRModulo` (8, corrección L), `Invertido` (`GS B`); orden ESC a, ESC E, GS B, GS !; todo centrado; banda REIMPRESIÓN a todo el ancho; nombre `GS ! 17`.
- Cableado: `var relojSorteo reloj.Reloj` y `var azarSorteo` (`Indice(n)(int,error)`) en `main.go`. Evento `CuponSorteoImpresionPedida` con solo ids. SHA-256 en hex de los números unidos por `\n`.
- Tablas y columnas: cabecera de `migrations/sorteo_test.go` (suma `suspendido_en`; `sorteo_anulacion.devolucion_id` admite NULL; `costo_centavos` del premio es unitario; `compras_hasta` = 23:59:59.999 AR).
- API y JSON: cabecera de `sorteo_ayudas_test.go`, con los nombres de `fixtures/sorteo.ts` (ficha sin envoltorio en el GET, `{sorteo}` en POST/PUT, `suspendido_el`, `ventas`, `resultado`/`anteriores`/`otro_desde`, `error.campo`); ganador `{resultado:{id,numero,retira_hasta}}`, retiro `{retiro}`, `ejemplos:[{compra_centavos,numeros}]`.
- El fiado no suma (fila 79). Sin cubrir por pruebas: Point y QR integrado, venta sin sistema, dos ventas simultáneas.

### Parte B — cupón impreso y base de la compra (dev-backend), verde
- Nuevos `hardware/dominio/cupon_sorteo.go` y `pos/dominio/base_sorteo.go`; `hardware/dominio/escpos.go` suma `Tamano`, `QRModulo`, `Invertido`. Los 7 volcados y las dos pruebas de `pos/dominio` en verde, sin tocar pruebas ni goldens existentes.
- `ImpresoCuponSorteo(DatosCuponSorteo, columnas int) ([]byte, error)`; `DatosCuponSorteo{Comercio; Sorteo, FechaSorteo, RetiraHasta string; Premio []PremioCupon{Nombre, CantidadMilesimas}; Numeros []int; NumeroTicket int64; Creado time.Time; Enlace string; Reimpresion bool}`.
- Un enlace que la impresora no puede codificar se omite junto con las frases del grupo; una fecha que no sea AAAA-MM-DD da error. El tope de 120 bytes del enlace lo valida `ofertas`.

### Tanda 3 — pantalla (dev-frontend)
- `lib/sorteos{Api,Vista,Dialogos,Cupon}.ts`, `components/sorteos/`, `views/Ofertas.svelte`, `lib/gestion.ts`, `MenuPrincipal.svelte` (Cajero sin avisos), `BuscarProductoOferta.svelte`, `lib/auditoriaVista.ts`. Las 96 de sorteos en verde.
- Pruebas viejas cambiadas (decisión 65: el Cajero ve «Ofertas» solo con Sorteos): `lib/gestion.cajero.test.ts`, `e2e/carteles.spec.ts`, `stores/ruta.pantallas.test.ts`, `e2e/ofertas.spec.ts`.
- Contrato a confirmar con el servidor: editar un sorteo activo manda `activar:false` y no lo vuelve a borrador; el contador de gratis sale de «en marcha»; la búsqueda de cupones trae todas las páginas; `intentos_restantes` en el PIN errado.
- Desvíos: el monto del formulario va sin separador de miles; «Vence hoy.», «Queda 1 día.» y los rótulos de auditoría son textos nuevos; la pestaña «Lista» pasa a «Ofertas», como en la lámina del Dueño.

### Parte A — dominio, migración 0151, servicio, API y cableado (dev-backend)
- `backend/migrations/0151_sorteo.sql`; `ofertas/{dominio,servicio,adaptadores/{sqlite,http,ventas,catalogo,usuarios}}/sorteo*.go` y `adaptadores/azar/`; `shared/dinero/sorteo.go`, flags, `config/features.json` (`sorteos`, `sorteo_gratis_por_dia`), `permisos/rutas.go`, `cmd/server/main.go`, `contabilidad/servicio/mermas.go` (`RegistrarConsumoTx`), `pos/servicio/sorteos.go`, `pos/adaptadores/ofertas/sorteos.go`.
- Pruebas corregidas por el orquestador: al JSON de `flags_test.go` le faltaban las dos llaves nuevas; `TestSorteo_Retiro` daba de baja un producto sin `deleted_at` (violaba el CHECK de la tabla).
- Enganche para la parte C. Venta y devolución: `svcPOS.ConSorteos(posofertas.NuevoSorteos(svcSorteos))` (falta `ConSorteos`); puerto `pos/servicio.Sorteos`: `EntregarTx(ctx, tx db.Ejecutor, VentaConNumeros{VentaID, UsuarioID, ConfirmadaEn, Base, Fiado}) (impresionID int64, error)`, dentro de `db.EnSavepoint` antes de `VentaConfirmada`; `AnularTx(ctx, tx, DevolucionDeNumeros{VentaID, DevolucionID, Devuelto (acumulado), Anulada}) error`, sin savepoint. Impresión: evento `EventoCuponSorteoImpresionPedida` con `{"impresion_sorteo_id": N}` (0 = nada); manejador con `(*ofservicio.Sorteos).DatosImpresion(ctx, id) (CuponImprimible, imprimir bool, error)` y `MarcarImpresoTx(ctx, tx, id)`; gratis y reimpresión ya publican el evento.
- Desvíos: un PIN puesto en el sorteo vale solo para esa acción (no deja al Dueño verificado); el tope de cupones gratis cuenta todos los del día; tope de números ≤ 100 y plazo ≤ 365 días; textos nuevos «El último día ya pasó.», «Poné hasta 100.», «Poné hasta 365.», «Ese cupón no tiene números válidos.», «Ese cupón no existe.». `retiro` es `{entregado_en, usuario}`.

### Parte C — venta, devolución e impresión (dev-backend)
- Nuevos `hardware/servicio/cupon_sorteo.go`, `hardware/adaptadores/ofertas/cupon.go`; modificados `cmd/server/main.go`, `hardware/{hardware.go,servicio/manejadores.go}`, `pos/servicio/{sorteos,servicio,cobro,cobro_parcial,devolucion,eventos,repartidor}.go`, `pos/dominio/base_sorteo.go`, `pos/adaptadores/sqlite/devoluciones.go`, `shared/permisos/rutas.go` (4 rutas del Cajero clasificadas).
- Enganches: `pos/servicio/cobro.go:576` (efectivo, mixto, fiado parcial, manuales, celular, cierre con tramos ya cobrados) y `cobro_parcial.go:396` `confirmarIntegrado` (QR, Point, poller, transferencia; Point y QR integrado sin prueba propia). Sin enganche, a propósito: venta sin sistema y devolución de seña o envase sin ticket. `AnularTx` en `devolucion.go:364`, sin savepoint (decisión 80).
- `DevueltoSinRecargos` saca el recargo prorrateado antes de restar números (sin prueba propia: pedirla en la revisión). `DevueltoPorItem` en el repositorio; `ConSorteos` recibe el logger.
- Impresora apagada: queda «Sin imprimir», la caja no avisa, reintenta sin tope (2 s duplicando hasta 10 min, también tras reiniciar); al prenderla sale una vez en hasta 10 min. No sale si ya hay ganador, no quedan números o hay una reimpresión más nueva. Una escritura a medias se reintenta y puede repetir papel.
- `sorteo_outbox` 9/9, `sorteo_test` 13/13, `sorteo_ganador` 5/5, `sorteo_venta` 7/10: las 3 rojas son datos de las pruebas (devolución sin `tramos` en venta fiado + efectivo; cuenta sin `POST /api/cuits`; nombre de celular repetido). `TestCategoria_TicketEnormeEsRapido` dio 101 ms contra 100 bajo carga (frágil, conocida).

### Ronda de arreglos de la revisión
- Detalle en `04-revision.md`. Servidor: `ofertas/servicio/sorteo_cupones.go` (+ `YaImpreso`, `TieneCuponTx`), `ofertas/adaptadores/{usuarios/adaptador.go,http/sorteos.go}`, `pos/dominio/base_sorteo.go`, `pos/servicio/sorteos.go`, trigger en la 0151, `hardware/hardware.go` (registro del manejador legible por el generador de documentación). Pantalla: `components/sorteos/`, `lib/sorteosVista.ts` (`sumarPagina`).
- Contrato final: reimprimir puede dar `409 pin_requerido` también antes del ganador y al Cajero si el cupón ya salió; todo `403 pin_incorrecto` del sorteo trae `intentos_restantes`. La anulación de números no mira la llave `sorteos` (un número entregado se anula igual).

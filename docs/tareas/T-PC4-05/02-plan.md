# Plan — T-PC4-05 (modo backend)

## Archivos
- `pos/dominio/informe_control.go`: `FilaAuditoriaControl`, `EventoControl`, `ResumenUsuarioControl`, `InformeControl`, `ArmarInformeControl(filas)` (interpreta el detalle por acción, totales y resumen por usuario).
- `pos/servicio/servicio.go`: método `EventosControl` en el puerto del repositorio; `pos/servicio/informe_control.go`: `InformeControl(ctx, desde, hasta)` (mismo rango de días que `InformeVentas`; solo lectura).
- `pos/adaptadores/sqlite/informe_control.go`: consulta sobre `log_auditoria` con `LEFT JOIN usuario` (usuario y autorizante), acciones `CAJON_ABIERTO`, `DEVOLUCION_REGISTRADA`, `DESCUENTO_MANUAL`, `[desde, hasta)`, orden `fecha_hora, id`.
- `pos/adaptadores/http`: `GET /api/informes/control?desde&hasta` y `GET /api/informes/control.csv?desde&hasta`.
- Sin migración, sin outbox, sin ADR.

## Contrato de la API
`GET /api/informes/control?desde=AAAA-MM-DD&hasta=AAAA-MM-DD` → 200
```
{cajones, anulaciones, descuentos,
 anulado_centavos, descontado_centavos,
 usuarios:[{usuario, cajones, anulaciones, descuentos, anulado_centavos, descontado_centavos}],
 eventos:[{id, fecha_hora (ISO, -03:00), tipo: CAJON_SIN_VENTA|ANULACION|DESCUENTO,
           usuario, autorizante, motivo, detalle, venta_id|null, monto_centavos}]}
```
Signos: `monto_centavos` y `descontado_centavos` siempre ≥ 0 (descuento y anulación en positivo); el cajón va con `monto_centavos` 0.
400 `datos_invalidos`: período faltante, inválido, invertido o > 366 días.
`GET /api/informes/control.csv` → `;`, BOM, CRLF, columnas `Fecha;Tipo;Usuario;Autorizante;Motivo;Detalle;Venta;Importe`, celdas con `csvseguro.Celda`.

## Pruebas (primero)
- Dominio (tabla): conteos y montos, resumen por usuario, motivo vacío en cajón, descuento en positivo, detalle roto no rompe. RF-76.
- Servicio (SQLite, entorno de cobro): 3 `G` + 2 devoluciones (+1 descuento) → eventos con usuario, autorizante, motivo; filtro por días locales; sin turno; período inválido. HU-19 `@PC-4`.
- HTTP: JSON, CSV (BOM, `;`), 400.

## Pantalla diferida
Informe de control en la sección Informes: `docs/tareas/FRONTEND-PENDIENTE.md`.

## Plan de pantalla (modo frontend, 2026-12-17)
Diseño aprobado por el Dueño (2026-12-15, `diseno.md`). Se compara contra los dibujos Almacén del mismo nombre: `../pos-rediseno/almacen/project/{Control,ControlPorUsuario,ControlVacio,ControlError,ControlCsv}.dc.html` (`make lienzo LIENZO=../pos-rediseno/almacen PANTALLAS="Control ControlPorUsuario ControlVacio ControlError ControlCsv"`), 1366×768.

**Archivos**
- `frontend/src/lib/informesApi.ts` (+ test): `control(periodo)` → `InformeControl` en camelCase (`cajones`, `anulaciones`, `descuentos`, `anuladoCentavos`, `descontadoCentavos`, `usuarios[]`, `eventos[]` con `fechaHora`, `tipo`, `usuario`, `autorizante`, `motivo`, `detalle`, `ventaId`, `montoCentavos`) y `urlCsvControl(periodo)` → `/api/informes/control.csv?desde&hasta`. Sin zona.
- `frontend/src/components/ModalInformeControl.svelte` (+ `ModalInformeControl.test.ts`): `MarcoModal` 960×680 (`h-[42.5em] max-w-[60em]`, el mismo que el informe de ventas), `Segmentado` «Eventos | Por usuario» (←/→ cambian), `PildorasPeriodo` (sin cambios, arranca en Hoy), tres tarjetas (`Cajón sin venta` solo cantidad; `Anulaciones` y `Descuentos` con cantidad 28/800 e importe 18/700 a la derecha; neutras), recuadro con cabecera fija y cuerpo desplazable: Eventos = Fecha (`dd/mm HH:MM` de `fecha_hora`, hora de Buenos Aires tal como viene) · Tipo (600) · Usuario · Autorizó · Motivo · Importe (700, derecha); vacíos y cajón → «—»; orden invertido (más nuevo arriba). Por usuario = Usuario (700) · Cajón sin venta · Anulaciones · Anulado · Descuentos · Descontado, sin total. Pie: solo «Descargar CSV» (enlace con `download`), pasa a «✓ Descargado» ~2 s, sin texto ni aviso que empuje la tabla. Vacío: cabecera + «Sin eventos en el período.», tarjetas en 0, CSV apagado. Error (cualquiera, también sin conexión y el 403 `sin_permiso` del Cajero): panel en lugar de la tabla con «No se pudo cargar el informe.» y «Reintentar», tarjetas «—», CSV apagado, sin sonido (decisión 8; el sonido de error queda solo para el lector, RN-15). Vitest cubre el 403. Cargando: tarjetas «—», CSV apagado. Sin imprimir ni PIN. Sin zona (archivo nuevo fuera de `components/caja/`).
- **Zona `caja`** (la tiene T-PC4-02): `CajaPC.svelte` — opción «Informe de control» en el grupo «Caja y cierres» después de «Informe de ventas», sin tecla, deshabilitada igual que el informe de ventas. Solo Dueño: la ruta ya es solo Dueño en `shared/permisos/rutas.go`; la caja hoy no conoce el rol del operador, así que ocultar la opción al Cajero queda para la pantalla de T-PC4-02 (se suma «Informe de control» a su nota «ocultar a los Cajeros los menús vedados» en `FRONTEND-PENDIENTE.md`); mientras, el 403 cae en el panel de error (Dueño delegado); `modales` abre/cierra el modal (modo MODAL `ignorar`, como el de ventas; el lector se ignora con sonido de error, RN-15).
- `frontend/e2e/informe-control.spec.ts` (zona caja, va con la tanda 2): escenario `@PC-4` HU-19 «Informe de aperturas de cajón y anulaciones»: con datos sembrados por API (3 `G` sin venta y 2 devoluciones en la semana) abrir desde el menú, «Esta semana», ver cada evento con fecha, usuario, autorizante y motivo; «Por usuario»; descargar el CSV (evento `download`, nombre del backend) y ver «✓ Descargado»; vacío con «Hoy» sin eventos; error provocado con `page.route` sobre `/api/informes/control` (500) y después «Reintentar» sin la intercepción vuelve a cargar; capturas 1366×768 de los 5 estados para comparar.

**Tandas**
1. (sin zona) cliente API + componente + Vitest. `make test-frontend`.
2. (zona `caja`) menú, modal en la caja, e2e y capturas; comparación lado a lado con un comparador `fable`.
3. F5: `make test`, `make lint`, `make test-e2e` completos.

Teclas: ninguna (no cambia `atajos.json` ni la ayuda `H`). Backend: sin cambios.

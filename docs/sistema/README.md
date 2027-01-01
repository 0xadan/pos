# Cómo está hecho el POS

Puerta de entrada para quien va a agregar, cambiar o corregir algo sin conocer el proyecto.
Leelo antes de tocar código. De acá se pasa a un módulo o flujo y a una receta, nada más.
No sirve para saber qué tiene que hacer el sistema: eso está en `docs/analisis-funcional.md`.

## Qué es

Un punto de venta para un almacén, con verdulería y fiambrería. Un solo programa en Go sirve la
API, el WebSocket (avisos al instante hacia la pantalla) y la interfaz en Svelte ya compilada.
Los datos están en una base SQLite en la misma PC. Se cobra y se vende aunque no haya internet;
facturar en ARCA y cobrar con Mercado Pago necesitan conexión.

## Cómo se levanta

1. `make frontend-deps`, una sola vez.
2. `make dev` y abrir `http://127.0.0.1:5173/`. Los sistemas externos y la impresora son
   falsos, y los datos van en `.dev-data/`.
3. `make dev-pin` carga el PIN del Dueño en esos datos de desarrollo.
4. `make dev-celular` suma la app del celular en `http://127.0.0.1:5174/` (entrada de celulares en `127.0.0.1:7071`).

Los demás comandos están en `CLAUDE.md`.

## Si querés cambiar X, leé Y

| Quiero cambiar | Documento | Código | Reglas (`.claude/rules/`) |
| :--- | :--- | :--- | :--- |
| El ticket, la venta, una devolución | [pos](modulos/pos.md); flujos [venta en efectivo](flujos/venta-efectivo.md), [cobro mixto](flujos/cobro-mixto.md) y [devolución](flujos/devolucion.md) | `backend/internal/pos/` | `cobros.md`, `dinero.md` |
| Un medio de cobro, QR, Point, transferencia | [pagos](modulos/pagos.md); flujos [QR](flujos/cobro-qr.md), [Point](flujos/cobro-point.md), [transferencia](flujos/cobro-transferencia.md) y [tarjeta a mano](flujos/cobro-tarjeta-manual.md) | `backend/internal/pagos/`, `pos/servicio/cobro*.go` | `cobros.md` |
| Fiado, clientes, turnos, Cierre Z, avisos de Hoy | [contabilidad](modulos/contabilidad.md); flujos [fiado](flujos/fiado.md), [cobro de cuenta](flujos/cobro-de-cuenta.md), [el mismo con Mercado Pago](flujos/cobro-de-cuenta-integrado.md) y [Cierre Z](flujos/cierre-z.md) | `backend/internal/contabilidad/` | `cobros.md` |
| Facturas y notas de crédito | [fiscal](modulos/fiscal.md); flujos [factura](flujos/factura.md), [nota de crédito](flujos/nota-de-credito.md) y [cobros recibidos](flujos/cobros-recibidos.md) | `backend/internal/fiscal/` | `arca.md` |
| Productos, precios, stock, compras | [catalogo](modulos/catalogo.md); flujo [cambio de precio](flujos/cambio-de-precio.md) | `backend/internal/catalogo/` | `dinero.md` |
| Ofertas, combos y el apagado de una oferta bajo el costo | [ofertas](modulos/ofertas.md); flujo [ofertas](flujos/ofertas.md) | `backend/internal/ofertas/` | `dinero.md` |
| La oferta por categoría: quién participa, cuándo sale, «Sumarlo» | [ofertas por categoría](modulos/ofertas-categoria.md) | `backend/internal/ofertas/servicio/participantes.go`, `backend/internal/pos/dominio/ofertas_categoria.go` | `dinero.md` |
| La oferta por monto: qué renglón recibe el descuento, el aviso «Le faltan…», la devolución recalculada | [ofertas por monto](modulos/ofertas-monto.md) | `backend/internal/pos/dominio/ofertas_monto.go`, `devolucion_monto.go`, `backend/internal/ofertas/servicio/monto.go` | `dinero.md`, `cobros.md` |
| El sorteo con cupones: cuántos números da una compra, la anulación al devolver, el cupón impreso, el ganador y el retiro | [ofertas: sorteo](modulos/ofertas-sorteos.md); flujo [sorteo con cupones](flujos/sorteo.md) | `backend/internal/ofertas/servicio/sorteo_*.go`, `backend/internal/hardware/servicio/cupon_sorteo.go`, `backend/internal/pos/servicio/sorteos.go` | `cobros.md`, `impresion.md`, `seguridad.md` |
| Tickets impresos, cajón | [hardware](modulos/hardware.md) | `backend/internal/hardware/` | `impresion.md` |
| Etiquetas, carteles, balanza | Flujo [etiquetas y carteles](flujos/etiquetas-y-carteles.md); [etiquetas y balanza](modulos/catalogo-etiquetas-y-balanza.md) y [carteles](modulos/ofertas-carteles.md) | `backend/internal/catalogo/`, `backend/internal/ofertas/` | `impresion.md` |
| Lectura de boletas y listas, asistente | [compras_ia](modulos/compras_ia.md); flujo [compra con boleta](flujos/compra-con-boleta.md) | `backend/internal/compras_ia/` | `consultas-externas.md` |
| PIN, permisos, sesión, auditoría | [shared: seguridad](modulos/shared-seguridad.md); flujo [permisos y PIN](flujos/permisos-y-pin.md) | `backend/internal/shared/` | `seguridad.md` |
| Celulares: vincular, operar, dar de baja, la app instalable | flujo [vincular un celular](flujos/vincular-celular.md); [la app del celular](frontend/celular.md); su [cámara](frontend/celular-camara.md), sus [compras](frontend/celular-compras.md) y el [tablero del Dueño](frontend/celular-tablero.md) | `backend/cmd/server/celulares.go`, `backend/internal/shared/sesion/`, `frontend/src/celular/` | `seguridad.md`, `consultas-externas.md`, `instalacion.md` |
| Vender, cobrar o cancelar desde un celular; precio y alta desde el celular | flujo [venta desde el celular](flujos/venta-desde-celular.md) | `backend/internal/pos/servicio/venta_celular.go`, `cancelar_celular.go`, `backend/internal/catalogo/servicio/celular.go` | `cobros.md`, `impresion.md`, `seguridad.md` |
| Lo común: dinero, base, configuración, PDF | [shared](modulos/shared.md) | `backend/internal/shared/` | `dinero.md`, `base-de-datos.md` |
| Copias, restauración, actualización | [backups](modulos/backups.md); flujos [copia y restauración](flujos/backup-y-restauracion.md) y [actualización](flujos/actualizacion.md) | `backend/internal/backups/`, `scripts/` | `instalacion.md` |
| Una pantalla, un atajo, el lector | [frontend.md](frontend.md); el lector y las teclas, [teclado y lector](frontend/teclado-y-lector.md) | `frontend/src/` | `pantalla.md` |
| La base de datos | [datos.md](datos.md) | `backend/migrations/` | `base-de-datos.md` |
| El arranque, los workers, cómo se conecta todo | [arquitectura.md](arquitectura.md) | `backend/cmd/server/main.go` | `base-de-datos.md` |
| Un paso a paso para un cambio común | [Recetas](recetas.md) | | |

## Dónde está cada tipo de información

- **Qué tiene que hacer:** `docs/analisis-funcional.md`, buscando el `RF-XX` o `RN-XX` con grep.
- **Por qué se decidió así:** `docs/decisiones/`.
- **Qué no se puede romper:** `CLAUDE.md` (una línea cada regla) y `.claude/rules/` (el detalle).
  Cada regla se carga sola en Claude Code al leer o editar un archivo de su tema; con otra
  herramienta hay que leerla a mano.
- **Cómo se escribe el código acá:** `.agents/skills/`.
- **Cómo se ve:** el lienzo «POS desde cero», `docs/diseno/desde-cero/`.
- **Listas completas, un dato por línea:** `docs/sistema/generado/`. Se consultan con grep, no se leen
  enteras. Por ejemplo, `grep '/api/clientes' docs/sistema/generado/rutas.md`.
  - [rutas.md](generado/rutas.md): cada ruta con su permiso y quién la atiende.
  - [tablas.md](generado/tablas.md): cada tabla con su módulo dueño, si se puede borrar, y sus triggers.
  - [columnas.md](generado/columnas.md): cada columna con su tipo y a qué tabla apunta.
  - [eventos.md](generado/eventos.md): eventos del outbox y avisos por WebSocket.
  - [configuracion.md](generado/configuracion.md): variables `POS_*` y archivos de `config/`.

## Cómo se mantiene

- El documento se corrige en el mismo commit que el cambio, también al eliminar algo.
- Cada dato vive en un solo lugar; en los demás va un enlace.
- Se cita archivo y función, nunca número de línea.
- `generado/` no se edita. Si cambió una ruta, una tabla, una columna, un evento o la configuración, se regenera con
  `python3 scripts/documentacion/generar.py`. Con `--check` no escribe: avisa si una lista quedó vieja,
  si un documento nombra una ruta que no existe o si se pasó de tamaño. No controla nombres sin carpeta
  ni funciones. Corre dentro de `make lint`.
- Tamaño máximo: este archivo, 100 líneas; los demás, 200.
- Lo raro o dudoso que aparece al documentar va a `HALLAZGOS.md`, no se arregla de paso.

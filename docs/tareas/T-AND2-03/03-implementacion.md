# Implementación — T-AND2-03

## Tanda 1: backend (hecha)
- Migración `0142_compra_encargada.sql`; `catalogo/dominio/encargo.go`, `catalogo/servicio/encargo.go` y sus adaptadores. «Queda poco», motivo por renglón y reposición desde la última compra. Permiso `compras` en Usuarios.
- Rutas: las del Dueño en la PC y en el celular (`rutasEncargo`); las de quien compra, solo en la entrada del celular (`rutasBorradores`).
- Pruebas: `cmd/server/celulares_encargo_test.go`, `catalogo/dominio/encargo_test.go`, `catalogo/servicio/encargo_test.go`, `migrations/compra_encargada_test.go`, `catalogo/adaptadores/fotos/boletas_test.go`.
- Error encontrado por las pruebas y corregido: las rutas del Dueño no estaban en la PC. Otro: sin permiso, una foto inválida daba 400 en vez de 403.
- 2026-12-30: `make test` y `make lint` en verde. Sin revisores todavía (F4 va al final, sobre toda la tarea).

## Láminas dibujadas, sin aprobar
- `docs/diseno/android/04m-pantallas.html` (17) y `docs/diseno/desde-cero/propuestas-2026-12-30-compra-encargada/` (7).
- Al aprobarlas, corregir dos notas: «Terminé la compra» se puede tocar sin foto, y el permiso se puede apagar con una compra en curso (ver DELEGADO).

## Para las tandas de pantalla
- Hoy la pantalla muestra cualquier marca como «Se acabó»: hay que mirar `anotado.nivel` en Reposición (PC) y en el celular.
- `puedeSubir` (`frontend/src/celular/lib/anotaciones.ts`) decide por rol; las respuestas de compra las sube solo la misma persona.
- «Vi una oferta» y «Avisarle» arman el texto de WhatsApp con `wa.me` sin número. «Lo llevé» sin precio usa el último costo.
- Vectores comunes: `testdata/compras/encargo.json` (falta la prueba de Vitest).

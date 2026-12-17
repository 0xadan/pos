# T-PC4-02 — Implementación

Tres tandas (commits 82a153f, 23dd7ce, 452a5f3) más la ronda 1 de F4.

## Desvíos del plan
- `CambiarPINDueno` usa `SiemprePIN`: la prueba de tanda 3 mostró que un Dueño verificado en el dispositivo podía cambiar su propio PIN sin escribirlo.
- Tres pruebas viejas se ajustaron porque cambiaron contratos (`servicio_test` x2, `esquema_test`).
- Pruebas de tanda 3 en `cmd/server/operador_modulos_test.go` (además de `operador_test.go` previsto).

## Ronda 1 de revisión (F4)
Ver `04-revision.md`.

## Modo frontend, tanda 1 (Operador y U)
- Pruebas viejas ajustadas porque U deja de ser «no disponible»: `teclado/caja.test.ts` (lista exacta de implementadas y dos listas de `no_disponible`, sale `u`) y `lib/modalesCaja.test.ts` (dos `as Bandera` por el tipo).
- `EstadoModalesCaja` deja `operador` como opcional: las pruebas de referencia de T-DIS-01 (2^21 combinaciones) arman el estado con las 21 banderas históricas.
- El paso del PIN de «Cambiar operador» reemplaza a la lista (un solo diálogo a la vez, como pide la spec), con `VentanaPin` generalizada: `titulo`, `etiquetaCampo`, `secundario` («Elegir otro»), `bloqueadoHasta` y `formatoAlmacen` («✕ PIN incorrecto.», aviso ámbar y botón «Bloqueado hasta HH:MM»). Las ventanas del Dueño siguen como estaban hasta la tanda 2.
- ↑ ↓ y Enter eligen en la lista (no estaba en el plan).
- Token nuevo `--color-marca-claro` (#cfe0d8, rol del operador en la cabecera).

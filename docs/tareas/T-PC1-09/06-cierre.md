# Cierre — T-PC1-09 Turno de caja: apertura

## Qué se hizo
- **CHANGELOG.md:** entrada de T-PC1-09 en «Sin publicar» → «Agregado», en rioplatense y para el Dueño.
- **ADR 0011** (`docs/decisiones/0011-turno-caja-mas-usados.md`, aceptada 2026-12-02) y su fila en `docs/decisiones/README.md`. Cubre: tabla `caja_turno_mas_usado` (snapshot solo agregado), `WITHOUT ROWID`, `created_at` = `apertura`, columnas de cierre nulas mientras está `ABIERTO`, el `RAISE` «caja_turno: ya hay un turno ABIERTO» y su traducción a `ErrTurnoAbierto`, `db.Base.EnLectura`, el puerto `VentasRecientes` con su contrato (una fila por línea, `[desde, hasta)`) y `SinVentas`, las tres rutas `/api/caja/turno*`, la acción `TURNO_ABIERTO` y el orden de `AbrirTurno`.
- **Propuesta 0003** (`docs/propuestas/0003-apertura-y-mas-usados.md`): fila «Apertura de caja (`F`)» en RN-21 (sin PIN, auditada) y precisiones de RF-63 (ranking por tickets distintos, elegibles de opción C, ventana móvil de 168 h, lista fija al abrir). Estado: aprobada en su redacción el 2026-12-02, **pendiente de aplicar** al documento maestro en un commit aparte con `POS_DOC_APROBADO=1`. El documento maestro no se tocó.
- **README de propuestas** (`docs/propuestas/README.md`): sin cambios. No tiene índice de propuestas (0001 y 0002 tampoco figuran), así que no hay fila que agregar.
- **CLAUDE.md:** sin cambios. El ADR 0011 no cambia el stack, las reglas de dinero, fechas, idempotencia ni secretos, así que no hace falta regenerar adaptadores.
- **Documento maestro, plan (`docs/PLAN_IMPLEMENTACION.md`) y `05-verificacion.md`:** sin cambios de esta fase. La tarea no se tildó en el plan.

## Qué quedó fuera
- Movimientos, arqueo, Cierre X/Z, `F6`, RN-22 y tickets en espera → T-PC1-18.
- Ventas reales, consulta de Más usados con filtros, `ExigirTurnoAbierto` en endpoints de venta → T-PC1-10.
- `config/atajos.json`, modos de teclado, ayuda `H` y detección del lector → T-PC1-11. Panel de Más usados y pesables → T-PC1-12.
- Aplicar la propuesta 0003 al documento maestro → commit aparte, cuando el Dueño lo pida.

## Entrada de CHANGELOG
```markdown
- T-PC1-09: ya podés abrir la caja con el fondo fijo. Sin turno abierto, la pantalla dice «Sin turno abierto» y tiene el botón «Abrir turno (F)». Tocás `F` (o el botón) y aparece un recuadro para el fondo fijo, vacío y con el cursor puesto. Escribís el importe sin punto de miles (por ejemplo `20000`; abajo ves la vista previa `$20.000`) y `Enter` abre la caja. `Esc` o `Alt+V` lo cierran sin abrir nada; mientras se guarda, no se cierran. Si escribís `20.000` te avisa «Ingresá un importe válido» y no abre nada. El fondo va de $0 a $100.000.000. La apertura no pide PIN, pero queda anotada en la auditoría. Abierta la caja, la pantalla muestra el fondo, la fecha y hora de Buenos Aires y quién la abrió («Dueño»); sigue así aunque recargues. Si intentás abrirla de nuevo, te avisa «La caja ya está abierta.». Si no se puede saber si está abierta (por ejemplo, se cortó la conexión), te lo dice con «No se pudo saber si la caja está abierta.» y un botón para reintentar. Si todavía no cargaste el PIN del Dueño, te avisa «Primero configurá el PIN del Dueño.». Al abrir también queda fijada la lista de «Más usados» (de momento, genéricos 01 a 06 y pesables por PLU): se calcula con los últimos 7 días y no cambia hasta la próxima apertura. Todavía no se ve en pantalla (llega con el panel de la caja) y todavía no se pueden registrar ventas ni cerrar la caja: eso viene en las próximas tareas.
```

## Mensaje de commit propuesto
```text
T-PC1-09: apertura de caja con fondo fijo y Más usados
```
(54 caracteres. El ejemplo `T-PC1-05: catálogo y proveedores por API` de la plantilla del rol es de otra tarea y no se usó.)

Archivos del commit: los de T-PC1-09 (migración `0005`, `contabilidad/`, `cmd/server/`, `frontend/` de la caja, `testdata/dinero/parseo.json`, `docs/tareas/T-PC1-09/`, ADR 0011, propuesta 0003, README de decisiones, CHANGELOG). **No** incluir `backend/server` ni `testdata/starpos/VENTAS_*.csv`.

## Notas para tareas siguientes
- **T-PC1-11 (modos de teclado y lector):** el modal de fondo fijo tiene que ignorar la lectura del lector con sonido de error (RN-15, modo Modal). Hoy un EAN-8 de 8 dígitos entra como importe válido en el campo «Fondo fijo» (hallazgo de revisión ronda 1). Además, `frontend/src/teclado/caja.ts` tiene `F`, `Esc` y `Alt+V` escritos a mano: al pasar a `config/atajos.json` tienen que salir de ahí y la ayuda `H` tiene que mostrarlos igual que la sección 5.
- **T-PC1-18 (movimientos y cierres):** el cierre pasa `caja_turno` de `ABIERTO` a `CERRADO` escribiendo las cuatro columnas de cierre (`cierre`, `esperado_efectivo_centavos`, `contado_efectivo_centavos`, `diferencia_centavos`); la migración ya lo exige con `CHECK` y un `CERRADO` no cambia más. Para lecturas compuestas de la caja (arqueo, cierre) usar `db.Base.EnLectura` (ADR 0011). El dato de partida del efectivo esperado es `fondo_fijo_centavos` (RN-22).
- **T-PC1-10:** ya anotado en el plan (conectar `VentasRecientes` real y `ExigirTurnoAbierto`). Sin cambios.

## Pasos [Persona]
El plan no marca pasos [Persona] para T-PC1-09. Quedan estas verificaciones pedidas por la revisión y la Parada 2:
1. Probar el criterio *Acepta* a mano con la carpeta nueva (`make dev-pin DEV_DATA=$HOME/pos-prueba-t09`, luego `make dev DEV_DATA=$HOME/pos-prueba-t09`). Los pasos están en `05-verificacion.md`.
2. Mostrar y aprobar los textos no previstos: «No se pudo saber si la caja está abierta.» con «Reintentar (Enter)», «Confirmar (Enter)», «Cancelar (Esc)» y «Cerrar (Esc)», y el formato de fecha y hora `dd/mm/aaaa hh:mm` de Buenos Aires.
3. Probar en la PC del local (Tauri / WebKitGTK) que el campo del fondo fijo no pierde el foco al tocar. La prueba automática corre en Chromium (observación de revisor-caja).

## Aprobación
- Dueño aprobó: sí, 2026-12-02 (incluye los textos nuevos y el formato de hora) · Commit: «T-PC1-09: apertura de caja con fondo fijo y Más usados»

## Observaciones para el orquestador
- `05-verificacion.md`, paso 5: corregido por el orquestador.
- En `05-verificacion.md`, los ítems de Documentación de CHANGELOG, ADR 0011 y propuesta 0003 ya están cubiertos por esta fase; el tildado queda a cargo del verificador o del orquestador.
- `docs/PLAN_IMPLEMENTACION.md` ya aparecía modificado en `git status` antes de esta fase. No se tocó.

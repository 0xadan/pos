# Estado — I4 de RENDIMIENTO-PC-6 (arranque con muchos Z sin backup)

Fase actual: cerrada — Dueño delegado APROBADO (flujo corregir) · rama `corregir/pc-6-2` · carril c1 · motor claude

## Qué era
`backups/adaptadores/sqlite.UltimoZSinBackup` (lo llama `AnotarZSinBackup` en el arranque, sin plazo) tenía la subconsulta de `log_auditoria` (`RESTAURAR_BACKUP` posterior al cierre) en la lista de columnas. SQLite la evaluaba para **cada** turno cerrado sin fila en `backup` antes de ordenar y quedarse con el último: con muchos turnos sin fila (base importada o restaurada) el arranque tardaba ~10 ms por turno con 50.000 filas de auditoría.

## Prueba (roja primero)
`backend/internal/backups/servicio/arranque_rendimiento_test.go` → `TestAnotarZSinBackup_MuchosTurnosSinFila_I4`: 1.000 turnos cerrados sin fila y 50.000 filas de auditoría posteriores a todos los cierres (sin `RESTAURAR_BACKUP`; así ni un índice por fecha salva la consulta vieja). Tope: 3 s. Con el código de main: **10,97 s** (rojo; con 2.000/100.000: 46,6 s). Con el arreglo: verde (1,5 s la prueba entera, casi todo armado de datos). Además comprueba que solo el último turno queda `FALLIDO`/`fallo_crear`.

## Arreglo (1 archivo, sin migración)
`repositorio.go`: CTE `ultimo` con el último turno `CERRADO` (`ORDER BY cierre DESC, id DESC LIMIT 1`) y recién sobre ese turno las dos subconsultas (fila en `backup` por `turno_id`, que es `UNIQUE`, y `RESTAURAR_BACKUP` con `fecha_hora >= cierre`). Misma semántica: los 12 casos de `TestAnotarZSinBackup` siguen verdes.

## Verificación
- `make test` ✅ (6 min 0 s; Go 105 paquetes ok, 0 FAIL; Vitest 122 archivos / 3669; kit e instalación ok).
- `make lint` ✅ (go vet, staticcheck, eslint; svelte-check 924 archivos, 0/0).
- La prueba nueva, tras bajar el tope a 1 s: la llamada tarda 32 ms (antes 10,97 s).

## Revisión
`04-revision.md`: alcance y datos, 0 bloqueantes / 0 importantes; el MENOR del margen del tope, aplicado.

## Dueño delegado
APROBADO: reprodujo el rojo en una copia con el repositorio de main (10,86 s contra 1 s) y el verde (32 ms; 12 casos de `TestAnotarZSinBackup`). Queda como menor sin prueba propia el empate de `cierre` (el orden del SQL no cambió).

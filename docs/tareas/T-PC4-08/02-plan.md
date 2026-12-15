# Plan — T-PC4-08 (modo backend)

## Archivos
- `backend/migrations/0037_nota_turno.sql` (reservada): tabla `nota_turno` STRICT, índice parcial de pendientes, triggers sin DELETE, sin reemplazo y sin cambios salvo pasar de pendiente a hecha una vez.
- `contabilidad/dominio/nota_turno.go`, `adaptadores/sqlite/notas_turno.go`, `servicio/notas_turno.go`, `adaptadores/http/notas_turno.go` (+ rutas, y `notas_pendientes` en la apertura).
- `shared/permisos/rutas.go`: las tres rutas son permitidas al Cajero.
- Sin outbox, sin dinero, sin ADR. El operador sale de `operador.ID` (Dueño si no hay).

## Contrato de la API
- `GET /api/notas-turno?estado=pendientes|hechas|todas` (por defecto `pendientes`) → 200 `{notas:[{id, texto, creada_por, creada_en, hecha, hecha_por|null, hecha_en|null}]}`. Pendientes de la más vieja a la más nueva; hechas y todas, de la más nueva a la más vieja. 400 `datos_invalidos` si el filtro no existe.
- `POST /api/notas-turno {texto}` → 201 con la nota. Se recorta el texto; 400 `datos_invalidos` si queda vacío («Escribí la nota.») o pasa de 200 caracteres.
- `POST /api/notas-turno/{id}/hecha` → 200 con la nota (usuario y hora del operador). 404 `no_existe`; 409 `nota_ya_hecha`.
- `POST /api/caja/turno/apertura` suma `notas_pendientes` (misma forma, lista vacía si no hay). `GET /api/caja/turno` no cambia.
- Fechas UTC `2006-01-02T15:04:05.000Z`. Funciona sin internet.

## Pruebas (RF-91, CP-72)
Servicio (SQLite): atribución al operador, límites 200/vacío, pendiente → hecha con usuario y hora, orden, una sola marca, solo agregado en la base. HTTP: flujo CP-72 completo, errores y sesión. Migraciones: la tabla en el esquema STRICT.

## Pantalla diferida
Aviso al abrir el turno y lista de notas: `docs/tareas/FRONTEND-PENDIENTE.md`.

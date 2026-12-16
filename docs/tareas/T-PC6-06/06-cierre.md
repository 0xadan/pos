# Cierre — T-PC6-06

## Qué se hizo
- Tablero de auditoría por API (RF-46, RN-21): `GET /api/auditoria` lista el registro de acciones sensibles de un período (hora argentina, hasta 366 días), con filtros por acción y usuario, paginado por `id` descendente (`limite`, `antes_de` / `siguiente_antes_de`).
- `GET /api/auditoria/filtros` devuelve el catálogo de acciones (orden alfabético) y los usuarios, incluidos los dados de baja.
- Solo el Dueño (en `permisos.Vedadas` y chequeo de rol en el manejador). Solo lectura: no escribe, no emite eventos y no audita la consulta.
- Detalle redactado al salir (`registro.RedactarJSON`); no sale ningún `pin_hash` ni `token_hash`.
- Sin migración, sin ADR, sin estados ni outbox. Sin atajos ni ayuda `H` (modo backend).
- Pruebas: tabla de validación, integración con SQLite temporal, manejador con `httptest` y el servidor completo (`auditoria_tablero_test.go`, HU-15). `make test` y `make lint` en verde (414df62).
- Revisión (F4, `04-revision.md`): sin bloqueantes ni importantes de código. Los menores quedaron aceptados o resueltos en la documentación.

## Archivos
- `backend/internal/shared/auditoria/consulta.go` (nuevo): filtros, validación, `Consultar` y `Filtros`.
- `backend/internal/shared/auditoria/consulta_sqlite.go` (nuevo): los dos `SELECT` de solo lectura.
- `backend/internal/shared/auditoria/http.go` (nuevo): `Rutas` con `GET /api/auditoria` y `GET /api/auditoria/filtros`.
- `backend/internal/shared/auditoria/consulta_test.go` y `http_test.go` (nuevos).
- `backend/cmd/server/auditoria_tablero_test.go` (nuevo): prueba HU-15 con el servidor completo.
- `backend/internal/shared/permisos/rutas.go` (modif.): las 2 rutas en `Vedadas`.
- `backend/cmd/server/main.go` (modif.): registro de `auditoria.Rutas`.
- `CHANGELOG.md` (modif.): entrada en «Sin publicar».
- `docs/tareas/FRONTEND-PENDIENTE.md` (modif.): entrada de la pantalla diferida.

## Entrada de CHANGELOG
```markdown
- T-PC6-06: **tablero de auditoría por API** (solo por dentro; la pantalla llega después, así que por ahora se consulta con la API).
  - Podés pedir el registro de las acciones sensibles de un período (hasta un año, con fecha de hoy en hora argentina), del más nuevo al más viejo y de a páginas.
  - Filtros por fecha, por acción y por usuario. El filtro de usuario incluye también a los que ya dimos de baja.
  - Cada entrada muestra quién la hizo, quién la autorizó con PIN, desde qué dispositivo y el detalle de lo que pasó, con los datos secretos ocultos.
  - Solo lo puede consultar el Dueño. Es de solo lectura: no cambia nada y la consulta no queda registrada.
  - Se prueba con pruebas automáticas dentro de `make test`, sin internet.
```

## Qué quedó fuera
- La pantalla «Auditoría» en el panel del Dueño: diferida (modo backend), queda en `docs/tareas/FRONTEND-PENDIENTE.md` → T-PC6-06 y se hace con el orden diseño → aprobación → frontend.
- La prueba en pantalla (Playwright, HU-15 mitad auditoría): va con la pantalla.
- Índice nuevo sobre `log_auditoria`: no se agregó (decisión del plan). Lo revisa `revisor-rendimiento` en el cierre de PC-6; si lo pide, va en otra tarea con migración reservada.
- Filtros más allá de acción y usuario: fuera de alcance.

## Mensaje de commit propuesto
```text
T-PC6-06: tablero de auditoría (API, cerrada salvo [Frontend])

Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
```

## Pasos [Persona]
- (ninguno)

## Aprobación
- Dueño aprobó: pendiente · Commit: pendiente

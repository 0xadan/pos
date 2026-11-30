# Análisis — T-PC1-03 Base de datos, outbox y auditoría

(Resumen del informe de analista-requisitos e investigador-apis, 2026-11-29.)

## En alcance
- 10.1 y RNF-14: SQLite con `journal_mode=WAL`, `foreign_keys=ON`, `synchronous=FULL`, `busy_timeout`; una conexión de escritura y un pool de lectura; `backend/migrations/`; outbox y auditoría en `shared/`.
- RNF-08: outbox transaccional genérico, al menos una vez, manejadores idempotentes (`VentaConfirmada` es de T-PC1-16).
- RNF-15: fechas en UTC.
- RN-21 y RF-46 (parte PC-1): solo la tabla y el servicio `LOG_AUDITORIA` de solo agregado; sin acciones concretas ni PIN.
- 7.2: `OUTBOX` (id, evento, payload_json, estado PENDIENTE/EN_PROCESO/PROCESADO/ERROR, intentos, proximo_intento, ultimo_error, procesado_en), `LOG_AUDITORIA` (id, usuario_id, autorizado_por, dispositivo_id, accion, entidad, entidad_id, detalle_json, fecha_hora), `DISPOSITIVO` (id, nombre, tipo CAJA/VISOR/PWA, token_hash, ultimo_uso, activo, created_at, updated_at, deleted_at). Registros: llevan `created_at` y nunca se borran.
- CU-02 pasos 1 y 6 (restricción del worker genérico): el manejador puede escribir en la misma transacción y dejar el evento sin terminar sin que sea error.
- CLAUDE.md: runner propio de migraciones embebidas, solo hacia adelante.

## Escenarios y CP
No hay Gherkin `@PC-1` ni CP propios. Pruebas: atomicidad evento+dato; al menos una vez tras reinicio; efecto una sola vez; espera creciente con reloj inyectado; auditoría inmutable (API y SQL); PRAGMAs en cada conexión; migraciones en orden, una sola vez, con rollback si fallan.

## Reglas que aplican
Outbox al menos una vez e idempotente; nunca sistemas externos dentro de la transacción; solo agregado; modernc sin CGO; ids enteros; UTC; sin secretos en logs, `ultimo_error` ni `detalle_json`; rutas configurables; pruebas con archivo temporal; offline.

## Fuera de alcance
USUARIO con Dueño y PIN (T-PC1-04); acciones de RN-21 (cada tarea; recorrido en T-PC1-19); VentaConfirmada (T-PC1-16); impresión (T-PC1-17); sesión por dispositivo y WebSocket (T-PC1-08); backup y vuelta atrás (T-PC1-25/26); tablero (T-PC6-06); avisos RF-75 (PC-4); manejador fiscal (PC-3); rutas HTTP de auditoría.

## Huecos
Bloqueantes (resueltos: 1 crear esquema ahora; 2 versión aprobada):
1. FK de `LOG_AUDITORIA` a `USUARIO`, que es de T-PC1-04. Recom.: crear solo el esquema de `USUARIO` ahora.
2. Versión de `modernc.org/sqlite`. Verificado: v1.63.0 (SQLite 3.54.1, pide Go 1.26) + `modernc.org/libc` v1.80.1 fija.
4. `ERROR` en `OUTBOX`. RESUELTO por el Dueño: definitivo al llegar al tope (10 por defecto, configurable por tipo; facturación sin tope), reintento a mano.

Con criterio recomendado (se ven en la parada del plan):
3. Inmutabilidad: API + triggers UPDATE/DELETE en `log_auditoria` y DELETE en `outbox`.
5. Espera 2 s, se duplica, tope 10 min; constantes, reloj inyectado.
6. `outbox` lleva `created_at`.
7. Al arrancar, `EN_PROCESO` vuelve a `PENDIENTE`.
8. Base en `<POS_DIR_DATOS>/pos.db`, 0600.
9. `ultimo_error` y `detalle_json` redactan claves sensibles como el filtro de `slog`.
10. `accion`: constantes validadas.
11. La migración inserta el dispositivo `CAJA` "Caja PC".
12. Control de migraciones con número y hash; no arranca si una aplicada cambió o hay desconocidas.
13. Sin rutas HTTP nuevas; la deuda Host/Origin (ADR 0003) pasa a T-PC1-04.
14. Fechas como TEXT RFC 3339 UTC con milisegundos.
15. Pool de lectura 4; `busy_timeout` 5000 ms.

## Notas técnicas (investigador-apis)
- `recursive_triggers=ON` en el escritor: sin eso `INSERT OR REPLACE` saltea el trigger de DELETE.
- DSN separados: escritor y lector (`mode=ro` solo funciona con prefijo `file:`; escapar la ruta; el lector no fija `journal_mode`).
- PRAGMAs en el DSN, no con `Exec`. `_txlock=immediate` en el escritor. Abrir primero el escritor y migrar.
- Actualizar la skill `sqlite-migraciones` con estas tres diferencias.

## Riesgos
`embed` obliga a que `backend/migrations/` sea paquete Go; la garantía de una sola vez exige que efecto local y `PROCESADO` vayan en la misma transacción; sin `sleep` en pruebas; sumar revisor-pagos.

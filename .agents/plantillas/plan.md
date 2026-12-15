# Plan — <ID> <título>

Estado: **borrador** | aprobado (<fecha>)

## Resumen (lo que ve el Dueño)
<3–6 líneas: qué va a poder hacer y cómo se prueba>

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/internal/<mod>/dominio/…go` | nuevo | … |

## Diseño
- Módulos: …
- Puertos y adaptadores (real / falso): …
- Datos: migración `NNNN_….sql` — tablas/columnas (7.2) …
- Estados (7.4): transiciones que implementa …
- Outbox: eventos y manejadores idempotentes …
- Frontend: vistas, componentes, teclas … (en modo backend: «diferido», ver «Pantalla diferida»)

## Contrato de la API
<Obligatorio si la tarea agrega o cambia rutas. En modo backend es lo que recibe quien diseña y programa la pantalla.>
| Ruta | Pide | Devuelve | Errores (código y mensaje al usuario) | PIN / permiso |
| :--- | :--- | :--- | :--- | :--- |
| `POST /api/…` | `{ "monto_centavos": 0 }` | `{ … }` | `409 …` | … |
- Eventos de WebSocket: …

## Pantalla diferida (solo en modo backend)
- Pantalla o sección, teclas, y escenarios y CP que quedan para probar en pantalla (van a `docs/tareas/FRONTEND-PENDIENTE.md` en F7).

## Plan de pruebas
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `Test…` | tabla / integración / golden / Vitest / Playwright | RF-xx, CP-xx, @PC-1 HU-xx "…" | … |

## Verificación
- Comandos: `make test`, `make lint`, `make test-e2e` (si aplica).
- Criterio manual para el Dueño: <pasos>.
- [Persona]: <si aplica>.

## Decisiones
- ADR necesarios: …
- Propuestas al documento maestro: …
- Dependencias nuevas: ninguna / <cuál y por qué>.

## Revisores previstos
revisor-alcance, verificador, …

## Fuera de alcance
- …

## Riesgos
- …

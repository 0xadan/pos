# Plan — T-AND1-03 Asistente desde el celular

Estado: aprobado (delegado, 2026-12-30)

## Archivos
| Archivo | Para qué |
| :--- | :--- |
| `backend/internal/shared/permisos/celular.go` | Abre 6 rutas con `SoloDueno` |
| `backend/cmd/server/testdata/rutas-sin-celular.txt` | Las saca de la lista cerrada |
| `backend/internal/compras_ia/adaptadores/falso/conversador.go` | El modelo falso entiende «hoy» |
| `frontend/src/celular/lib/asistenteCelular.ts` | Plazos, textos y tablas para el ancho del celular |
| `frontend/src/celular/vistas/Asistente.svelte` y `componentes/` | La pantalla |
| `frontend/src/lib/asistenteVista.ts` | El texto de «sin conexión» se puede cambiar |
| `AppCelular`, `Inicio`, `Mas`, `accesoCelular` | La entrada, solo del Dueño |

## Contrato de la API
Sin cambios. Se abren al celular, con la llave del Dueño: `GET /api/asistente/estado`, `POST /api/asistente/mensajes`,
`POST /api/asistente/cancelar`, `GET /api/asistente/conversaciones`, `GET /api/asistente/conversaciones/{id}` y
`GET /api/ia/estado` (lecturas de boleta que quedan). Siguen cerradas `borradores/oferta` y `publicacion/texto-ia`.

## Plan de pruebas
| Prueba | Tipo | Cubre |
| :--- | :--- | :--- |
| `TestCelular_HU23_VendidoHoyPorMedio` | integración | HU-23 @AND-1, RF-82 |
| `TestCelular_AsistenteSoloDueno` | integración | CP-56, RN-24: Cajero, Encargado y llave vencida |
| `TestCelular_Listado…` (mapa entero) | tabla | rutas abiertas |
| `asistenteCelular.test.ts`, `asistente.test.ts` | Vitest | datos usados, plazos, textos, quién lo ve |
| `celular-asistente.spec.ts` | Playwright | HU-23 @AND-1, borrador, historial, sin conexión |

## Decisiones
Sin migración, sin dependencias, sin ADR ni propuesta. Revisores: alcance, seguridad, caja y disenador.

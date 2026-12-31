# Plan — T-AND3-03

## Tanda 1 · Backend (solo lectura, sin migración)
| Archivo | Cambio |
| :--- | :--- |
| `contabilidad/dominio/tablero.go` | `Tablero`: hoy y ayer a esta hora por medio, turno, último cierre, topes |
| `contabilidad/adaptadores/sqlite/tablero.go` | `VentasEntre(desde, hasta)`: la misma cuenta que el Cierre X, por hora |
| `contabilidad/servicio/tablero.go` | Arma todo en una lectura; una fuente de topes que falla no lo frena |
| `contabilidad/adaptadores/http/tablero.go` | `GET /api/celular/tablero` |
| `shared/permisos/celular.go`, `rutas.go` | Tablero y ganancia del día, solo el Dueño |
| `catalogo/adaptadores/http/productos.go` | `revisar=por_vencer` también para el Cajero desde el celular |

## Tanda 2 · Celular
| Archivo | Cambio |
| :--- | :--- |
| `celular/lib/tableroCelular.ts` | Lee el tablero y arma los textos y «Para resolver» |
| `celular/stores/tablero.svelte.ts` | Lo último visto, en memoria y por persona |
| `celular/componentes/InicioDueno.svelte` | «Vendido hoy» y «Para resolver» |
| `celular/vistas/ElDia.svelte` (`#/inicio/hoy`) | El día por medio |
| `celular/vistas/PorVencer.svelte` (`#/productos/vencen`) | Lo que vence en 7 días |
| `Inicio`, `PantallaInicio`, `Mas`, `AppCelular`, `accesoCelular` | Lo conectan; en la vista simple se entra por «Más» |

## Pruebas
| Prueba | ID | Tipo |
| :--- | :--- | :--- |
| El día suma igual que el Cierre X, con pago mixto, fiado, devolución y cobro de deuda; ayer corta a la misma hora | RF-79 | Go, servicio |
| Desde el celular: igual al X; Cajero y Encargado, 403; `por_vencer` sin costos para el Cajero | RF-79, CP-105 | Go, HTTP completo |
| Textos, «Para resolver», comparación y turno distinto del día | RF-79 | Vitest |
| Vender en la PC → Inicio del Dueño → el día = Cierre X; Cajero sin plata y con lo que vence | RF-79, CP-105 | Playwright |

## Revisores
alcance, dinero y datos, seguridad, caja y disenador.

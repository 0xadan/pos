# Plan — T-AND3-04

## Tanda 1 · Backend
| Archivo | Cambio |
| :--- | :--- |
| `migrations/0143_control_gondola.sql` | Tabla de solo agregado: producto, coincide, precio comparado, quién y cuándo |
| `catalogo/dominio/anotacion.go`, `control_gondola.go` | Tipo `CONTROL`; producto para controlar |
| `catalogo/servicio/anotaciones.go`, `control_gondola.go` | El efecto dentro de la transacción de la clave; la lista, lo más viejo primero |
| `catalogo/adaptadores/sqlite/control_gondola.go`, `http/control_gondola.go`, `http/anotaciones.go` | `GET /api/celular/control-gondola?rubro_id=` y los campos `coincide` y `precio_centavos` |
| `shared/permisos/celular.go`, `encargado.go` | La ruta, para los tres roles |

## Tanda 2 · Celular
| Archivo | Cambio |
| :--- | :--- |
| `celular/lib/controlGondola.ts` | Contestar: anota y, si está mal, imprime o pide la etiqueta; textos |
| `celular/stores/recorrida.svelte.ts` | La cuenta |
| `celular/componentes/HojaControl.svelte` | La pregunta, en la cámara y en la lista |
| `celular/vistas/Escaner.svelte` | Modo Control |
| `celular/vistas/ControlGondola.svelte` (`#/imprimir/control`) | Lo que hace más tiempo no se mira |
| `Etiquetas`, `EtiquetasSimple`, `AppCelular`, `fichaCelular`, `anotaciones.ts` | Lo conectan |

## Pruebas
| Prueba | ID | Tipo |
| :--- | :--- | :--- |
| Se guarda una vez, con la hora y el precio; clave repetida con otra respuesta, rechazada | RF-96, RN-29, CP-114 | Go, servicio |
| Orden: nunca mirado, después lo más viejo; sin bajas ni precio libre; por rubro | RF-96 | Go, servicio |
| Solo agregado y límites | RF-96 | Go, migración |
| Los tres roles; no desde la PC; sin costos para el Cajero | RF-96, CP-105 | Go, HTTP completo |
| Contestar con y sin conexión, sin repetir; la cuenta | RF-96 | Vitest |
| Leer → «No, imprimir» → sale la etiqueta y queda la hora; «Sí»; sin conexión | RF-96 | Playwright |

## Fuera de alcance
Informe de controles en la PC, conteo de stock (RF-97), vencimientos y carteles de oferta.

## Revisores
alcance, datos, seguridad, caja, pruebas y disenador.

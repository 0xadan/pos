# Plan — T-AND3-01

## Tanda 1 · Backend
| Archivo | Cambio |
| :--- | :--- |
| `catalogo/dominio/anotacion.go` | Tipo `FOTO` |
| `catalogo/servicio/anotaciones.go` | La parte de clave, autor y hora sale a una función que usan el lote y la foto |
| `catalogo/servicio/fotos_celular.go` | `GuardarFotoCelular`: la foto y su clave en la misma transacción |
| `catalogo/servicio/fotos.go` | `fijarFoto` admite qué más hacer en su transacción |
| `catalogo/adaptadores/http/fotos.go` | `POST /api/celular/productos/{id}/foto?clave=&hora=&usuario=`, con la foto cruda |
| `shared/permisos` | Esa ruta, `quitar-fondo` y `volver`: solo el Dueño. `GET …/foto`: con alguien adentro |

Sin migración: `anotacion_celular.tipo` no tiene lista cerrada.

## Tanda 2 · Celular
| Archivo | Cambio |
| :--- | :--- |
| `celular/lib/fotoRapida.ts` | Recorte cuadrado, textos y pasos, sin pantalla |
| `celular/lib/anotaciones.ts`, `stores/anotaciones.svelte.ts`, `stores/celular.svelte.ts` | Tipo `FOTO`, por su ruta |
| `celular/componentes/FotoRapida.svelte` | Encuadrar, ver, quitar fondo, antes y después |
| `celular/vistas/Escaner.svelte`, `AppCelular.svelte` | Modo «Foto»; contador de la tanda |
| `celular/vistas/Ficha.svelte` | La foto y, para el Dueño, «Quitar fondo» |

## Cómo se guarda
Toda foto pasa por la cola, también con conexión: así dos fotos del mismo producto suben en orden y una respuesta perdida
no la guarda dos veces. Con conexión se espera la respuesta antes de decir «Foto guardada». Si no llega, dice que quedó anotada.

## Pruebas
| Prueba | ID | Tipo |
| :--- | :--- | :--- |
| La foto queda en el producto y se lee desde la PC; repetida, no pisa una más nueva | RF-56, CP-114 | Go, HTTP completo |
| Misma clave con otra foto, producto de baja, archivo que no es foto: rechazo sin gastar la clave | CP-115 | Go |
| Cajero y Encargado: 403 | RF-56 | Go |
| Recorte cuadrado con el video más ancho o más alto que la pantalla | RF-56 | Vitest |
| La cola manda la foto a su ruta, en orden, y solo con el Dueño | RN-29 | Vitest |
| Escanear → foto → quitar fondo → volver a la original; se ve en la PC | *Acepta* | Playwright |
| Sin conexión: queda anotada y sube sola | RN-29 | Playwright |

## Documento maestro
Propuesta 0183: sumar `FOTO` a los tipos de `ANOTACION_CELULAR` (7.2).

## Revisores
alcance, datos, seguridad, caja y disenador.

# Plan — T-AND3-02

## Tanda 1 · Backend
| Archivo | Cambio |
| :--- | :--- |
| `shared/permisos/celular.go` | Abre al Dueño `POST /api/ofertas/publicacion`, `POST …/texto-ia` y `POST /api/ofertas/{id}/publicada` |
| `ofertas/servicio/pieza.go`, `adaptadores/http/pieza.go` | La pieza trae `comercio` y `direccion` (el celular no lee la configuración) |

Sin migración, sin librerías y sin cambios al documento maestro.

## Tanda 2 · Celular
| Archivo | Cambio |
| :--- | :--- |
| `lib/publicar/piezaFotos.ts` | Dibujo con foto, puro: una oferta o hasta 6, 1350 o 1920 de alto, dos tonos |
| `celular/lib/publicarCelular.ts` | Los 4 diseños, qué foto falta, compartir, guardar, lo escrito |
| `celular/vistas/Publicar.svelte` | La pantalla |
| `celular/vistas/Carteles.svelte`, `CartelesSimple.svelte` | «Publicar» junto a «Imprimir» |
| `celular/vistas/Escaner.svelte` | `#/escanear/foto/{id}`: encuadra ese producto y vuelve |

## Cómo se comparte
La imagen se arma apenas se elige el diseño: el navegador solo abre el menú si se lo piden en el mismo toque. Las fotos se
bajan con la llave del Dueño y se dibujan como `data:`, porque una imagen común no puede llevar la llave.

## Pruebas
| Prueba | ID | Tipo |
| :--- | :--- | :--- |
| Pieza, texto con IA y «publicada» desde el celular; Cajero y Encargado, 403 | RF-57 | Go, HTTP completo |
| El dibujo entra en la imagen, respeta las zonas del Estado y lleva foto, precio y vigencia | RF-57, RF-73 | Vitest |
| Compartir: listo, cancelado, no se puede; qué foto falta | CP-27, CU-04 | Vitest |
| Elegir → Publicar → IA → Compartir con imagen y texto → queda publicada en la PC | HU-11 `@AND-3`, CP-27 | Playwright |
| Sin foto → tomarla → vuelve a la pieza con lo escrito; sin Compartir → guardar y copiar | CU-04 | Playwright |

## Revisores
alcance, seguridad, caja y disenador.

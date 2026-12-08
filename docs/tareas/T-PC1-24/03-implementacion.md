# Implementación — T-PC1-24

## Tanda 1: pruebas en rojo (qa-pruebas)
| Archivo (`backend/internal/`) | Cubre | Falla por |
| :--- | :--- | :--- |
| `shared/archivo/atomico_test.go` | RNF-05 | paquete sin código (`EscribirAtomico`) |
| `shared/flags/edicion_test.go` | RNF-10, RF-47 | faltan `Decodificar`, `Serializar`, `Catalogo`, `Vigente` |
| `shared/atajos/edicion_test.go` | RF-27, CP-46 | faltan `Validar`, `Serializar` |
| `shared/usuarios/cambio_pin_test.go` | RF-26, RN-21, RNF-04 | falta `CambiarPINDueno` |
| `shared/configuracion/servicio_test.go` | RN-21, RNF-10, CP-46 | paquete sin código |
| `hardware/servicio/caliente_test.go` | RF-39, RF-15 | faltan decodificar/serializar y `Fijar*` |
| `pos/servicio/fijar_impresion_test.go` | RF-05, RF-47, HU-04 | falta `FijarImpresion` |
| `catalogo/servicio/genericos_pin_test.go` | RF-59, RN-17, RN-20, RN-21 | falta `catalogo/adaptadores/usuarios` y `Genericos` |

El contrato de cada paquete está en el encabezado de su `*_test.go`. Compilan contra stubs temporales (fuera del repo).
Sin prueba: restaurar el archivo si falla el commit (no hay forma de provocarlo sin una costura).

## Tanda 1: implementación (dev-backend)
Las 8 pruebas nuevas en verde; `make lint` limpio. `make test`: falla solo `flags.TestFeaturesRepo` (previa a la tarea: espera redondeo 0 y `config/features.json` tiene 5000).

Desvíos y notas:
- Archivos fuera del plan: `flags/catalogo.go`, `configuracion/secciones.go`; `hardware/hardware.go` (reenvía `Fijar*`), `pos/servicio/cobro.go`, `catalogo/dominio/errores.go` (errores de PIN).
- Exportados de más: `archivo.Preparar` (temporal fuera de la tx, rename adentro) y `atajos.Decodificar`.
- Etapas del catálogo sin RF claro: `listas_precios_enabled` y `reparto_enabled` = PC-6; `balanza_serie_enabled` = PC-4.
- El rango 1–500 del umbral se exige solo si el valor cambia.
- Tanda 2: `features.json` tiene que existir en la carpeta vigente (la sección flags no tiene `PorDefecto`); inyectar secciones comercio e impresora; mapear `pin_incorrecto`/`pin_formato` en el HTTP del catálogo.
- Restaurar el archivo si falla el commit: implementado, sin prueba.

## Tanda 2: pruebas en rojo (qa-pruebas)
| Archivo (`backend/`) | Cubre | Falla por |
| :--- | :--- | :--- |
| `internal/shared/configuracion/http_test.go` | RN-21, RNF-04, RF-26, RF-47, CP-46 | falta `configuracion.Rutas` |
| `internal/catalogo/adaptadores/http/genericos_test.go` | RF-59, RN-17, RN-20, RN-21 | falta `RutasGenericos` |
| `cmd/server/configuracion_test.go` | RNF-10, RF-47, HU-04, CP-46, RN-15 | 404 en `/api/configuracion` |

- Con stubs vacíos (copia fuera del repo) las de API también compilan y fallan por 404.
- `flags.TestFeaturesRepo` actualizado a redondeo 5000 (commit e808216): en verde.
- Pendiente e2e: `productos-etiquetas.spec.ts` (aumento +10%) supone redondeo 0; con 5000, $1.375 pasa a $1.400. Resolver en la copia de config de `servidor.sh` o en la spec.

## Tanda 2: implementación (dev-backend)
API de configuración y genéricos, armado en `cmd/server` y copia de `config/` en dev y e2e. `make lint` limpio.
`make test`: fallan 3 pruebas de `configuracion/http_test.go` por un falso positivo (con otro `pinMalo` el paquete pasa):
`000000` aparece dentro de `arca_tope_consumidor_final_centavos: 1000000000` en el GET. Propuesta para qa-pruebas:
`servicio_test.go:57`, `pinMalo = "908172"`. No se tocó la prueba.

Desvíos y notas:
- `flags.Rutas` recibe `*flags.Vigente`; `estadoDe` del catálogo suma `pin_formato` 400 y `pin_incorrecto` 403.
- Los genéricos no mandan aviso WS.
- `.dev-data/config` no se actualiza solo si `config/` suma claves.

## Tanda 3: pruebas (qa-pruebas) e implementación (dev-frontend)
`capturaTecla.test.ts`, `configuracionApi.test.ts`, `e2e/configuracion.spec.ts` (textos y roles en su encabezado).
Vista `#/configuracion` en `views/Configuracion.svelte` y `components/configuracion/`; CajaPC relee features con `configuracion_cambiada`.

Desvíos y notas:
- Archivos fuera del plan: `configuracion/{comun.ts,Resultado.svelte}`, `stores/conexion.svelte.ts` (contador de avisos).
- «Sin cambios» se decide en la pantalla (sin pedido ni PIN); el backend lo valida igual.
- CajaPC ahora relee features en cada reconexión, no solo si no habían cargado.
- Flags no editables: valor crudo (JSON) y deshabilitado.
- El cambio de PIN no usa el modal: pide el actual en su formulario.

## Revisión ronda 1, backend (hallazgos 2-5, 9-12)
- Umbral: 20-100 solo al guardar un valor distinto (`shared/configuracion`); arranque y `GET /api/caja/teclado` siguen en 1-500.
- Se cambiaron los límites en `TestGuardar_Invalidos_RNF10` (1/500 a 20/100) por decisión del Dueño.
- Pendiente de frontend: `Flags.svelte` todavía dice "de 1 a 500".

# Medidas — FIX-20261230-pruebas-rapidas

PC de desarrollo: 12 hilos, 14 GB. Go con `-count=1` y temporales en memoria.

## Antes y después

| Suite | Antes | Después |
| :--- | :--- | :--- |
| Go completa (`go test ./...`) | 14 min 20 s | 2 min 8 s |
| `make test` entero | unos 17 min (suma: Go 14:20, instalación 136 s, Vitest 19 s, resto 8 s) | 210 s |
| e2e completa, solo Playwright | 1.256 s (partes de 13,3, 20,9 y 17,1 min) | 877 y 876 s en dos corridas (partes de 14,2, 13,1, 14,6 y 13,8 min) |

Las pruebas son las mismas: Go tenía 11.886 (contando subpruebas) y suma 4 de la ayuda nueva; la e2e, 1.154 antes y después.
Las dos corridas de la tabla de e2e salieron en verde. La de partida corrió mientras se compilaba código, así que puede estar algo inflada.

| Paquete (s) | Antes | Corrida intermedia: base copiada, sin repartir `cmd/server` |
| :--- | ---: | ---: |
| `pos/servicio` | 689 | 77 |
| `cmd/server` | 647 | 276 |
| `catalogo/servicio` | 504 | 46 |
| `fiscal/servicio` | 497 | 73 |
| `contabilidad/servicio` | 412 | 32 |
| `pagos/servicio` | 368 | 34 |
| `migrations` | 308 | 203; solo y con la copia, 30 |

## Qué dijo el perfil

Aplicar las migraciones se llevaba el 90 % del tiempo en `contabilidad/servicio`, el 88 % en `pos/servicio` y el 51 % en
`cmd/server`.

| Cambio | Efecto medido | Queda |
| :--- | :--- | :--- |
| Migrar una vez por paquete y copiar la base (`dbtest.Abrir`, `envMigrada`) | 14:20 → 4:46 | Sí |
| Lo mismo en `migrations` | 203 s → 53 s dentro de la suite | Sí |
| `cmd/server` en 4 procesos (con lo anterior) | 4:46 → 2:08 | Sí |
| `cmd/server` en 6 procesos | 2:19, no mejora | No |
| e2e por duración y en 4 partes | 1.256 → 877 s | Sí |
| `instalacion_test.sh` a la vez que Go | `make test`: 297 → 210 s | Sí |

## Lo que no se tocó

- **Argon2:** casi todos los módulos ya usaban parámetros livianos. En `cmd/server` es el 20 % de la CPU, pero ahí el servidor
  arranca con los parámetros reales y cambiarlos pedía tocar código de producción.
- **`time.Sleep`:** hay unos 15 en pruebas de Go, casi todos de milisegundos o en tiempo simulado. No pesan.
- **`t.Parallel`:** no se agregó. `cmd/server` usa umask, variables de entorno y registro global; en procesos aparte no hay cruces.
- **Esperas de la e2e:** 38 pruebas de más de 10 s suman 1.026 s. Las más largas esperan un vencimiento de 60 s. Acortarlas
  pide un gancho nuevo en el código de producción.

## Sin medir

- **CI:** las 3 partes por duración darían unos 970, 1.030 y 1.030 s según las medidas de esta PC. No corrió: no hubo push. Tampoco
  se midió `make test` con los 4 procesos de `cmd/server` en esa máquina; si molesta, `GO_PARTES=1`.

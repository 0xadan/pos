# Plan — T-PC6-10 Repetición de una jornada real

Estado: **aprobado** (Dueño delegado, 2026-12-15)

## Resumen (lo que ve el Dueño)
Reproduce automáticamente contra el servidor HTTP real (`cmd/server`) una jornada completa exportada de StarPOS (`;`, Windows-1252, cabecera/detalle/pie): importa catálogo, abre turno, carga ventas (incluyendo líneas repetidas y genéricos), cobra cada medio (efectivo, MP manual y Vale Ofertas) y ejecuta Cierre X, arqueo F2 y Cierre Z verificando totales por venta, por medio y efectivo esperado `RN-22` al centavo. No agrega funciones productivas, migraciones, rutas ni pantallas.

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/cmd/server/jornada_starpos_parser_test.go` | nuevo | Descubrimiento de CSV (`POS_STARPOS_VENTAS_DIR` o `testdata/starpos/`), parseo con `ParsearCSVStarPOS` + `shared/dinero` en `int64` sin `float`, validación cruzada cabecera/detalle/pie |
| `backend/cmd/server/jornada_starpos_test.go` | nuevo | Prueba punta a punta contra `run(...)` (SQLite temporal, adaptadores falsos): subtest sintético (siempre) y subtest real de 59 ventas (`t.Skip` si faltan `VENTAS_*.csv`) |
| `testdata/starpos/sintetico/{articulos,cabecera,detalle,detalle_cabecera,pie}.csv` | nuevo | Fixture sintético versionado (`;`, Windows-1252, nombres/precios inventados; no coincide con `VENTAS_*.csv` del `.gitignore`) |

## Diseño
- **Módulos:** ninguno productivo modificado; solo pruebas de integración en `cmd/server` ejercitando `catalogo`, `pos`, `pagos`, `fiscal` (`POS_ARCA=falso`) y `contabilidad` por API HTTP real (`run(...)`, SQLite temporal, `POS_IMPRESORA=falso`, `POS_MP=falso`, `POS_EAN=falso`, `POS_DRIVE=falso`).
- **Puertos y adaptadores / Datos / Estados / Outbox:** sin cambios ni migraciones nuevas; reutiliza adaptadores falsos existentes y verifica al final del turno que el outbox drene a `PROCESADO` con `0` filas en `ERROR` y auditoría `RN-21` (`TURNO_ABIERTO`, `COBRO_DIGITAL_MANUAL`, `CIERRE_X`, `CIERRE_Z`).
- **Frontend:** no aplica (no crea ni cambia interfaz).
- **Parseo exacto (`RNF-12`):** reutiliza `catalogo/dominio.ParsearCSVStarPOS` (`;` y Windows-1252) y `shared/dinero.ParsearCentavos` a `int64` centavos; cantidades a `dinero.Milesimas` enteras sin `float`. Precio unitario exacto `total_centavos / cant` (falla explícita si hay resto `!= 0` o ajustes negativos no soportados).
- **Resolución de huecos (opción conservadora, a aprobar por Dueño delegado):**
  1. *«Vale Ofertas»:* en el maestro §7.2 y `0007_clientes_cc_pagos.sql`, `PAGO.medio` no tiene `OTRO` (solo 5 medios) y T-PC6-10 no agrega funciones. Se mapea en el test a `FIADO` sobre cliente `"Vale Ofertas"` (`POST /api/clientes`, `limite_centavos: 0` = sin tope ni PIN). Preserva efectivo `RN-22`, evita facturación digital `RN-04` y discrimina su total al centavo bajo `"FIADO"` en Cierre Z `ventas_por_medio`.
  2. *«MERCADO PAGO» (`tipo_pago=Tarjeta` en StarPOS):* se mapea a `QR` manual (`medio: "QR"`) en `CuentaCobro` `"MANUAL"` (`admite_qr: true`). Evita exigir `marca/cuotas/lote/cupón` y `LotesTarjeta` de `TARJETA` manual, deja los 3 medios separados en `ventas_por_medio` (`EFECTIVO`, `QR`, `FIADO`) y en `ventas_por_cuenta`, y completa el circuito fiscal fake (`POS_ARCA=falso`) dando de alta CUIT `"20123456786"` + `punto_venta: 1` + par efímero `certprueba`.
  3. *Catálogo y genéricos:* importa `ARTICULOS1.csv` (real) o `sintetico/articulos.csv` vía `POST /api/catalogo/importar/starpos`; resuelve equivalencias de `config/importador_starpos.json` (`Ver*`→`04`, `HU*`→`05`, `000000002`→`02`, `01`–`06` de `0002_catalogo.sql`, alta de `07`–`09` si hiciera falta) vía `/api/caja/ticket/escanear` (`origen: "teclado"`, `multiplicador: cant_uni`, `importe_centavos: total / cant_uni`); actualiza precios desactualizados (`PUT /api/productos/{id}`) o da de alta faltantes (`POST /api/productos` + `/codigos` si pasa `ValidarCodigoBarra`). Ítems con código válido van por `/escanear`; los renumerados/alfanuméricos van por `POST /api/caja/ticket/productos` (`producto_id`), manteniendo `agrupar_escaneos: true` (`RF-60`).
  4. *Ubicación de `VENTAS_*.csv`:* busca primero `POS_STARPOS_VENTAS_DIR` (si está seteada y faltan/fallan → `t.Fatalf`) y si no `<raiz>/testdata/starpos/` (si faltan → `t.Skip` claro; el subtest sintético corre siempre). Selecciona `VENTAS_DETALLE_*.csv` excluyendo prefijo `VENTAS_DETALLE_CABECERA_` para no confundirlo con `VENTAS_DETALLE_CABECERA_*.csv`.
- **Carriles (§11):** sin reservas (sin migración, ADR ni propuesta) y sin zonas calientes tocadas.

## Contrato de la API
No aplica: T-PC6-10 no crea ni modifica endpoints HTTP ni eventos WebSocket; ejercita exclusivamente rutas existentes.

## Pantalla diferida (solo en modo backend)
Ninguna (solo pruebas backend y datos de prueba; sin entrada en `docs/tareas/FRONTEND-PENDIENTE.md`).

## Plan de pruebas

### Tandas y casos
| Prueba | Tanda | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- | :--- |
| `TestDescubrirExportesStarPOS` | 1 | tabla Go | doc 1.6 | `backend/cmd/server/jornada_starpos_parser_test.go` |
| `TestParsearJornadaStarPOS` | 1 | tabla Go + fixture | doc 1.6, RNF-12, RF-49, RF-59 | `backend/cmd/server/jornada_starpos_parser_test.go` |
| `TestJornadaStarPOS/sintetico` | 2 | proceso HTTP (`run`) | doc 1.6, RN-22, RF-20, RF-60, RF-49, RF-59, RF-77, RN-21 | `backend/cmd/server/jornada_starpos_test.go` |
| `TestJornadaStarPOS/real_59_ventas` | 2 | proceso HTTP (`t.Skip`) | doc 1.6, RN-22, RF-20, RF-60, RF-49, RF-59, RF-77, RN-21 | `backend/cmd/server/jornada_starpos_test.go` |

Fixture Tanda 1: `testdata/starpos/sintetico/{articulos,cabecera,detalle,detalle_cabecera,pie}.csv` (`;`, Windows-1252, acentos/ñ, datos inventados).

### Casos borde críticos
- Descubrimiento: excluir `VENTAS_DETALLE_CABECERA_` al buscar `VENTAS_DETALLE_*.csv`; `POS_STARPOS_VENTAS_DIR` inexistente o incompleto falla el test, mientras `testdata/starpos/` sin `VENTAS_*.csv` hace `t.Skip` con aviso claro.
- Parseo `RNF-12`: Windows-1252 con acentos/ñ sin `float`; rechazo explícito ante resto no divisible (`total % cant_uni != 0`), ajuste negativo o cabecera distinta de suma de detalle y pie.
- Carga y cobro: `RF-60` (líneas repetidas en una venta), genéricos `01`–`09` + equivalencias `config/importador_starpos.json` (`Ver*`→`04`, `HU*`→`05`) con `cant_uni > 1`, medios `EFECTIVO`, `MERCADO PAGO`→`QR` manual y `VALE OFERTAS`→`FIADO`.
- Cierre Z (`RN-22`, `RN-21`): fondo fijo > 0 (`$20.000`), arqueo ciego (`POST /api/caja/turno/cierre-z/previa` → `POST /api/caja/turno/cierre-z`), total por venta y por medio/cuenta al centavo, outbox drenado a `PROCESADO` con `0` errores y auditoría `RN-21`.

### Comandos de verificación
- Tandas 1 y 2 en CI/worktree: `cd backend && go test ./cmd/server -run 'Test(DescubrirExportesStarPOS|ParsearJornadaStarPOS|JornadaStarPOS)'`
- Jornada real local: `cd backend && POS_STARPOS_VENTAS_DIR=/home/arod/Projects/pos/testdata/starpos go test ./cmd/server -run TestJornadaStarPOS`
- Suite completa y lint: `make test` y `make lint`

## Decisiones
- Riesgo: **normal** (`.agents/ORQUESTADOR.md` §6: no toca código productivo de dinero, pagos, fiscal, estados, outbox, migraciones, cripto ni secretos).
- ADR necesarios: ninguno. Propuestas al maestro: ninguna. Dependencias nuevas: ninguna.

## Revisores previstos
revisor-alcance, revisor-dinero, verificador.

## Fuera de alcance
- Modificar código productivo (`PAGO.medio`, migraciones, endpoints, `shared/dinero`) o `frontend/`.
- Versionar `testdata/starpos/VENTAS_*.csv` o copiar filas/nombres reales a fixtures o logs.

## Riesgos
- Si un corte futuro de `VENTAS_DETALLE` trae ajustes negativos o importes no divisibles por `cant_uni`, el parser falla explícitamente en vez de redondear centavos.
- El `t.Skip` sin `VENTAS_*.csv` locales exige correr `POS_STARPOS_VENTAS_DIR=... go test` durante F5 en la PC de desarrollo donde existen los exportes.

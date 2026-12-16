# Análisis — T-PC6-10 Repetición de una jornada real

## Tarea (del plan)
> Reproduce contra el POS las 59 ventas de los exportes de StarPOS (`testdata/starpos/VENTAS_*.csv`; cabecera, detalle, detalle_cabecera y pie; doc 1.6): abre turno, carga líneas y medio (digitales en Manual, «Vale Ofertas» como «Otro»), hace arqueo y Cierre Z. No agrega funciones al sistema: solo pruebas y datos de prueba. *Acepta:* total de cada venta y por medio coinciden al centavo; efectivo esperado coincide con RN-22; corre en `make test` en desarrollo; donde faltan los `VENTAS_*.csv` (CI/worktree), se saltea con aviso claro y corre versión reducida con ventas inventadas del mismo formato.

Marcas: ninguna.

## Modo backend
- **Backend:** parser de exportes StarPOS (solo test), fixture sintético versionado y prueba de jornada completa contra servicios/API Go dentro de `make test`.
- **Pantalla diferida:** ninguna (no agrega funciones ni pantallas; no lleva entrada en `FRONTEND-PENDIENTE.md`).

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| doc 1.6 | Perfil real StarPOS: 59 ventas, genéricos, líneas repetidas, CSV `;` cp1252 | Reproducción en prueba y fixture sintético |
| RN-22 | Efectivo esperado en arqueo y discriminación por medio/cuenta | Verificación exacta al centavo en Cierre Z |
| RF-20 | Apertura de turno, arqueo ciego y Cierre Z | Flujo de turno de la jornada de prueba |
| RF-01 / RF-60 | Carga por código y agrupación de líneas iguales en un ticket | Reproducción de líneas repetidas (23 casos) |
| RF-49 / RF-59 | Genéricos `01`–`09`, `Ver1356` → `04` y códigos con letras | Mapeo de líneas genéricas y catálogo StarPOS |
| RF-06 / RF-77 / RF-53 | Medios efectivo y digitales en modo Manual | Cobro por medio de las ventas del día |
| RNF-12 / RN-21 | Importes en `int64` centavos; auditoría de apertura, manual y cierre | Parseo sin floats y aserciones del cierre |

### Escenarios de la etapa en curso
- Sin escenarios `@PC-6` ni `CP-XX` propios (tarea de regresión de jornada en reemplazo parcial del piloto); verifica en conjunto `RN-22`, `RF-20`, `RF-60`, `RF-77` y `doc 1.6`.

### Casos de prueba del criterio *Acepta*
- **Jornada real (local con `VENTAS_*.csv`):** 59 ventas cargadas; total por venta y total por medio al centavo; efectivo esperado `RN-22` en Cierre Z.
- **Jornada reducida (siempre en `make test` / CI):** CSV sintético versionado (`;`, Windows-1252) con efectivo, MP manual, «Vale Ofertas», genéricos (`01`–`03`, `Ver1356`→`04`) y líneas repetidas; sin `VENTAS_*.csv`, el caso real hace `t.Skip` con aviso claro.

### Reglas de CLAUDE.md que aplican
- **Dinero en centavos (`int64`, RNF-12):** parsear importes y cantidades de CSV directo a `dinero.Centavos` y milésimas sin `float` para sumas ni comparaciones (`shared/dinero`).
- **Sin ventas reales versionadas:** `testdata/starpos/VENTAS_*.csv` siguen en `.gitignore`; nunca copiar filas reales ni nombres a código, fixtures o logs.
- **CSV / codificación:** StarPOS usa Windows-1252 y `;` (reusar decodificación `decodificarWindows1252` de `catalogo`, sin dependencias nuevas).
- **Pruebas en `make test`:** adaptadores falsos (`POS_MP=falso`, `POS_ARCA=falso`, `POS_EAN=falso`, impresora falsa), SQLite temporal en memoria/disco temporal, cita de IDs para `trazabilidad.py`.
- **No ampliar alcance:** no editar `docs/analisis-funcional.md` ni agregar funciones productivas.

## Fuera de alcance (y quién lo hace)
- Agregar funciones, migraciones, rutas HTTP o pantallas → prohibido por descripción de T-PC6-10.
- Integraciones reales (MP, ARCA, impresora, Drive) → pruebas `[Persona]` fuera de `make test`.
- Pruebas de fallas y cortes (`kill -9`, disco lleno) → `T-PC6-11`.
- Revisión final de escenarios `@PC-1`..`@PC-6` → `T-PC6-08`.

## Dependencias
- Tareas previas que usa: `T-PC1-06`/`07` (importador StarPOS), `T-PC1-10`/`11` (ticket, genéricos, `RF-60`), `T-PC1-16` (cobros Manual), `T-PC1-18` (turnos, arqueo, Cierre Z `RN-22`).
- Nota de orden PC-6: `T-PC6-14` y `T-PC6-15` preceden en el plan, pero esta jornada no requiere frase real ni cobro `Alt+W`.
- Deja preparado para: `T-PC6-08` y cierre `backend-pc-6`.

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | «Vale Ofertas» como «Otro» sin `OTRO` en `PAGO.medio` (`0007_clientes_cc_pagos.sql`, `cobro.go`) ni funciones nuevas | a) Mapear en el test a `FIADO` (cliente «Vale Ofertas»: no suma `EFECTIVO` en `RN-22` ni factura) b) `TARJETA` manual con cuenta dedicada c) Agregar `OTRO` al dominio/SQL | a | sí |
| 2 | `VENTAS_*.csv` no están en worktrees (`pos-c2`) ni CI | a) Buscar `POS_STARPOS_VENTAS_DIR` o `testdata/starpos/`; si faltan `t.Skip` + correr sintético b) Exigir copia manual | a | no |
| 3 | 56 `id_articulo` de 2026 ausentes en `ARTICULOS1.csv` (2021–2022) y precios desactualizados | a) Importar `ARTICULOS*.csv`, dar de alta/actualizar faltantes con `total/cant_uni` en el fixture y `Ver1356`→`04` b) Ignorar `ARTICULOS1.csv` | a | no |
| 4 | StarPOS exporta «MERCADO PAGO» con `tipo_pago = Tarjeta` (no distingue QR/Transferencia) | a) Mapear a `QR` (o `TRANSFERENCIA`) Manual sobre `CuentaCobro` manual (`RF-77`) b) Mapear a `TARJETA` manual | a | no |
| 5 | Descuentos, recargos y pesables en CSV (en los reales del 27/11 son todas líneas `Articulo`, `cant_uni` entera `1`–`6`, sin ajustes) | a) Soportar solo enteros y rechazar ajustes b) Mantener esquema observado (`Articulo`, `01`–`09`, repetidas) y parsear decimales si hubiera pesables (`RN-06`) | b | no |

## Riesgos
- Si en algún corte futuro de `VENTAS_DETALLE` hubiera un ajuste negativo o descuento global (`RN-08`), la prueba fallará explícitamente al parsear en lugar de silenciar diferencias de centavos.
- El `t.Skip` por ausencia de CSV reales podría ocultar desvíos si no se ejecuta la prueba real con `POS_STARPOS_VENTAS_DIR` en la verificación local de F5.

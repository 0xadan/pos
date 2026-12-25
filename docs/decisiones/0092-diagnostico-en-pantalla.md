# 0092 — Diagnóstico en pantalla

- Estado: aceptada (2026-12-23, plan «Rediseño desde cero» aprobado por el Dueño); amplía el ADR 0070
- Tarea: T-NUE-12 (N13)
- Requisitos: RNF-05, RF-39, RF-25, RF-09

## Contexto
El ADR 0070 dejó el diagnóstico solo como comando de consola, que el Dueño no usa. La pantalla nueva de Configuración muestra «Cómo está todo» para leérselo a quien instaló el sistema.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Correr el comando completo desde el servidor | Sin código nuevo de chequeos | Levanta un segundo servidor, carga 4.000 productos y tarda unos 20 s |
| B. Ruta que reúne los chequeos de solo lectura y el estado que el servidor ya conoce | Inmediata; no escribe ni sale a la red | No mide RAM ni búsqueda; ARCA y Mercado Pago muestran lo último que se sabe, no una prueba en el momento |

## Decisión
Opción **B**.

- `GET /api/diagnostico` y `POST /api/diagnostico/imprimir`, solo Dueño, sin PIN (la página de prueba tampoco lo pide).
- Se reusan `ChequearImpresora`, `ChequearReloj`, `ChequearUltimoBackup`, `ChequearEspacio` y `ChequearUPS`. Udev, grupos, CUPS y carpetas se agregan solo cuando algo está mal (y nunca con la impresora simulada). La escritura de prueba, la carga sintética, la RAM y la búsqueda quedan en la consola.
- **Sin salidas de red nuevas.** «Internet» es si la PC tiene ruta por defecto (`/proc/net/route`, archivo local). «Mercado Pago» es el resultado de la última consulta de cobros y la espera ante 429. «ARCA» es el modo, el vencimiento del certificado y las facturas trabadas. «Google Drive» es el estado de la conexión guardado. Con ARCA fuera de producción, el renglón nunca sale en verde: como mínimo es un aviso, «Modo prueba · las facturas no valen» (2026-12-25, auditoría M174).
- **Cajón:** no se manda ningún pulso; se deduce de la impresora.
- Se imprime en el momento, por la misma impresora y ancho que las etiquetas, una sola vez, sin outbox y sin pulso de cajón.

## Consecuencias
- «Internet: conectada» no garantiza que haya salida a internet, solo que la PC está en una red. Una red solo IPv6 saldría como «sin red».
- Una cuenta de Mercado Pago sin «ver cobros» no tiene consultas periódicas: figura conectada aunque su token haya vencido, hasta que se use.
- Sin migraciones ni dependencias.

## Cómo se revierte
Borrar `cmd/server/diagnosticopantalla.go`, `shared/diagnostico/pantalla.go`, `hardware/dominio/diagnostico.go`, `ImprimirDiagnostico` y las dos rutas en `shared/permisos`.

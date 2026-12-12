# Plan — T-PC3-10 Homologación completa y paso a producción

Estado: **borrador**

## Resumen (lo que ve el Dueño)
- `make test` corre una prueba que emite 100 comprobantes (facturas y NC, dos CUIT) por el outbox real contra el WSFE falso, con cortes de red sembrados (semilla fija), y exige cero duplicados.
- Nuevo `pos-server homologacion [--cantidad N] [--nc N] [--semilla S] [--cuit C] [--conservar]`: corre la misma mezcla de cortes contra **homologación real**, en una base temporal, con el certificado que el Dueño ya cargó en el POS; pide el PIN y termina con un informe de cero duplicados y de los arrastres. Rechaza `POS_ARCA=produccion` y `falso`.
- Runbook para el certificado de producción, el PV exclusivo, `POS_ARCA=produccion` y la semana en producción. La corrida real y la semana son [Persona]: la tarea cierra `cerrada salvo [Persona]`.

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/internal/fiscal/adaptadores/cortes/wsfe.go` | nuevo | Decorador de `dominio.WSFE` que inyecta cortes según un `Plan` con semilla (`math/rand/v2`, PCG); cuenta cada corte aplicado |
| `backend/internal/fiscal/adaptadores/cortes/wsfe_test.go` | nuevo | Tabla de cortes sobre el falso; determinismo por semilla |
| `backend/internal/fiscal/servicio/homologacion.go` | nuevo | `Corrida` (siembra, emisión secuencial con reintentos, chequeos) y `VerificarSeries` (informe de cero duplicados), compartidos por la prueba y el subcomando |
| `backend/internal/fiscal/servicio/homologacion_test.go` | nuevo | `Corrida` + `VerificarSeries` con cortes sobre el falso; verificador que detecta duplicados/huecos |
| `backend/internal/fiscal/servicio/homologacion_cien_test.go` | nuevo | Los 100 por el outbox real (VentaFacturacionPedida → ComprobanteEmisionPedida), multi-CUIT, NC, reinicios |
| `backend/internal/fiscal/adaptadores/sqlite/homologacion.go` | nuevo | Siembra en la base temporal (cuenta MANUAL + `cobro_recibido` + `comprobante_fiscal` `PendienteCAE`) y lectura de emitidos por serie |
| `backend/internal/fiscal/adaptadores/sqlite/homologacion_test.go` | nuevo | Siembra respeta CHECK y solo agregado; lectura por serie |
| `backend/cmd/server/homologacion.go` | nuevo | Subcomando: guarda de `POS_ARCA`, PIN, copia de credencial/PV/TA a base temporal, corrida, informe, TA de vuelta |
| `backend/cmd/server/homologacion_test.go` | nuevo | Subcomando de punta a punta con puertos falsos inyectados; guardas; sin secretos en la salida |
| `backend/cmd/server/main.go` | modif. | `case` del subcomando y `txtUso` |
| `backend/cmd/server/sin_arca_real_test.go` | modif. | Subprueba: el subcomando nunca arma los clientes reales en pruebas |
| `docs/decisiones/0049-subcomando-homologacion.md` | nuevo | ADR (ver Decisiones) |
| `docs/tareas/T-PC3-10/persona.md` | nuevo | [Persona]: guion de la corrida real y chequeos del informe (plantilla persona) |
| `docs/runbooks/produccion-arca.md` | nuevo | Certificado de producción, PV exclusivo, `POS_ARCA=produccion`, semana en producción y qué mirar |
| `CHANGELOG.md` | modif. | Subcomando y prueba de 100 |

## Diseño
- Módulos: solo `fiscal` y `cmd/server`. Sin frontend, sin migraciones, sin dependencias nuevas.
- Puertos y adaptadores: `cortes.WSFE{interno dominio.WSFE, plan Plan}` implementa `dominio.WSFE` (adaptador decorador; el dominio no lo conoce). Cortes por operación:
  - `PerderRespuesta` (SolicitarCAE): llama al interno y descarta la respuesta → `ErrResultadoIncierto` (CP-24).
  - `CortarAntes` (SolicitarCAE, UltimoAutorizado, ConsultarComprobante): no llama; devuelve el mismo error que el cliente real ante falla de conexión.
  - `Colgar` (SolicitarCAE): llama al interno y espera `ctx.Done()` → plazo vencido (ADR 0043). En pruebas el Emisor va con `ConPlazo(50ms)`; contra ARCA real usa el plazo real (9 s).
  - `RechazarSinEnviar` (SolicitarCAE): no llama; `*RechazoARCA` sintético → libera el número (RN-19) o, con envío previo, consulta y adopta.
  - `TARechazado`: **solo pruebas** (con WSAA real dispararía `alreadyAuthenticated`); el `Plan` del subcomando no lo admite.
  - `Plan{Semilla, Probabilidades}`; `PlanPorDefecto` ≈ 1/3 sin corte en total; contadores por tipo para que las pruebas exijan que cada corte ocurrió.
- `servicio.Corrida` (lo usa el subcomando; prueba de integración propia): siembra N facturas + M NC (NC sobre facturas ya con CAE), por CUIT; emite con `Emisor.Emitir` de a uno, reintentando el mismo comprobante tras incierto (pausa configurable: 1 s real, 0 en pruebas, tope de intentos); tras un incierto prueba emitir el siguiente y exige `ErrSerieOcupada`. El outbox no se usa acá (con reloj real, la espera de serie ocupada de 30 s haría la corrida de 15+ min); el camino del outbox lo cubre la prueba de 100.
- `servicio.VerificarSeries(ctx, base, cli, series, inicioPorSerie)` (mismo código para falso y ARCA real): por serie, `UltimoAutorizado` final − inicial = emitidos esperados; números de la base `inicio+1..final` sin huecos ni repetidos; cada uno con CAE propio y `ConsultarComprobante` coincide en CAE, monto, `DocTipo/DocNro`, `CbteFch` y `CbtesAsoc` (NC); `request_xml` con `CondicionIVAReceptorId` (5 por defecto, CP-23); 0 `PendienteCAE`, 0 incidentes; rechazados sin número. Devuelve un `Informe` sin secretos.
- Chequeos de arrastres (solo lectura, en el informe): WSAA OK (firma sin `signingTime`, ADR 0037) y si el TA fue reusado o nuevo; `FEParamGetCondicionIvaReceptor` con la lista de ids (¿5 y 6?); `FECompConsultar` de `último+1` (qué responde); códigos de observación vistos. 10245: opcional `--condicion-invalida` que siembra un comprobante con condición inexistente por el Emisor (queda registrado sea rechazo o CAE); si `Validar` lo impide, el informe dice «no probado». `alreadyAuthenticated`: solo se observa (no se fuerza).
- Datos: ninguna migración. La siembra usa tablas existentes (`cuenta_cobro` MANUAL, `cobro_recibido` `id_externo = homologacion-<n>`, `comprobante_fiscal`) en la base **temporal**.
- Subcomando: 1) `arcaDe`; si no es `homologacion`, error antes de abrir nada. 2) Abre la base real como `prueba-impresora cajon` (`inicializar`), exige PIN del Dueño (`LectorPIN`, sin eco; sin auditoría: no es acción de RN-21). 3) Lee CUIT (activo, con PV y certificado; `--cuit` si hay varios), credencial y TA con el cifrador de la clave de datos y los guarda en una base temporal (`0700`, clave de datos en memoria). 4) Corre `Corrida` con `cortes.WSFE` sobre `wsfeDe(homologacion)`. 5) Si sacó un TA nuevo, lo devuelve a la base real (solo esa fila, `GuardarTA`) para que el servidor no choque con `alreadyAuthenticated`. 6) Imprime el informe y borra la temporal salvo `--conservar`. Costura de prueba: `runHomologacion(..., puertos{wsaa, wsfe})`; `main` pasa `wsaaDe/wsfeDe`.
- Estados (7.4): ninguno nuevo; ejercita `PendienteCAE → FacturadaCAE`, `→ RechazadaARCA`, NC → `ConNCParcial/AnuladaConNC`.
- Outbox: sin eventos nuevos; la prueba de 100 usa `VentaFacturacionPedida`, `ComprobanteEmisionPedida` y `RecuperarHuerfanos`.
- API: ninguna (herramienta de consola, como `prueba-impresora`). Frontend: nada.

## Plan de pruebas
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestCortes_TablaPorTipo` | tabla | cada corte: llama o no al interno, error devuelto (incierto/rechazo/ctx) | `cortes/wsfe_test.go` |
| `TestCortes_MismaSemillaMismaSecuencia` | tabla | reproducibilidad | `cortes/wsfe_test.go` |
| `TestCortes_PlanSubcomandoSinTARechazado` | unidad | alreadyAuthenticated (ADR 0038) | `cortes/wsfe_test.go` |
| `TestSiembraHomologacion_*` | integración | CHECK de `comprobante_fiscal`, NC con asociado, `id_externo` único | `sqlite/homologacion_test.go` |
| `TestCien_CortesOutboxCeroDuplicados` | integración (reloj falso, `ProcesarUno`) | Criterio PC-3, RN-10, CP-24, RN-16 (CUIT A y B), RN-19, RF-38 (≈10 NC), CP-23: 100 con CAE, números consecutivos por serie, `falso` con exactamente 100 emitidos (vía `VerificarSeries` + `len(Solicitudes)` de éxitos), 0 incidentes, cada corte ≥ 3 veces, 2 reinicios con `RecuperarHuerfanos`; < 20 s | `servicio/homologacion_cien_test.go` |
| `TestCien_SinCortesMismoResultado` | integración | control: la misma siembra sin cortes da la misma numeración | `servicio/homologacion_cien_test.go` |
| `TestCorrida_FalsoConCortes` | integración | `Corrida` + informe OK; `ErrSerieOcupada` tras incierto | `servicio/homologacion_test.go` |
| `TestVerificarSeries_DetectaFallas` | tabla | duplicado (EmitirPorFuera), hueco, CAE distinto (`AlterarEmitido`), pendiente, sin condición IVA → informe en rojo (mata mutantes del verificador) | `servicio/homologacion_test.go` |
| `TestHomologacion_RechazaProduccionYFalso` | tabla | guardas; no abre la base ni llama puertos | `cmd/server/homologacion_test.go` |
| `TestHomologacion_PuntaAPunta` | integración | base real temporal con Dueño/PIN/CUIT/cert (`certprueba`), puertos falsos: informe OK, base real sin comprobantes nuevos, TA devuelto | `cmd/server/homologacion_test.go` |
| `TestHomologacion_PINMalNoCorre` / `SinCertificado` / `VariosCUITSinFlag` | integración | PIN (sin eco, sin pipe), mensajes cortos | `cmd/server/homologacion_test.go` |
| `TestHomologacion_SalidaSinSecretos` | integración | stdout/stderr/logs sin clave, token, sign ni PEM | `cmd/server/homologacion_test.go` |
| `TestSinARCAReal/subcomando` | unidad | nunca clientes reales en pruebas | `cmd/server/sin_arca_real_test.go` |

Cada prueba cita su ID (`// RN-10, CP-24`, `// Criterio PC-3`). Nada de hosts de ARCA en archivos `_test.go`.

## Tandas de F3
1. Decorador `cortes` + `cortes/wsfe_test.go`.
2. Siembra sqlite + `VerificarSeries` + `TestVerificarSeries_DetectaFallas` + `TestSiembraHomologacion_*`.
3. `homologacion_cien_test.go` (outbox, multi-CUIT, NC, reinicios); medir tiempo.
4. `Corrida` + `TestCorrida_FalsoConCortes`.
5. Subcomando + `homologacion_test.go` + `sin_arca_real_test.go` + `main.go`.
6. ADR 0049, `persona.md`, runbook, CHANGELOG.

## Verificación
- Comandos: `make test`, `make lint`. Sin `make test-e2e` (no toca la caja).
- [Persona] (`persona.md`): con el servidor parado, `POS_ARCA=homologacion pos-server homologacion`; devolver el informe (sin secretos). Después: runbook de producción y una semana con 0 incidentes. No se tilda.

## Decisiones
- ADR 0049 «Subcomando de homologación»: guarda de entorno, base temporal, copia de credencial y TA (única escritura en la base real: el TA), PIN sin auditoría, cortes por decorador y sin `TARechazado` real, `Corrida` sin outbox.
- Propuestas al maestro: ninguna (el CP de «100 comprobantes» queda en la prueba; se puede proponer después).
- Dependencias nuevas: ninguna (`math/rand/v2` es estándar).

## Revisores previstos
revisor-alcance, verificador, revisor-fiscal, revisor-seguridad, revisor-datos, revisor-pruebas (riesgo alto: fiscal, secretos, outbox). `Riesgo: alto`.

## Fuera de alcance
- Corrida real, certificado de producción, alta del PV, semana en producción → [Persona].
- Receptores con condición 1/4/6 y CUIL en real: pasos manuales en `persona.md` por la caja en homologación.
- Forzar `alreadyAuthenticated` o un TA rechazado contra WSAA real.

## Riesgos
- El servidor corriendo a la vez en homologación sobre el mismo PV → `NUMERO_AJENO`: el subcomando lo avisa y `persona.md` pide pararlo.
- `--conservar` deja la credencial cifrada en disco: carpeta `0700`, aviso en la salida.
- Prueba de 100 lenta en CI: un solo SQLite temporal, cortes `Colgar` con 50 ms; si pasa de 20 s, bajar a 100 con menos `Colgar`, nunca menos de 100.
- El falso puede ser más laxo que ARCA: por eso el mismo `VerificarSeries` corre contra homologación real.

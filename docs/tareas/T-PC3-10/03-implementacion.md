# Implementación — T-PC3-10

## Tanda A (decorador `cortes`, siembra, verificadores)
- Pruebas rojas (qa): `cortes/wsfe_test.go`, `sqlite/homologacion_test.go`, `servicio/homologacion_test.go`. Rojo por símbolos sin definir de la tanda.
- Desvíos: la condición IVA (CP-23) se verifica desde el registro del decorador (`Llamada.CondicionIVA`), no desde `request_xml` (el falso no lo guarda); sin caso «dos CAE por un pago» (inalcanzable por el `UNIQUE` de 0031); mutantes de CAE/monto/receptor/asociado con un WSFE de prueba que altera la consulta.
- Dev (tanda A): `servicio` importa `cortes` (solo `dominio` y `dinero`; sin ciclo; `servicio` ya importaba `adaptadores/usuarios`; el módulo `fiscal` no está en `modulos_test`). `Llamada` queda en `cortes`, sin mover. La siembra quita y restituye `comprobante_fiscal_nc_alta` dentro de su transacción (exige factura ya con CAE y la siembra deja todo `PendienteCAE`); el tope Σ NC ≤ factura lo verifica la siembra. `Colgar` solo espera si el contexto trae plazo. `CondicionesIVAReceptor` pasa sin sorteo ni registro. Pruebas sin modificar.

## Tanda B (prueba de 100, `Corrida`, 10245)
- Pruebas: `homologacion_cien_test.go` (`TestCien_CortesOutboxCeroDuplicados` 2,8 s, `_SinCortesMismoResultado`) por outbox real + `ManejadorEmision` + `Emisor` por CUIT+PV, 40 facturas + 10 NC por CUIT (A PV 2, B PV 3), 5 cortes ≥ 3 veces, 2 reinicios con `RecuperarHuerfanos`. Verde de entrada (aceptación); mutante «reenvía sin consultar» en copia temporal → `VerificarSecuencia` marca 24 reintentos a ciegas (rojo). Rechazos reabiertos con `Repo.VolverAPendiente` + evento (no `Servicio.Reenviar`, que pide PIN).
- Rojo de `Corrida`/`CondicionInvalida`: símbolos sin definir. `Corrida` recibe siembra y decorador armados por quien llama (`servicio` no importa `sqlite`).
- Verde: `Corrida` (de a uno con `Emisor.Emitir`, sin outbox; tras incierto con número guardado exige `ErrSerieOcupada` al siguiente; rechazo → `Reabrir`) y `CondicionInvalida` (menor id 1..99 fuera de la lista que `Validar` acepta; sin candidato → `NoProbado`). Desvíos: las pruebas de `Corrida` esperaban 10 comprobantes y la siembra da 9 (corregido en la prueba); S1009 en `homologacion_cien_test.go`.

## Tanda C (subcomando)
- Pruebas rojas (qa): `cmd/server/homologacion_test.go` (Guardas 19 casos con N1/N2, PuntaAPunta, ConservarSinCredencial, CanceladoLimpia, TAYaEmitidoCorta, SalidaSinSecretos) y `sin_arca_real_test.go` (`TestMain` solo-loopback, `TestSoloLoopback`, `subcomando_por_AST`). El `TestMain` no rompió pruebas existentes. Campo extra `dormir` en `puertosHomologacion`.

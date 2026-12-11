# Implementación — T-PC3-01

## Tanda 1 — pruebas rojas
Archivos: `backend/internal/fiscal/dominio/{alerta,certificado,ta,cuit}_test.go`. Stubs mínimos (compilan, devuelven ceros o `errNoImplementadoStub`): `errores.go`, `alerta.go`, `certificado.go`, `ta.go`, `cuit.go`. dev-backend los reemplaza.

| Prueba | Cubre | Falla porque |
| :--- | :--- | :--- |
| `TestEstadoCertificado_RF09` (8 casos, 29/30/31, vence hoy, vencido, sin cert, medianoche BA) | RF-09 | el stub devuelve `("", 0)` |
| `TestValidarParCertificado_RF09` (15 casos) + `_ErrorSinClave_RNF04` | RF-09, RNF-04 | el stub devuelve «no implementado» en vez de los errores tipados |
| `TestTASirve_RF09` | RF-09 | el stub siempre devuelve `true` |
| `TestArmarTRA_RF09_RNF15` | RF-09, RNF-15 | el stub devuelve error |
| `TestValidarDatosFiscales_RF09` (18 casos) | RF-09 | el stub siempre devuelve error |

Resultado: `go test ./internal/fiscal/...` falla (5 pruebas rojas, todo por comportamiento). `TestArmarTRA_ServicioVacio_RF09` pasa con el stub (el stub siempre da error); se vuelve significativa con la implementación.

Firmas que fijan las pruebas (decisiones de la tanda, distintas del plan):
- `ValidarParCertificado(certPEM, clavePEM []byte, cuit string, ahora time.Time) (ParCertificado{NotAfter, HuellaSHA256 hex}, error)`: lleva `ahora` para detectar el vencido.
- `EstadoCertificado(vence, ahora time.Time) (EstadoCert, int)`: `vence` cero = sin certificado; vencido de ayer = -1 días.
- `ArmarTRA(servicio, ahora) (string, error)` falla con servicio vacío; `uniqueId` distinto por instante.
- `DatosFiscalesCuit{Domicilio ≤150, InicioActividades YYYY-MM-DD, IIBB ≤30, PuntoVenta *int, Categoria A–K}`; todo opcional; `Validar()` da `*Error` `datos_invalidos`.
- Errores: `ErrNoEsPEM`, `ErrCertificadoInvalido`, `ErrClaveInvalida` (también claves no RSA), `ErrClaveConFrase`, `ErrParNoCoincide`, `ErrCuitDistinto`, `ErrCertificadoVencido`.
- `TA.Sirve`: `ahora < Vence − margen` (estricto).

## Tanda 1 — verde
- Reemplazados los stubs de `fiscal/dominio` (errores, alerta, certificado, ta, cuit) y agregado `puertos.go` (`WSAA.LoginCms`, `Credencial`, `ErrHoraDesfasada`, `ErrTAYaEmitido`, `ErrWSAANoDisponible`, `ErrCertificadoRechazado`; sin `InvalidarTA`).
- `go test ./internal/fiscal/...` y `go vet` en verde; pruebas sin tocar.
- Decisión: largos máximos domicilio 150 e IIBB 30 (contados en caracteres). Firmas de las pruebas aceptadas (`ahora` en `ValidarParCertificado`).
- Orden de chequeos del par: PEM, frase, cert legible, clave RSA, par, CUIT (`serialNumber`), vencido.
- `uniqueId` del TRA = segundos Unix; zona BA con respaldo -03:00 fijo si falta tzdata.
- `ErrWSAA*`/`ErrHoraDesfasada` son `*Error` con código propio (`hora_desfasada`, `ta_ya_emitido`, `arca_no_disponible`, `certificado_rechazado`).
- Sin desvíos del plan ni pruebas dudosas.

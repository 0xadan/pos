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

## Tanda 2 — pruebas rojas
Archivos: `fiscal/servicio/{ta,cuits}_test.go`, `fiscal/adaptadores/{sqlite/secretos,wsaa/cms,wsaa/cliente,http/rutas}_test.go`, `migrations/cuit_fiscal_test.go`, `cmd/server/sin_arca_real_test.go` (+ `entorno()` de `main_test.go` fija `POS_ARCA=falso`). Ayudas completas (no son lógica): `fiscal/certprueba` (pares RSA generados), `fiscal/fiscaltest` (entorno), `adaptadores/falso/wsaa.go`, `adaptadores/usuarios` (PIN). Stubs que compilan (devuelven `dominio.ErrNoImplementado`): `servicio/*`, `sqlite/repositorio.go`, `wsaa/{cms,cliente}.go`, `http/rutas.go` (no registra rutas).
Rojo: todo por comportamiento ausente: `go test ./internal/fiscal/... ./migrations/... ./cmd/...` falla en servicio, sqlite, wsaa, http, `TestMigracion0018*` (falta `0018_cuit_fiscal.sql`) y `TestSinARCAReal` (Makefile, `servidor.sh`, `POS_ARCA` y ruta). Los tests de servicio, sqlite y http caen al armar el entorno porque `Repositorio.GuardarCertificado` es stub. `TestFirmaCMS_Rechazos` pasa con el stub (siempre da error). La verificación de la estructura CMS y de los 21 casos de triggers se comprobó contra `openssl cms -sign` y un SQL provisorio (borrados).
Firmas fijadas (distintas o nuevas respecto del plan):
- `servicio.NuevoProveedorTA(b, repo, wsaa, reloj, entorno)`, `MargenTA`; `servicio.Nuevo(b, repo, pin, reloj, aud).ConTA(p)`; `GuardarDatos(ctx, cuit, datos, pin)`, `CargarCertificado(ctx, cuit, certPEM, clavePEM, pin)`, `ProbarConexion(ctx, cuit) (TA, error)`, `Entorno()`.
- `Repositorio` (interfaz en `servicio`): `DuenoConPIN`, `ObtenerFiscal`, `ListarFiscal`, `GuardarDatos`, `GuardarCertificado`, `LeerCredencial` (con `Huella`), `LeerTA`, `GuardarTA`. `sqlite.NuevoRepositorio(b, cifrador)`; AAD en `PropositoCert/Clave/TA`; JSON del TA `{entorno, huella, token, sign, generado, vence}` (`dominio.TAGuardado`).
- Errores nuevos de `dominio`: `ErrCuitNoExiste` (404), `ErrCuitDeBaja` (`cuit_de_baja`, 409), `ErrSinCertificado`, `ErrPINRequerido` (409), `ErrPINIncorrecto` (403), `ErrPINFormato` (400), `ErrFaltaDueno`.
- Auditoría: `{accion:"datos_fiscales", campos:[…]}` o `{accion:"certificado_cargado", huella_sha256, vence, reemplazo}`, con PIN, entidad `cuit_monotributo`.
- API: `Rutas(svc, logger)`; `GET` → `{entorno, cuits:[{…, certificado:{estado, vence, dias_restantes, huella}}]}` solo activos; `PUT`/`POST certificado` → `{cuit}`; `probar` → `{vence, entorno}`; errores de WSAA en 409 con su código; cuerpo de más de 64 KiB → 400.
- WSAA real: `FirmarCMS(contenido, certPEM, clavePEM) []byte` (contenido incluido); `NuevoCliente(url).ConTimeout(d)`; faults `generationTime|expirationTime`, `alreadyAuthenticated`, `cms.*`. `TestFirmaCMS_OpenSSL` falla si falta `openssl` y existe `CI`.
- Migración 0018: triggers como en el plan, con `cert_vence` en formato `db.Fecha`; 0013 verificada por sha256.
Para dev-backend: `Makefile`/`servidor.sh` con `POS_ARCA=falso`; `POS_ARCA` inválida corta el arranque; el guardarraíl prohíbe `afip.gov.ar` y `arca.gob.ar` en pruebas.

## Tanda 2 — verde
- `go test ./...` verde (`-race` en servicio y adaptadores fiscales), `go vet` y `staticcheck` limpios; pruebas sin tocar. `openssl cms -verify` corrió y pasó.
- Hecho: `0018_cuit_fiscal.sql` (dos triggers; el de UPDATE es `UPDATE OF` las 5 columnas, así `pagos` sigue editando razón social y baja de filas viejas), repositorio sqlite (`repositorio.go`, `ta.go`; AAD de `secretos.go`), servicio (`cuits.go`, `ta.go`), `wsaa/cms.go` y `cliente.go`, rutas HTTP, cableado en `main.go` y `arca.go`, `POS_ARCA=falso` en Makefile y `servidor.sh`, semilla e2e.
- Desvíos: (1) `POS_ARCA` se lee en `cmd/server/arca.go`, no en `shared/config`: `config_test.go` compara el `Config` entero y agregar el campo lo rompía. (2) `ErrNoEsPEM` ya no dice «BEGIN y END» en el mensaje: la prueba de «sin secretos» prohíbe «BEGIN» en respuestas. (3) Se agregó `dominio.HuellaCertificado` y `Servicio.Ahora()` (la API calcula los días restantes). (4) `GuardarDatos` sin cambios no escribe ni audita. (5) Fault desconocido de WSAA o respuesta ilegible: error `arca_respuesta_invalida` (409); 5xx sin fault: `arca_no_disponible`.
- TA: fallback hasta `Vence` solo ante `ErrWSAANoDisponible` y `ErrTAYaEmitido`; el TA en memoria se guarda bajo `p.mu` (mapa compartido entre CUITs).
- Semilla e2e (`semilla_e2e.go`, solo `-tags e2e`): CUIT `20300000011` con certificado que vence en 29 días y CUIT `27300000024` sin certificado; su par queda en `<POS_DIR_DATOS>/e2e/certificado.crt` y `clave.key` (para la tanda 3). Verificada con una prueba temporal (borrada).
- Pendiente: `make test-e2e` completo y la pantalla (tanda 3); no corrí la suite e2e.

## Tanda 3 — pruebas rojas
Archivos: `frontend/src/lib/{fiscalApi,fiscalVista}.test.ts`, `frontend/e2e/fiscal-cuits.spec.ts`. Stubs que compilan: `lib/fiscalApi.ts` (`crearClienteFiscal`, tipos; lanza «no implementado») y `lib/fiscalVista.ts` (`alertaCertificado`, `etiquetaEntorno`, `validarFormFiscal`, `leerPEM`; devuelven vacíos). Los PEM de las pruebas se arman con la etiqueta como variable (el hook de secretos bloquea literales).
- Rojo: Vitest 42 fallan por comportamiento (8 de `fiscalApi`, 34 de `fiscalVista`); pasan 6 casos que el stub cumple de casualidad (31 días sin alerta, vacío válido, A/K, clave aceptada, rechazo cruzado). `tsc --noEmit` y eslint limpios; el e2e no se corrió (solo compila).
- Contrato de pantalla (cabecera del spec): fila de CUITs con `data-testid="alerta-certificado"` y botón «Datos fiscales»; diálogo «Datos fiscales: <cuit>» con campos Domicilio / Inicio de actividades / Ingresos Brutos / Punto de venta / Categoría, «Guardar datos», inputs de archivo «Archivo del certificado (.crt)» y «Archivo de la clave (.key)» (+ textos «Certificado (PEM)», «Clave privada (PEM)»), «Cargar certificado», «Probar conexión con ARCA», `data-testid="entorno-arca"`, `role=status`/`alert`, «Cerrar».
- Textos fijados: «Vence en N días» / «Vence en 1 día» / «Vence hoy» / «Certificado vencido» / «Sin certificado»; «Entorno de ARCA: falso|homologación|producción». Dev-frontend decide los mensajes de `leerPEM` (las pruebas piden que mencione «PEM» o «frase» y no repita el contenido).
- Supuestos: PIN mal en el e2e deja el diálogo con `role=alert`; guardado muestra «Guardado»; la validación del formulario corta antes de pedir PIN.

## Tanda 3 — verde
- `DatosFiscalesCuit.svelte` (diálogo), alerta y botón «Datos fiscales» en `Cuits.svelte`, cableado en `Configuracion.svelte`. Vitest 48/48, svelte-check y eslint limpios, e2e `fiscal-cuits` 4/4. Único cambio a pruebas: el spec e2e volvía a pulsar el enlace «Configuración» estando ya ahí. Pendiente: suite e2e completa (F5).
- Los 2 casos sin nombre de la tanda 3 roja (agrupados como «A/K») son los bordes de categoría: `categoría A es válida (borde)` y `categoría K es válida (borde)` (`it.each(['A', 'K'])` en `frontend/src/lib/fiscalVista.test.ts`). Los otros 4 que pasan de casualidad: alerta a 31 días sin alerta, formulario vacío válido, «acepta la clave PKCS#1 y PKCS#8» y rechazo cruzado (clave en el campo del certificado, y al revés).

## Tanda 4 — correcciones de la revisión (F4, rondas 1 y 2)
- Corregidos los hallazgos 1, 2, 3, 5 y 6 de `04-revision.md` (ronda 1: TA atado a servicio, carrera de `GuardarTA`/`GuardarCertificado`, caso `NotAfter == ahora` y orden del DER, validar el par antes del PIN, errores de WSAA y NotBefore futuro). La ronda 2 los verificó: 0 bloqueantes, 0 importantes.
- Los 2 mutantes que sobrevivieron (`certificado.go:56` y el `sort` del DER en `wsaa/cms.go`) quedaron muertos con pruebas nuevas.
- Sin desvíos del plan. Menores anotados sin cambio para T-PC3-02 en `ESTADO.md`.

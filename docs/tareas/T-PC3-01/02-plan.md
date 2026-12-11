# Plan — T-PC3-01 CUITs, certificados y WSAA

Estado: **aprobado (Dueño delegado, 2 vueltas)**

## Resumen (lo que ve el Dueño)
En Configuración → CUITs, cada CUIT tiene «Datos fiscales»: domicilio, inicio de actividades, IIBB, punto de venta, categoría y la carga del certificado (`.crt`) y la clave (`.key`) de ARCA, con PIN del Dueño. La lista muestra el vencimiento del certificado y una alerta cuando faltan 30 días o menos (o ya venció). El botón «Probar conexión con ARCA» pide el acceso (TA) a WSAA. Ese acceso se guarda cifrado y se reutiliza hasta que vence. Se prueba con WSAA falso y certificados generados en la prueba.

## Archivos
| Archivo | Nuevo/Modif. | Para qué |
| :--- | :--- | :--- |
| `backend/internal/fiscal/dominio/cuit.go` | nuevo | `DatosFiscalesCuit` (domicilio, inicio_actividades, iibb, punto_venta 1–99999, categoría A–K) y su validación (h12: se editan siempre) |
| `backend/internal/fiscal/dominio/certificado.go` | nuevo | `ValidarParCertificado(certPEM, clavePEM, cuit)`: solo PEM, clave RSA PKCS#1/PKCS#8 sin frase (h1, h2), comprueba que el par coincide y que el CUIT del `serialNumber` del sujeto es el mismo; devuelve `NotAfter` y la huella SHA-256 |
| `backend/internal/fiscal/dominio/alerta.go` | nuevo | `EstadoCertificado(vence, ahora)`: `SIN_CERTIFICADO`/`VIGENTE`/`POR_VENCER`/`VENCIDO` y `dias_restantes`, contados en días calendario de Buenos Aires (h4: ≤30 alerta) |
| `backend/internal/fiscal/dominio/ta.go` | nuevo | `TA{Token, Sign registro.Secreto; Generado, Vence}`, `TA.Sirve(ahora, margen)` y `ArmarTRA(servicio, ahora)` (XML, hora con -03:00, ±10 min, `uniqueId`) |
| `backend/internal/fiscal/dominio/puertos.go` | nuevo | Puerto `WSAA.LoginCms(ctx, Credencial, servicio, traXML) (TA, error)` y errores tipados (sin `InvalidarTA`; ver ESTADO.md): `ErrHoraDesfasada`, `ErrTAYaEmitido`, `ErrWSAANoDisponible`, `ErrCertificadoRechazado` |
| `backend/internal/fiscal/dominio/errores.go` | nuevo | Errores con código y mensaje en rioplatense (patrón de `pagos/dominio/errores.go`) |
| `backend/internal/fiscal/servicio/cuits.go` | nuevo | `ObtenerFiscal`/`ListarFiscal`, `GuardarDatos`, `CargarCertificado` (rechaza CUIT dado de baja): PIN del Dueño y auditoría en la misma transacción |
| `backend/internal/fiscal/servicio/ta.go` | nuevo | `ProveedorTA.ObtenerTA(ctx, cuit, "wsfe")`: rechaza CUIT dado de baja; candado por CUIT, relectura dentro del candado, renovación con margen de 10 min, sin reintentos. `loginCms` y el guardado corren con contexto desligado del pedido HTTP (timeout propio); si el guardado falla, el TA queda en memoria hasta `Vence`. Si la renovación falla por red o `alreadyAuthenticated`, usa el TA hasta su `Vence` real; sin TA guardado, error claro |
| `backend/internal/fiscal/adaptadores/sqlite/cuits.go` | nuevo | UPDATE solo de las columnas fiscales de `cuit_monotributo` (el alta, la baja y la razón social siguen en `pagos`) |
| `backend/internal/fiscal/adaptadores/sqlite/secretos.go` | nuevo | Cifra y descifra (TA con tipo de persistencia propio, nunca `registro.Secreto` enmascarado) con AAD `fiscal.cert:cuit=<c>`, `fiscal.clave:cuit=<c>` y `fiscal.ta:cuit=<c>:servicio=wsfe` (patrón `pagos/.../token.go`) |
| `backend/internal/fiscal/adaptadores/wsaa/cms.go` | nuevo | Firma CMS SignedData (PKCS#7, SHA-256, RSA, atributos firmados, cert incluido) con `encoding/asn1` + `crypto/*`, sin dependencias |
| `backend/internal/fiscal/adaptadores/wsaa/cliente.go` | nuevo | SOAP `loginCms` por `net/http` (timeout 15 s). Interpreta `loginTicketResponse` y mapea los faults (`generationTime`, `alreadyAuthenticated`, `cms.*`). URLs de homologación y producción |
| `backend/internal/fiscal/adaptadores/falso/wsaa.go` | nuevo | WSAA falso: cuenta las llamadas, vencimiento configurable, imita `alreadyAuthenticated` y la hora desfasada |
| `backend/internal/fiscal/adaptadores/http/rutas.go` | nuevo | Endpoints `/api/fiscal/cuits…` (ver API); «Probar conexión» rechaza CUIT dado de baja. Nunca devuelve cert, clave, token ni sign |
| `backend/migrations/0018_cuit_fiscal.sql` | nuevo | Solo triggers de coherencia (ver Datos); 0013 ya tiene todas las columnas |
| `backend/migrations/cuit_fiscal_test.go` | nuevo | Prueba de esquema de 0018 |
| `backend/cmd/server/main.go` | modif. | Arma `fiscal` según `POS_ARCA` y registra las rutas |
| `backend/cmd/server/semilla_e2e.go` | modif. | CUIT con certificado que vence en 29 días + par de prueba en `<POS_DIR_DATOS>/e2e/` para subirlo |
| `backend/cmd/server/sin_arca_real_test.go` | nuevo | Guardarraíl: las ayudas fijan `POS_ARCA=falso` y ninguna prueba nombra los hosts de WSAA (modelo: `sin_ean_real_test.go`) |
| `Makefile`, `frontend/e2e/servidor.sh` | modif. | `POS_ARCA=falso` en dev y e2e |
| `frontend/src/lib/fiscalApi.ts` (+`.test.ts`) | nuevo | Cliente de `/api/fiscal/cuits` |
| `frontend/src/lib/fiscalVista.ts` (+`.test.ts`) | nuevo | Lógica pura: texto y color de la alerta, validación del formulario y lectura de archivos PEM |
| `frontend/src/components/configuracion/DatosFiscalesCuit.svelte` | nuevo | Panel con formulario, carga de `.crt`/`.key` (archivo o pegado) y «Probar conexión con ARCA». Botones visibles (ADR 0028) |
| `frontend/src/components/configuracion/Cuits.svelte` | modif. | Muestra el vencimiento y la etiqueta de alerta por CUIT, y el botón «Datos fiscales» |
| `frontend/src/views/Configuracion.svelte` | modif. | Carga los datos fiscales junto con los CUITs |
| `frontend/e2e/fiscal-cuits.spec.ts` | nuevo | Flujo de pantalla |
| `docs/decisiones/0037-arca-wsaa-certificados.md` | nuevo | ADR (ver Decisiones) |
| `CLAUDE.md` | modif. | Stack/Red (WSAA, `POS_ARCA`) |
| `CHANGELOG.md` | modif. | Entrada visible: «RF-09 parcial: sin tope con vigencia» |
| `docs/tareas/T-PC3-01/ESTADO.md` | modif. | Notas para T-PC3-02 y T-PC3-09 |

## Diseño
- **Módulos.** `fiscal` (h7) es dueño de los datos fiscales, los certificados y el TA. `pagos` conserva el alta, la baja y la razón social de `/api/cuits` sin cambios. Comparten la tabla, pero cada uno escribe solo sus columnas. `fiscal` no importa `pagos`.
- **Puertos.** `WSAA` tiene adaptador real (`wsaa`) y falso. Elección por `POS_ARCA`: `homologacion` (por defecto), `produccion` o `falso`; cualquier otro valor corta el arranque. El PIN y la auditoría usan las mismas interfaces que inyecta `pagos` (`VerificadorPIN`, `auditoria`), y el reloj, `shared/reloj`.
- **TA.** Un TA por CUIT para `wsfe` en `ta_cifrado` (h10), con JSON cifrado `{entorno, huella, token, sign, generado, vence}` (`entorno` = `POS_ARCA`, `huella` = SHA-256 del certificado). Guardarlo en la base cumple el pedido de cache «en disco» y sobrevive al reinicio. Un candado por CUIT (mapa de `sync.Mutex`, como `limite_mp.go`) evita dos `loginCms` en paralelo. Reglas de uso: **entorno distinto, el TA nunca se usa** (se descarta y se renueva). **Huella distinta con el mismo entorno** (certificado reemplazado): se intenta renovar sin borrar el guardado; si WSAA responde `alreadyAuthenticated` o no hay red, se sigue usando hasta su `Vence`. Reemplazar el certificado no borra el TA, pero lo condiciona. Sin internet se usa el TA guardado mientras sirva; si no sirve, se devuelve `ErrWSAANoDisponible` y la caja no se toca.
- **Hora (RNF-15).** El TRA se arma en hora de Buenos Aires. El fault de hora se convierte en «La hora de la PC no está bien. Revisá la sincronización (NTP).» y no se reintenta.
- **Datos (0018, 7.2).** No hay columnas nuevas. Los triggers `BEFORE INSERT/UPDATE` sobre `cuit_monotributo` exigen:
  - `punto_venta` NULL o entre 1 y 99999;
  - `cert_cifrado`, `clave_privada_cifrada` y `cert_vence`: los tres NULL o los tres presentes;
  - `cert_cifrado`, `clave_privada_cifrada` y `ta_cifrado` con `GLOB 'v1:*'`, para que nunca se guarde un PEM en claro;
  - `cert_vence` en formato UTC;
  - `ta_cifrado` solo si hay certificado.

  `TOPE_MONOTRIBUTO` no se toca: el tope con vigencia de RF-09 va a T-PC3-09 (h3). 0013 no se edita.
- **Estados (7.4).** No aplica: no toca venta, intento ni comprobante. **Outbox:** no aplica.
- **Auditoría y PIN (RN-21, h6).**
  - Usa `AccionConfiguracionCambiada` (patrón de `pagos`), entidad `cuit_monotributo`, con PIN del Dueño.
  - Detalle `accion: "datos_fiscales"` con los campos cambiados, o `accion: "certificado_cargado"` con `huella_sha256`, `vence` y si reemplazó uno anterior.
  - El detalle nunca lleva PEM ni TA.
  - «Probar conexión» no cambia configuración: sin PIN y sin auditoría.
- **API** (JSON; fechas en UTC con formato ISO):
  - `GET /api/fiscal/cuits`: lista con los datos fiscales, `entorno` (texto) y `certificado: {estado, vence, dias_restantes, huella}`.
  - `PUT /api/fiscal/cuits/{cuit}`: `{domicilio, inicio_actividades, iibb, punto_venta, categoria, pin}`.
  - `POST /api/fiscal/cuits/{cuit}/certificado`: `{cert_pem, clave_pem, pin}`, con límite de 64 KiB. Devuelve 400 con un mensaje claro si la clave tiene frase, si el par no coincide, si el CUIT es otro o si el certificado está vencido.
  - `POST /api/fiscal/cuits/{cuit}/wsaa/probar`: devuelve `{vence, entorno}` (texto, sin selector) o el error en palabras del usuario.
- **Frontend.** En la lista de CUITs, una etiqueta «Vence en N días» (ámbar) o «Certificado vencido» (rojo), y el entorno de ARCA como etiqueta en el panel (solo texto, sin selector). No hay teclas nuevas, así que la ayuda `H` no cambia. El aviso en Cierre Z y Salud queda para PC-4 (h5).
- **CUIT (h11).** Solo se valida el dígito verificador (`shared/cuit`), sin restringir los prefijos.

## Plan de pruebas
Los certificados se generan en cada prueba con `crypto/x509`: autofirmados, con `serialNumber=CUIT <c>`. No se versiona ninguna clave.

**Tanda 1 — dominio (tabla)**
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestEstadoCertificado` (29 → alerta, 30 → alerta, 31 → sin alerta, vence hoy, vencido, sin certificado; borde de medianoche en Buenos Aires) | tabla | RF-09 | `fiscal/dominio/alerta_test.go` |
| `TestValidarParCertificado` (válido, par que no coincide, otro CUIT, clave con frase, PKCS#12/DER, PEM roto, vencido) | tabla | RF-09 | `fiscal/dominio/certificado_test.go` |
| `TestTASirve` (vigente, dentro del margen de 10 min, vencido) y `TestArmarTRA` (hora -03:00, ±10 min, servicio) | tabla | RF-09, RNF-15 | `fiscal/dominio/ta_test.go` |
| `TestValidarDatosFiscales` (punto de venta 0 / 1 / 99999 / 100000, categoría, largos) | tabla | RF-09 | `fiscal/dominio/cuit_test.go` |

**Tanda 2 — integración (SQLite temporal, adaptadores falsos y `httptest`)**
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `TestTAReutilizaHastaVencer`: dos pedidos, el falso cuenta 1; con el reloj pasado el vencimiento − margen, cuenta 2 y el TA guardado cambia | integración | RF-09 (Acepta) | `fiscal/servicio/ta_test.go` |
| `TestTASobreviveReinicio`: un proveedor nuevo sobre la misma base no llama a WSAA y el token y el sign leídos son exactamente los guardados (tipo de persistencia propio, no `registro.Secreto`) | integración | RF-09, RNF-04 | `fiscal/servicio/ta_test.go` |
| `TestTACandadoPorCUIT`: 10 goroutines generan 1 llamada; dos CUITs en paralelo no se bloquean (`-race`) | integración | RF-09 | `fiscal/servicio/ta_test.go` |
| `TestTAErrores`: hora desfasada y `alreadyAuthenticated` sin TA dan error claro y no reintentan; sin red con TA vigente funciona | integración | RF-09, RNF-15 | `fiscal/servicio/ta_test.go` |
| `TestTAEntornoDistinto`: TA guardado con otro `entorno` nunca se usa, ni siquiera sin red; se renueva | integración | RF-09 | `fiscal/servicio/ta_test.go` |
| `TestTAHuellaDistinta`: mismo entorno y otra huella, se intenta renovar sin borrar el guardado; con `alreadyAuthenticated` o sin red se usa el TA hasta `Vence` | integración | RF-09 | `fiscal/servicio/ta_test.go` |
| `TestTAEmitidoNoGuardado`: el guardado falla tras `loginCms`; el TA queda en memoria hasta `Vence` y no se pide otro | integración | RF-09 | `fiscal/servicio/ta_test.go` |
| `TestTARenovacionFallidaUsaHastaVence`: dentro del margen de 10 min, la renovación falla por red o `alreadyAuthenticated`; se usa el TA hasta su `Vence` real y después da error | integración | RF-09 | `fiscal/servicio/ta_test.go` |
| `TestCuitDeBajaRechazado`: `ObtenerTA`, `CargarCertificado` y «Probar conexión» rechazan un CUIT dado de baja | integración | RF-09 | `fiscal/servicio/ta_test.go`, `fiscal/adaptadores/http/rutas_test.go` |
| `TestSecretosCifradosConAAD`: en la base solo hay `v1:`; con el AAD de otro CUIT, `ErrSecretoDanado` | integración | RNF-04 | `fiscal/adaptadores/sqlite/secretos_test.go` |
| `TestCargarCertificadoPINyAuditoria`: sin PIN o con PIN incorrecto no guarda; con PIN, 1 fila de auditoría con huella y sin PEM | integración | RN-21, RNF-04 | `fiscal/servicio/cuits_test.go` |
| `TestMigracion0018` (combinaciones de los triggers, PEM en claro rechazado, filas de 0013 intactas) | integración | RF-09, RNF-04 | `migrations/cuit_fiscal_test.go` |
| `TestFirmaCMS`: se parsea con `asn1`, la firma se verifica con la clave pública y el contenido es el TRA; `openssl cms -verify` falla si falta `openssl` y existe `CI`, y se salta solo en local; caso del orden DER del `SET` de atributos firmados, con la firma sobre ellos con etiqueta `SET` (0x31) | integración | RF-09 | `fiscal/adaptadores/wsaa/cms_test.go` |
| `TestClienteWSAA` (`httptest`: respuesta buena, faults de hora y `alreadyAuthenticated`, timeout, XML malformado; con captura de `slog` sin secretos) | integración | RF-09, RNF-15, RNF-04 | `fiscal/adaptadores/wsaa/cliente_test.go` |
| `TestAPIFiscalSinSecretos`: ninguna respuesta ni log (captura de `slog`) contiene PEM, `token` ni `sign`; 400 si se pasa de 64 KiB; la ruta de certificado con errores 400 no deja `clave_pem` ni `pin` en los logs | integración | RNF-04 | `fiscal/adaptadores/http/rutas_test.go` |
| `TestSinARCAReal` | guardarraíl | RF-09 | `cmd/server/sin_arca_real_test.go` |

**Tanda 3 — pantalla**
| Prueba | Tipo | Cubre | Archivo |
| :--- | :--- | :--- | :--- |
| `alertaCertificado` (29/30/31/vencido/sin certificado), etiqueta de entorno como texto y validación del formulario | Vitest | RF-09 | `lib/fiscalVista.test.ts` |
| Cliente de la API (rutas, cuerpo con PIN, errores) | Vitest | RF-09, RN-21 | `lib/fiscalApi.test.ts` |
| CUIT sembrado con 29 días muestra la alerta; cargar datos y el par de prueba con PIN; «Probar conexión» muestra el vencimiento y el entorno (falso); la etiqueta de entorno es texto sin selector; todo con mouse | Playwright | RF-09, RN-21, ADR 0028 | `e2e/fiscal-cuits.spec.ts` |

## Verificación
- Comandos: `make test`, `make lint` y `make test-e2e` (cambia la pantalla de Configuración).
- Manual (opcional, lo hace el agente con `make dev`): cargar el par sembrado y ver la alerta. No se le pide al Dueño.
- [Persona]: no aplica. La homologación real es T-PC3-10.

## Decisiones
- **ADR 0037 «ARCA: WSAA, certificados y TA»:**
  - `POS_ARCA` (h9);
  - firma CMS propia con la biblioteca estándar, porque no hay librería en el stack. Alternativas descartadas: `go.mozilla.org/pkcs7`/`smallstep/pkcs7` (dependencia nueva) y `openssl` externo (proceso frágil, la clave sale a disco o a una tubería);
  - AAD, margen de 10 min y candado por CUIT;
  - TA en `ta_cifrado` solo para `wsfe` (h10);
  - alerta ≤30 días (h4) y auditoría con `AccionConfiguracionCambiada` (h6);
  - solo dígito verificador del CUIT (h11) y tope con vigencia de RF-09 diferido a T-PC3-09 (h3); TA atado a entorno y huella; RF-09 parcial.

  Se actualizan las secciones Stack y Red de `CLAUDE.md`.
- Propuestas al documento maestro: ninguna. Al cerrar se sugieren CP nuevos para el TA y la alerta (h8), sin editar el maestro.
- Dependencias nuevas: ninguna.

## Revisores previstos
revisor-alcance, revisor-fiscal, revisor-seguridad, revisor-datos, revisor-pruebas (riesgo alto: cripto, secretos y migración) y verificador. Revisor-caja liviano: solo la pantalla de Configuración, sin teclas nuevas.

## Fuera de alcance
- WSFEv1 (T-PC3-02), la cola por CUIT y punto de venta (T-PC3-03), la política y la tecla `C` (T-PC3-04) y `CUIT_RUBRO` (T-PC3-05).
- `TOPE_MONOTRIBUTO` con vigencia (T-PC3-09), lo facturado y la recategorización (RF-11/RF-70).
- `InvalidarTA(cuit)` ante hora desfasada (T-PC3-02).
- El aviso en Cierre Z y Salud (RF-75, PC-4).
- Generar la clave y el CSR desde el sistema (a `docs/ideas.md`). PKCS#12.

## Riesgos
- **Firma CMS hecha a mano** (alto): la mitiga verificar con `asn1`, con la clave pública y con `openssl` si está. Si WSAA de homologación la rechaza en T-PC3-10, se reabre el ADR.
- **AAD mal armado:** los secretos no se pueden descifrar. Lo cubre `TestSecretosCifradosConAAD`, con el AAD en constantes.
- **`alreadyAuthenticated` tras perder el TA** (base restaurada, o TA emitido y no guardado): sin TA no se recupera hasta que vence el anterior (≤12 h). Mensaje claro, sin reintentos.
- **Clave privada en errores o logs:** `registro.Secreto`, sin `%v` de las credenciales, y lo verifica una prueba que captura `slog`.
- **Alcance:** no adelantar WSFE, topes ni avisos de PC-4.

# 0037 — ARCA: WSAA, certificados y TA (firma CMS propia, sin dependencias nuevas)

- Estado: aceptada (2026-12-11). Pendiente de confirmar en T-PC3-10 (homologación real): el riesgo de `signingTime` (ver Consecuencias).
- Tarea: T-PC3-01
- Requisitos: RF-09 (parcial: sin tope con vigencia, que va a T-PC3-09), RNF-04, RNF-15, RN-21

## Contexto
RF-09 pide datos completos del CUIT monotributista, certificado y clave privada cifrados, alerta de vencimiento a 30 días y un Ticket de Acceso (TA) de WSAA cacheado. Para pedir el TA hay que armar un TRA (XML), firmarlo como CMS/PKCS#7 `SignedData` con el certificado y la clave del CUIT y enviarlo a `LoginCms`. El stack de CLAUDE.md no incluye librería de ARCA ni de PKCS#7, y la biblioteca estándar de Go no tiene un generador de CMS.

Se necesita decidir: cómo se firma el CMS, cómo se elige el entorno de ARCA, dónde se guarda el TA, cómo se audita el cambio de datos y cómo se garantizan los datos del CUIT en la base (`cuit_monotributo`, migración 0013, sin columnas nuevas).

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Firma CMS propia con `crypto` y `encoding/asn1` de la biblioteca estándar, y WSAA con `net/http` | Sin dependencias nuevas; el código es chico (un solo tipo de firma: SignedData con un firmante RSA-SHA256); se prueba contra `openssl cms -verify` y contra la clave pública | Código criptográfico propio: hay que probarlo bien y reabrirlo si ARCA cambia algo |
| B. Librería PKCS#7 (`go.mozilla.org/pkcs7` o `smallstep/pkcs7`) | Menos código propio | Dependencia nueva que exige aprobación del Dueño y mantenimiento de terceros; no es fácil de auditar |
| C. `openssl cms` como proceso externo | Firma probada por años | Proceso frágil en Mint; la clave sale a disco o a una tubería; depende de un binario que el local no tiene garantizado |

## Decisión
**Opción A.** Lo que se decide en esta tarea:

1. **Firma y transporte.** Paquete `fiscal/adaptadores/wsaa` con `cms.go` (SignedData propio) y `cliente.go` (`net/http`, timeout configurable). Las pruebas verifican la estructura contra `openssl cms -verify` cuando `openssl` existe; en CI, si falta, la prueba falla (no se saltea).
2. **Puerto y falso.** `dominio.WSAA.LoginCms(ctx, Credencial, servicio, traXML) (TA, error)`. El adaptador falso (`adaptadores/falso/wsaa.go`) cuenta las llamadas y simula fallas.
3. **Entorno con `POS_ARCA`.** Valores: `homologacion` (por defecto), `produccion` o `falso`. Cualquier otro valor corta el arranque. Se lee en `cmd/server/arca.go` (no en `shared/config`, porque `config_test.go` compara el `Config` completo). Las pruebas y `make dev` fijan `POS_ARCA=falso`; el guardarraíl `sin_arca_real_test.go` prohíbe que una prueba nombre `afip.gov.ar` o `arca.gob.ar`.
4. **TA cifrado en la base.** Un TA por CUIT para el servicio `wsfe`, en `cuit_monotributo.ta_cifrado`, con AES-256-GCM (clave de datos) y AAD `fiscal.ta:cuit=<c>:servicio=wsfe`. El JSON cifrado es `{entorno, huella, token, sign, generado, vence}`; `huella` es el SHA-256 del certificado. Guardarlo en la base cumple el pedido de cache: sobrevive al reinicio y no queda en claro en disco.
   - Entorno distinto: el TA se descarta y se renueva.
   - Misma `huella` y mismo entorno: se usa mientras `ahora < vence - 10 min`.
   - Huella distinta: se intenta renovar sin borrar el guardado; si WSAA responde `alreadyAuthenticated` o no hay red, se usa hasta `vence`.
   - Un candado por CUIT (mapa de `sync.Mutex`, como `limite_mp.go`) evita dos `LoginCms` en paralelo.
   - Sin internet y sin TA vigente: `ErrWSAANoDisponible`; la caja no se toca.
5. **Certificado y clave.** Cifrados con AAD `fiscal.cert:cuit=<c>` y `fiscal.clave:cuit=<c>`. Se carga solo PEM, la clave RSA sin frase, y se valida que el par coincida y que el CUIT del `serialNumber` sea el mismo. La alerta es de 30 días o menos (incluido el día 30); la pantalla y la API nunca devuelven PEM ni TA.
6. **Auditoría con la acción existente.** Los cambios de datos fiscales y la carga de certificado usan `auditoria.AccionConfiguracionCambiada` sobre la entidad `cuit_monotributo`, con PIN del Dueño, y distinguen el caso con el campo `accion` del detalle (`datos_fiscales` o `certificado_cargado`, con `huella_sha256`, `vence` y si reemplazó uno anterior). No se crean acciones nuevas porque:
   - es el mismo patrón que usa `pagos` para la configuración de cuentas (ADR 0029), y la lista de acciones de `auditoria` queda igual;
   - RN-21 pide auditar el cambio de configuración, y el detalle ya alcanza para distinguir el caso;
   - una acción nueva por cada pantalla multiplica los filtros de la pantalla de auditoría sin que el Dueño lo haya pedido.
   - Consecuencia: para listar solo certificados hay que filtrar por `detalle.accion`. Si el Dueño pide una vista dedicada, se agregan acciones en otra tarea.
7. **Base.** Migración `0018_cuit_fiscal.sql`, solo triggers sobre `cuit_monotributo` (sin columnas nuevas): `punto_venta` entre 1 y 99999 o NULL; `cert_cifrado`, `clave_privada_cifrada` y `cert_vence` los tres NULL o los tres presentes; los secretos con prefijo `v1:` (nunca PEM en claro); `cert_vence` en formato UTC; `ta_cifrado` solo con certificado. `TOPE_MONOTRIBUTO` no se toca. La migración 0013 no se edita: se verifica por sha256.
8. **Hora.** El TRA se arma con fechas en hora de Buenos Aires (`shared/reloj`). Un fault de hora desfasada da el mensaje «La hora de la PC no está bien. Revisá la sincronización (NTP).» y no se reintenta.

## Consecuencias
- **Riesgo de `signingTime` (alto, a confirmar en T-PC3-10).** La firma actual incluye solo los atributos `contentType` y `messageDigest`; no incluye `signingTime`. No se verificó contra la documentación de ARCA que el WSAA lo acepte sin ese atributo, y no está confirmado con una prueba contra el WSAA real. Se confirma con la homologación real en T-PC3-10. Si lo rechaza, se reabre esta decisión y se agrega el atributo (cambio chico, en `cms.go`).
- `InvalidarTA(cuit)` no existe en el puerto. Es una necesidad futura de T-PC3-02 (hora desfasada), no de esta tarea.
- El TA de respaldo en memoria no compara la huella tras reemplazar el certificado con ARCA caída (menor, anotado para T-PC3-02).
- Cambios en `CLAUDE.md`: sí. Stack (WSAA, firma CMS propia, `POS_ARCA`) y Red (WSAA solo al probar la conexión o pedir un TA). Se regeneran los adaptadores con `python3 scripts/agentes/generar.py`.
- Sin dependencias nuevas en `go.mod` ni en el lock.
- Fuera de esta decisión: el tope con vigencia (RF-09, T-PC3-09), la recategorización y el aviso en Cierre Z y Salud (RF-75, PC-4).

## Cómo se revierte
- Código: quitar el adaptador `wsaa` y dejar solo `falso` (el puerto no cambia). En la base, los datos de certificado se borran con una migración nueva hacia adelante (la de 0018 no se edita) que quite los triggers y anule `ta_cifrado`; las filas de auditoría no se borran.
- Si el WSAA real rechaza la firma: reabrir esta decisión con la respuesta de ARCA y corregir `cms.go`; las credenciales y certificados no cambian.
- Si una actualización sale mal: restaurar el backup previo (RF-74).

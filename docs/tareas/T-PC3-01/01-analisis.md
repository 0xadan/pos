# Análisis — T-PC3-01 CUITs, certificados y WSAA

## Tarea (del plan)
> Datos completos de `CUIT_MONOTRIBUTO`, certificado y clave privada cifrados, alerta de vencimiento a 30 días, TA de WSAA cacheado en disco (RF-09).
> *Acepta:* el TA se reutiliza hasta que vence; un certificado que vence en 29 días genera alerta.

Marcas: ninguna ([Persona]/[Bloquea] no aplican; T-PC2-08 cuenta como hecha).

## En alcance
| ID | Qué pide (resumen) | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-09 | Administrar CUITs: certificado, punto de venta, categoría, tope anual con vigencia, vencimiento de certificado | total, salvo el tope con vigencia (hueco 3) |
| RNF-04 | Certificados y claves cifrados con la clave de datos (AES-256-GCM); nunca secretos en logs | total: cert y clave privada cifrados; ni en logs ni en respuestas de la API |
| RNF-15 | NTP; WSAA rechaza tickets con hora desfasada; fechas UTC, a ARCA en America/Argentina/Buenos_Aires | el pedido de TA usa fechas en hora argentina; error claro ante hora desfasada |
| RN-21 | Cambio de configuración pide PIN del Dueño + auditoría | alta/edición de CUIT y carga/reemplazo de certificado: PIN + `LOG_AUDITORIA` (hueco 6) |
| 7.2 `CUIT_MONOTRIBUTO` | Campos: razon_social, domicilio, inicio_actividades, iibb, punto_venta, categoria, cert_cifrado, clave_privada_cifrada, cert_vence, ta_cifrado | la tabla ya existe (migración 0013, columnas nulas); falta poblarlas y exponerlas |
| 7.2 `TOPE_MONOTRIBUTO` | categoría, tope_anual_centavos, vigencia_desde | solo si se decide (hueco 3); el cálculo de facturado es RF-11 (otra tarea) |
| 7.x flujo de facturación (línea 1020) | "Obtiene el TA cacheado de WSAA (renueva si venció)" | total: proveedor de TA por CUIT |
| 10.1/riesgos (l. 1963) | "Certificados vencidos: se frena la facturación. Alerta 30 días antes, visible en el cierre" | el cálculo de alerta sí; el aviso en el Cierre Z y la pantalla de Salud son RF-75 (PC-4) |
| Pantalla "Fiscal" (l. 2122) | CUITs, certificados, topes, rubros… (PC-3) | solo la parte CUITs/certificados; ubicación en hueco 5 |

### Escenarios de la etapa en curso
- Ningún escenario `@PC-3` pertenece a esta tarea: HU-08 (facturación por CUIT/rubro/DNI) es T-PC3-04/05 y HU-21 (tope, recategorización) es T-PC3-0x/RF-70. La tarea se verifica con el *Acepta* y pruebas propias que citan `RF-09`.

### Casos de prueba del criterio *Acepta*
- No hay CP numerado en el maestro para el TA ni para la alerta (CP-23/24 son de T-PC3-02/03). Hay que definir pruebas propias citando RF-09 (hueco 8):
  - TA vigente en disco: segunda solicitud no llama a WSAA (contador del WSAA falso = 1).
  - TA vencido o por vencer: se renueva y se reemplaza el cacheado.
  - Certificado que vence en 29 días: alerta; en 31: sin alerta; borde 30 (hueco 4).
  - Reinicio del proceso: el TA se lee del disco sin renovar.
  - Cert/clave nunca aparecen en texto plano en la base, API ni logs.

### Reglas de CLAUDE.md que aplican
- Secretos: AES-256-GCM con la clave de datos, AAD por propósito/CUIT (patrón del token MP: `pagos.mp_token:cuenta=<id>`); nunca en repo ni logs.
- Idempotencia/ARCA: un TA válido por CUIT (y servicio `wsfe`); renovar con candado por CUIT para no pedir dos TA en paralelo (WSAA rechaza si ya hay uno vigente).
- Pruebas: nunca ARCA producción ni certificados reales; WSAA falso o `httptest`; certificados de prueba generados en el test. Puerto + adaptador real + falso (hexagonal; `fiscal` no importa adaptadores).
- Auditoría RN-21 y PIN; tablas de registro de solo agregado (`cuit_monotributo` no se borra: baja lógica ya implementada).
- Fechas UTC en base; migraciones solo hacia adelante (nunca editar 0013; la nueva es 0018).
- Offline: el cache de TA permite operar hasta que vence; sin internet no se renueva (sin degradar el resto de la caja).
- Interfaz gráfica (ADR 0028): operable con mouse/táctil; ayuda y `CHANGELOG` actualizados; toda función expuesta por API.
- Red: agregar ARCA/WSAA a la lista de consultas externas de CLAUDE.md (hueco 9).

## Fuera de alcance (y quién lo hace)
- Cliente WSFEv1 (`FECompUltimoAutorizado`, `FECAESolicitar`, `FECompConsultar`, `FEParamGetCondicionIvaReceptor`) → T-PC3-02.
- Cola por CUIT+PV e idempotencia → T-PC3-03. Política de facturación, tecla `C` → T-PC3-04.
- `CUIT_RUBRO` y validaciones al abrir el cobro → T-PC3-05 (la tabla CUIT_RUBRO no se toca acá).
- Calcular facturado/alertas 80/95% y proyección, recategorización → RF-11/RF-70 (tareas siguientes de PC-3).
- Aviso de certificado por vencer en Cierre Z y pantalla de Salud, RF-75 → PC-4 (acá solo el dato y la alerta en Configuración/Fiscal).
- Certificados de producción y homologación completa → T-PC3-10 (Persona).

## Dependencias
- Usa: T-PC1-07 (cifrador y clave de datos), T-PC1-23/24 (`cuit_monotributo`, `/api/cuits`, `Cuits.svelte`; hoy solo expone cuit y razón social), `shared/cuit`, `shared/reloj`, `shared/auditoria`, `shared/configuracion` (PIN), ADR 0029 como patrón de secreto por cuenta.
- Hoy `backend/internal/fiscal` solo tiene `doc.go`; los datos de CUIT viven en `pagos` (`DatosCuitMonotributo`). El plan de arquitectura debe decidir dónde vive el CUIT ampliado (hueco 7).
- Deja preparado para T-PC3-02: puerto `ObtenerTA(cuit, servicio)` y datos del CUIT (punto de venta, categoría).

## Huecos y preguntas (modo autónomo: se toma la recomendación)
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | Carga del certificado: ¿el Dueño pega/sube el `.crt` y la `.key` ya generados, o el sistema genera clave y CSR? El maestro no lo define | a) subir `.crt` + `.key` (PEM) b) el sistema genera la clave y entrega el CSR; luego se sube el `.crt` c) ambas | a) como mínimo; validar que el par coincide, lee `NotAfter` y llena `cert_vence`. b) a ideas | no |
| 2 | Formato y validación: ¿PEM solamente? ¿clave con passphrase? | a) PEM sin passphrase b) también PKCS#12 | a); rechazar clave cifrada con mensaje claro | no |
| 3 | "Tope anual con vigencia" (RF-09): ¿entra acá la tabla `TOPE_MONOTRIBUTO` y su ABM, o solo categoría? Los topes son necesarios para RF-11 | a) migración + lectura/ABM mínimo con vigencia ahora b) solo `categoria` ahora; topes en la tarea de RF-11 | b) más conservador: guardar categoría y dejar topes a RF-11/RF-70; documentarlo | no (el Acepta no lo pide) |
| 4 | Umbral exacto de la alerta: "30 días antes"; borde de 30 y qué es "días" | a) alerta si faltan ≤ 30 días (29 sí, 30 sí, 31 no) b) < 30 | a); días enteros contando al día argentino; vencido = alerta crítica y facturación frenada (T-PC3-02+) | no |
| 5 | ¿Dónde se muestra la alerta ahora, sin RF-75? | a) etiqueta en la lista de CUITs de Configuración + endpoint de estado b) además aviso al abrir caja | a); el aviso en Cierre Z/Salud queda para PC-4 | no |
| 6 | PIN/auditoría: ¿cargar o reemplazar certificado es "cambio de configuración" (PIN + auditoría)? Acciones nuevas | a) sí: `CUIT_CERT_CARGADO` / `CUIT_MODIFICADO` con PIN b) sin PIN | a); el detalle nunca incluye el contenido del cert ni de la clave, solo huella y vencimiento | no |
| 7 | Ubicación del código: ampliar el CUIT en `pagos` o llevarlo a `fiscal` | a) `fiscal` dueño de certificados/TA y `pagos` conserva su CUIT mínimo, vía puerto b) todo en `pagos` | a), sin romper `/api/cuits` existente | no |
| 8 | Sin CP numerado para TA/alerta | a) pruebas propias citando RF-09 b) proponer CP nuevo al Dueño | a); sugerir CP al cierre, sin editar el maestro | no |
| 9 | CLAUDE.md "Red" no menciona ARCA; WSAA es consulta externa nueva, y el modelo no tiene entorno (homologación/producción) por CUIT | a) variable `POS_ARCA` (`homologacion` por defecto, `produccion`, `falso`) + ADR b) campo en BD | a); por defecto homologación y nunca producción en pruebas; requiere ADR y actualizar CLAUDE.md | no, pero ADR antes de cerrar |
| 10 | Cache del TA: la columna `ta_cifrado` es un solo valor por CUIT, pero el TA es por servicio (`wsfe`) | a) usar `ta_cifrado` solo para `wsfe` b) tabla/archivo por servicio | a) (único servicio previsto); el "en disco" del plan se cumple con la base cifrada, que persiste; margen de renovación (p. ej. 10 min antes) | no |
| 11 | Validar CUIT con prefijos para facturar (nota en `shared/cuit`) | a) mantener solo dígito verificador b) exigir 20/23/24/27 (monotributo persona) | a) y registrar la decisión | no |
| 12 | Alta/edición de CUIT existente: ¿se puede editar punto de venta y categoría con ventas facturadas? | a) permitir, sin tocar comprobantes ya emitidos b) bloquear | a) hoy no hay comprobantes; reevaluar en T-PC3-03 | no |

Bloqueantes: ninguno. Todas las recomendaciones son conservadoras y no cambian el maestro.

## Riesgos
- Cripto y migración (riesgo alto): AAD mal armado impide descifrar; la clave privada no debe viajar por la API ni quedar en logs de errores.
- El TA tiene vida de ~12 h y WSAA rechaza un segundo pedido mientras haya uno vigente: sin candado por CUIT habría fallas intermitentes.
- Hora del sistema desfasada (RNF-15): WSAA falla; mostrar mensaje claro, sin reintentos a ciegas.
- Alcance: no adelantar WSFEv1 ni topes (RF-11) ni avisos PC-4.

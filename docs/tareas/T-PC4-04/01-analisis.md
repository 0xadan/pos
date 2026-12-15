# Análisis — T-PC4-04 Resumen diario y avisos de salud (modo backend)

## Tarea (del plan)
> RF-58 y RF-75. *Acepta:* escenarios «Aviso de backup fallido» y «Resumen diario por WhatsApp» de HU-19 (`@PC-4`).

Marcas: ninguna. Tiene parte de backend; la pantalla («Salud del sistema», aviso al abrir caja, botón «Enviar resumen») va diferida.

## En alcance
| ID | Qué pide | Parte de esta tarea |
| :--- | :--- | :--- |
| RF-75 | Avisos de salud en pantalla y en el Cierre Z: backup fallido, disco casi lleno, certificado ARCA por vencer, comprobantes `PendienteCAE` | Backend: calcular los 4 avisos, exponerlos por API y sumarlos al resultado del Cierre Z |
| RF-58 | Resumen diario al Dueño al cierre: ventas por medio, diferencia de caja, % de tope por CUIT, estado del backup, enviable por `wa.me` | Backend: armar el resumen (datos + texto) y el enlace `wa.me` |
| RF-20 / RN-22 | Cierre Z: esperado, contado, diferencia; ventas por medio/cuenta | Solo lectura: de ahí salen medios y diferencia |
| RN-07 / CP-19 | Backup al Z; Drive en cola | Solo lectura: estado del backup/subida (`backup`, `backup_subida`: CREADO/FALLIDO/SIN_FRASE; ERROR/PENDIENTE) |
| RN-02 / RF-11 | % de tope por CUIT (alerta 80/95) | Solo lectura: reutilizar `fiscal/servicio` (`ResumenTopes`/`SugerenciaTope`, `PorcentajePB`) |
| RN-19 / 7.4 | `PendienteCAE`; alerta a más de 24 h (`AlertaPendienteCAE`) | Solo lectura: `fiscal` `Pendientes()` ya existe |

### Escenarios de la etapa en curso
- `@PC-4` HU-19 «Aviso de backup fallido»: al abrir la caja se ve «El último backup no se subió a Drive» y figura en el próximo Cierre Z. Backend: aviso en el endpoint de salud y en el resultado del Z. (Lo de «abrir la caja» visible = pantalla diferida.)
- `@PC-4` HU-19 «Resumen diario por WhatsApp»: tras el Cierre Z, «Enviar resumen» abre `wa.me` con medios, diferencia, % de tope y backup. Backend: endpoint que devuelve resumen + URL. (El botón = pantalla diferida.)

### Casos de prueba
- CP-19 (parcial): estado del backup/subida tras el Z (pendiente/error/subido). CP-09: % de tope al 80 % aparece en el resumen. Sin Drive conectado y sin error de creación no hay aviso de Drive.

### Reglas de CLAUDE.md que aplican
- Centavos int64 y puntos básicos; sin float en importes ni %. Fechas UTC, texto en America/Argentina/Buenos_Aires.
- Offline primero: nada de red (disco, certs, backups, topes se leen de la base/FS local). Hexagonal: disco como puerto con adaptador falso si hace falta.
- El backup nunca dentro de la transacción del Z: el aviso se lee después (el Z ya hace `crearBackup` post-commit; el aviso del Z debe contemplar que la subida aún está PENDIENTE).
- Los avisos y el resumen son solo lectura: no auditan ni piden PIN (no son acciones RN-21). `wa.me`: sin secretos en el texto; el enlace lo abre la pantalla (el backend no envía nada).
- Ayuda `H` y CHANGELOG; cambio visible anotado. Pantalla en `FRONTEND-PENDIENTE.md`.

## Fuera de alcance
- Pantalla «Salud del sistema», aviso al abrir la caja, botón «Enviar resumen», impreso del Z con avisos si requiere maquetado nuevo → pantalla diferida (modo frontend).
- Informe de aperturas de cajón y anulaciones (RF-76) → T-PC4-05. Notas del turno (RF-91) → T-PC4-08.
- Tablero del Dueño en celular (RF-79) → AND-3. Envío automático por WhatsApp API: no existe; solo enlace `wa.me`.
- Cambios al documento maestro: ninguno (ver huecos).

## Dependencias
- Usa: T-PC4-01/03 y Drive (ADR 0051, `backups/servicio`), Z (`contabilidad/servicio/cierres.go`), topes (ADR 0046), contingencia (ADR 0045), certificados (`CertVence` en `CuitFiscal`, ADR 0037), clientes `wa.me` (ADR 0016, para el formato del enlace).
- Disco casi lleno: no existe nada en el código (hay que escribirlo). Config de umbrales: no existe (`features.json` tiene `monotributo_alerta_pct`, no avisos de salud).

## Huecos y preguntas
| # | Pregunta | Opciones | Recomendación | ¿Bloquea? |
| :--- | :--- | :--- | :--- | :--- |
| 1 | Umbral de «disco casi lleno» | a) libre < 10 % de la partición de datos b) < 5 GB c) ambos (lo que primero ocurra) | a) 10 %; configurable en `config/salud.json` (nuevo, con defecto) | no |
| 2 | Días para «certificado por vencer» | a) 30 b) 15 c) 60 | a) 30 días; vencido = aviso rojo | no |
| 3 | Qué es «backup fallido» | a) último backup FALLIDO/SIN_FRASE o subida en ERROR (con Drive conectado) b) además PENDIENTE de más de N h | a); PENDIENTE reciente (Z de hoy) no alerta; con Drive desconectado no hay aviso de Drive, solo FALLIDO/SIN_FRASE local | no |
| 4 | Umbral de `PendienteCAE` | a) alertar con cualquiera b) solo con más de 24 h (`AlertaPendienteCAE`) | b) coherente con 7.4/RN-19; el aviso muestra la cantidad | no |
| 5 | Dónde va el aviso del Cierre Z | a) campo `Avisos` en `ResultadoCierreZ` y en `PreviaZ` b) también en el impreso del Z | a) sí; b) imprimir una línea por aviso solo si ya hay una sección de avisos (los golden del Z cambian: decidirlo en el plan). El aviso de backup en el Z se calcula con el backup del Z previo (el actual aún no se subió) | no |
| 6 | Formato del texto `wa.me` | a) texto plano multilínea codificado en la URL, sin teléfono: `https://wa.me/?text=` b) con teléfono del Dueño (config nueva) | a) como el de deudores (ADR 0016); sin teléfono porque no hay dato en `config/comercio.json`. Importes en pesos con coma, % con 1 decimal. Sin datos de clientes. | no |
| 7 | Resumen: ¿del turno recién cerrado o del día (varios turnos)? RF-58 dice «al cierre» | a) del turno cerrado b) del día calendario BA sumando turnos | a) el Z cerrado (único dato disponible por turno); acepta `turno_id` para reimprimir/reenviar un Z pasado | no |
| 8 | % de tope en el resumen | a) todos los CUIT activos con tope vigente b) solo los con facturación | a); CUIT sin tope: «sin tope cargado». Cuenta facturado oficial (sin `PendienteCAE`), como la pantalla | no |
| 9 | ¿«Aviso en pantalla» exige endpoint propio? | a) `GET /api/salud/avisos` (todos) b) incluirlos en un endpoint existente | a); lista de `{codigo, nivel, texto, datos}` con códigos estables | no |

## Riesgos
- Cambiar `ResultadoCierreZ`/impreso rompe golden y pruebas de cierre existentes.
- Medir el disco depende del SO (`syscall.Statfs`): aislarlo detrás de un puerto para probarlo con falso.
- Estados de backup en el momento del Z: la subida del backup del mismo Z nace después del commit; evitar falsos avisos.
- El `ESTADO.md` pide plan con contrato de API (arquitecto + qa) antes de programar.

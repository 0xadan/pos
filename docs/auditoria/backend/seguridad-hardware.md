# Auditoría backend: seguridad (L) y hardware (J)

- Base: `frontend/desde-cero`, commit `ecad1889` más los cambios sin commitear. 2026-12-26.
- Método: lectura de `shared` (cifrado, usuarios, sesión, permisos, registro, servidor, web, configuración), las rutas HTTP que escriben, `hardware`, el SVG de modelos, la cola de carteles y los scripts. Pruebas puntuales: `go test` de `hardware` y de los paquetes de seguridad de `shared`.
- Rutas relativas a `backend/`, salvo las que empiezan con `scripts/` o `docs/`.

No encontré nada crítico ni alto. No vi secretos en el repositorio ni en los registros revisados. **Hay pruebas en rojo** en el código ya commiteado (SEG-02 y HW-01).

## Hallazgos

### SEG-01 — Reimprimir el comprobante de un cobro de cuenta no queda auditado
- Gravedad: Medio. Por la escala es una acción sensible sin auditoría (podría ser Alto). Lo bajo porque no mueve plata y el papel sale marcado como reimpresión.
- Módulo y archivos: `internal/contabilidad/servicio/cobro_detalle.go:99-113`; ruta `POST /api/clientes/{id}/pagos/{pago_id}/imprimir` (`internal/contabilidad/adaptadores/http/clientes.go:712`).
- Regla que rompe: RN-21, «Reimpresión de ticket o de cierre: sin PIN, con auditoría».
- Qué pasa: cualquier cajero puede sacar de nuevo, las veces que quiera, el comprobante de un cobro (con su factura). No queda quién ni cuándo. El ticket de venta (`TICKET_REIMPRESO`) y el cierre (`CIERRE_REIMPRESO`) sí quedan.
- Cómo se comprobó: lectura de la cadena completa: ruta, `ReimprimirCobroCC`, `pedirImpresionCobro` (`:32`), que solo publica en el outbox. No hay ningún `Registrar` en el camino. No encontré ADR ni tarea que lo decida así.
- Arreglo sugerido: auditar en la misma transacción, como `pos/servicio/reimpresion.go`.
- Esfuerzo: S

### SEG-02 — Cinco pruebas de seguridad y configuración quedaron en rojo después del «PIN una sola vez»
- Gravedad: Bajo (las pruebas están atrasadas; el programa hace lo que dice ADR 0133).
- Módulo y archivos: `internal/shared/usuarios/http_test.go:218-222` y `:299` (`TestHTTPUsuarios_AltaErrores`, `TestHTTPUsuarios_BajaYPIN`); `internal/shared/configuracion/aviso_retiro_test.go:150` (`TestAvisoRetiro_GuardarOtraLlaveNoLoPierde`).
- Regla que rompe: «`make test` tiene que pasar antes de cerrar una tarea».
- Qué pasa: son 3 pruebas (con varias comprobaciones caídas). Las de usuarios esperan «falta el PIN» después de un PIN bueno. Desde T-NUE-146 el Dueño queda verificado y el pedido pasa (201 o 204). La de aviso de retiro falla en la huella; la causa probable es la misma (el guardado con PIN verifica al Dueño y la huella siguiente ya es la completa).
- Cómo se comprobó: prueba que falla (`go test ./internal/shared/{usuarios,configuracion}/`).
- Arreglo sugerido: actualizar las pruebas (olvidar la verificación antes de pedir sin PIN). Revisar que sigan probando el rechazo. Correr la suite entera: puede haber más en otros paquetes.
- Esfuerzo: S

### HW-01 — La prueba del renglón de oferta del ticket falla
- Gravedad: Bajo
- Módulo y archivos: `internal/hardware/dominio/ticket_oferta_test.go:14-16`; `internal/hardware/dominio/ticket.go` (`renglonesOferta`).
- Regla que rompe: `make test` en verde.
- Qué pasa: el título «Oferta: 2 Pepsi 1,5 L por $3.500 (2 veces)» con importe -$1.000,00 se parte en «… por» y «$3.500 (2 veces)». La prueba espera «… por $3.500» en el primer renglón, pero ahí entran 31 letras y ese texto tiene 32. Lo impreso está bien: no se corta nada. La expectativa está mal.
- Cómo se comprobó: prueba que falla (`go test ./internal/hardware/...`).
- Arreglo sugerido: corregir lo que espera la prueba.
- Esfuerzo: S

### SEG-03 — Los intentos contra el PIN del Dueño desde «emparejar» no se le cuentan al cajero
- Gravedad: Bajo
- Módulo y archivos: `internal/shared/sesion/http.go:81` (ruta pública), `internal/shared/sesion/servicio.go:93`, `internal/shared/usuarios/servicio.go:364`.
- Regla que rompe: ADR 0087 («con un cajero operando, los errores cuentan contra él»).
- Qué pasa: `POST /api/sesion/emparejar` no lleva sesión, así que no hay operador. Los errores se anotan al Dueño, aunque en la caja esté un cajero. Con un pedido armado a mano puede probar 5 PIN cada 5 minutos sin bloquearse él, la auditoría dice «Dueño», y de paso deja bloqueado al Dueño. Elegir «Dueño» en la pantalla de operador también cuenta contra el Dueño (`usuarios/operador.go`, `CambiarOperador`): es el ingreso normal.
- Cómo se comprobó: lectura de la cadena. Por qué importa poco: hace falta saber armar pedidos en la PC, y son unos 60 intentos por hora.
- Arreglo sugerido: si el dispositivo de la cookie tiene un cajero operando, contar contra él; o espera creciente para el Dueño.
- Esfuerzo: S

## Seguimiento de la auditoría del 2026-12-22

| Id | Estado | Evidencia |
| :-- | :-- | :-- |
| M7 (costo sin impuestos al Cajero) | Corregido | `shared/permisos/filtro.go:13-19` suma `costo_neto_centavos` y `costo_impuestos_ids`. Repasé las demás claves de costo: salen solo por rutas vedadas, o se omiten (mermas) |
| M9 (carrera del bloqueo por PIN) | Corregido | `shared/usuarios/bloqueo.go`, `verificarPIN` relee el bloqueo también con PIN correcto; hay `TestBloqueo_PINCorrectoEnParaleloNoPasaElBloqueo` |
| B1 (auditoría de configuración anotaba al Dueño) | Corregido | `shared/configuracion/servicio.go`, `Guardar` usa `operador.ID` y el Dueño va en `autorizado_por` |
| B16 (5 s por impresión) | Sigue, sin medir | `hardware/adaptadores/usblp/impresora.go:20` |

## Revisado y bien

**L. Seguridad**
- AES-256-GCM: nonce aleatorio por cifrado, subclave por HKDF, versión `v1:`. AAD por secreto: token MP por cuenta, cert, clave y TA por CUIT (y servicio), clave de IA, secretos de Drive, clave de la frase. El backup usa AAD propios para datos y clave envuelta.
- Clave de datos: 32 bytes, `0600`, sin seguir enlaces, control de dueño y permisos, se publica sin pisar.
- Argon2id: PIN con pepper y sal, topes al leer el hash, comparación en tiempo constante, un cálculo por vez.
- Bloqueo: 5 fallos, 5 minutos; el cajero no lo limpia entrando con su PIN.
- PIN y frase por terminal sin eco y solo con TTY. `restablecer-pin.sh` no pasa secretos; pide la frase (3 intentos, auditados), levanta el bloqueo y audita `PIN_DUENO_RESTABLECIDO`. No hay ruta en la API.
- Filas de RN-21 que piden PIN: las rutas revisadas llaman a `RequierePIN` (directo o por adaptador): devoluciones, descuento, cajón, fiado y deuda inicial, anulación de cobro, cobro a mano del cajero, efectivo esperado, cuentas de cobro y MP, facturación automática, NC, factura de nuevo, contingencia fiscal, topes, facturado externo, usuarios y permisos, configuración y genéricos, impuestos de compra, copias, frase, Drive, restaurar, clave de IA, oferta bajo piso.
- «Solo el Dueño verificado» (stock, auditoría, categorización y asistente de IA) se controla en el servicio, no solo en la lista de vedadas.
- Permisos del cajero: lista vedada más lista permitida con prueba que obliga a clasificar cada ruta; filtro de costos en entrada y salida; el único cuerpo mayor a 64 KiB está en una ruta vedada.
- Sesión: token de 256 bits, en la base solo su SHA-256, cookie `pos_sesion` HttpOnly y SameSite=Strict; emparejar pide PIN siempre y corta el WebSocket anterior. `POST /api/dueno/pin` solo crea el primer PIN.
- Red: `tcp4` y solo `127.0.0.1`; Host y Origin exactos; CSP, `nosniff`, `frame-ancestors 'none'`.
- Logs: el filtro redacta por nombre de clave y en errores; `Secreto` se redacta solo. No vi PIN, token ni frase en las llamadas de registro que busqué.
- API: cuentas de cobro devuelve `tiene_token`; la IA, solo la fecha de la clave. No vi campos de salida con secretos.
- Scripts: carpetas `0700`, config y copias temporales `0600`/`0700`, release de `root`, sin `777`; `POS_ARCA` nunca pasa a producción solo.
- Repositorio: sin archivos de clave ni certificado, tampoco en el historial (búsqueda por nombre). Las cadenas con forma de secreto en pruebas son de mentira.

**J. Hardware**
- ESC/POS y PC858: los controles salen `?`, así que un nombre no puede meter comandos; QR solo ASCII y acotado; barras solo dígitos.
- Cajón: el pulso se reintenta solo si no salió ningún byte y se descarta a los 60 s; con PIN o permiso por `G`; PIN en la pantalla y en `prueba-impresora cajon`; auditado aun si el envío queda incierto.
- Ventana corta: eventos vencidos o ilegibles se descartan con aviso, sin quedar en error. No trabar la caja: apertura sin bloqueo, plazo y drenaje.
- Ticket espera el CAE como máximo 10 s, por evento y con tope propio.
- Etiquetas, informes y carteles: a pedido, sin pulso; la cola de carteles imprime fuera de la transacción y valida el PNG antes de decodificarlo.
- SVG de modelos: lista blanca de elementos y atributos, sin `&`, CDATA, DOCTYPE, enlaces ni `url(`; se guarda el re-serializado.
- `hardware/servicio` y `usblp` pasan sus pruebas; en `dominio` solo falla HW-01.

## Sospechas sin comprobar
- **Cartel o ticket muy largo y el plazo de 5 s (B16).** Un cartel de 4000 puntos son unos 50 cm de papel. Si tarda más de 5 s, queda «incierto»: el cartel vuelve a la cola y el ticket se reintenta, y puede salir repetido. Hay que medirlo con la impresora real.
- **Token de sesión sin vencimiento.** Vale hasta volver a emparejar. Con la PC sola y escuchando solo local, no lo veo como problema.

## Observaciones
- Después de prender la PC, quien esté opera como «Dueño sin verificar»: ve costos e informes y hace lo que no pide PIN (por ejemplo, aumento masivo o anular compras). Así está diseñado (RN-21, ADR 0133); para dejar la caja hay que pasar al cajero.
- `pos.service` no tiene endurecimiento de systemd (`UMask=0077`, `NoNewPrivileges`, `ProtectSystem`).
- Los modelos de cartel y etiqueta (subir, dar de baja, predeterminado) no piden PIN. No los tomé como «configuración» de RN-21.

## Para otros
- Pruebas: las de `shared/usuarios`, `sesion`, `configuracion` y `auditoria` y las de `hardware/servicio` tardan de 2 a 5 minutos por paquete en disco; correr con `tmp-rapido.sh`.
- Fiscal y datos: el permiso y la idempotencia de `transferencias-a-elegir` no los miré.

## No revisado
- No revisé una por una que cada fila de RN-21 «sin PIN» escriba su auditoría; miré reimpresiones, cajón, configuración, PIN y que no haya acciones declaradas sin uso.
- Los clientes de ARCA, Mercado Pago, Drive y Gemini, en cuanto a qué ponen en los errores (es de otros temas).
- `cmd/server/diagnostico.go`, `instalar.sh` corrido de verdad, `configurar-escritorio.sh`, `iniciar-caja.sh`, Tauri.
- El contenido de la factura y de los cierres impresos renglón por renglón, y los golden.
- La impresora y el cajón reales.

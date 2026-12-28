# Verificación de hallazgos del backend (2026-12-26)

Árbol: `frontend/desde-cero` tal cual (con cambios sin commitear). Rutas relativas a `backend/` salvo aviso.
Las pruebas «propias» (`zz_verif_test.go`) se escribieron en una copia fuera del repo (`/tmp/verif-36PC`). No se tocó el repo, salvo este archivo. No se corrieron las suites completas ni se habló con servicios reales.

## Tabla

| # | Punto | Resultado | Gravedad | Cómo |
| :-- | :-- | :-- | :-- | :-- |
| 1 | ARCA-01 receptor descartado bajo el tope | Confirmado (es a propósito en el backend; la pantalla promete otra cosa) | Alto | prueba del repo + cadena |
| 2 | `Alerta: !MasDe24h` en omitidos | Descartado: está bien | — | ADR 0045 y prueba del repo |
| 3 | FLU-02 «trabada hace más de 24 h» | Confirmado | Medio | prueba propia |
| 4a | REN-001 motivo de cada cobro, uno por uno | Confirmado, con alcance más chico en el Z | Medio | lectura |
| 4b | REN-002 se leen todos los cobros sin facturar | Confirmado | Medio | lectura |
| 5 | MP-1 «Facturar» no pregunta por devolución | Confirmado | Medio | prueba propia |
| 6 | Baja de cuenta con cobro abierto | Confirmado que deja; el cobro no se pierde | Bajo | prueba propia |
| 7 | Z-1 reloj que retrocede | Confirmado | Medio | prueba propia |
| 8 | BAK-01 frase sin comparar | Confirmado | Medio | prueba propia |
| 9 | Compra por pack $2.999,88 | La cuenta se confirma; como error se descarta (ADR 0022) | Bajo (falta el aviso) | prueba propia |
| 10 | SEG-01 reimpresión de cobro sin auditar | Confirmado | Bajo | lectura |
| 11 | IA-1 suma compras anuladas | Confirmado | Medio | prueba propia |
| 12 | Alta sin PIN da 201 | Es ADR 0133; prueba vieja. No se perdió el control | Bajo (prueba en rojo) | prueba del repo y propia |
| 13 | GO-01 88 logs sin filtro | Confirmado el hecho; ninguno expone secretos ni datos personales | Bajo | revisión de las 88 |

## Detalle

### 1. ARCA-01: confirmado, Alto
- `internal/pos/servicio/validacion_fiscal.go:153`: el receptor nuevo solo se toma si `exige || tope == 0`. Si no, se ignora, sin validar ni avisar.
- Cadena: apertura (nada en `venta.receptor_*`) → `fiscal/servicio/facturacion.go:233-240` arma la venta solo desde `venta.receptor_*` (no mira la ficha del cliente) → sin receptor, sale 99 / 0 / condición 5.
- `go test ./internal/pos/servicio -run TestAperturaCobro_Ronda1_P1` pasa y fija ese comportamiento. No armé una prueba hasta el CAE: el tramo final es la lectura citada.
- Pantalla: `frontend/src/components/ModalCobro.svelte:1164` muestra «Identificar cliente» siempre que hay comprobante, y en `:1515` escribe «Cliente: CUIT …».
- Por qué podría ser falso: ADR 0041 punto 14 lo decide y ADR 0104 lo mantiene para el mostrador. No es un bug del backend contra el ADR; es la pantalla la que deja cargar un dato que se tira.
- **Qué puede hacer hoy el cajero en una venta chica:** nada en el momento del cobro, ni con transferencia, QR, tarjeta ni con `C`.
  - Después, con PIN del Dueño: Nota de Crédito sin devolución (ADR 0093) y «Factura de nuevo» con el receptor corregido (ADR 0124 para un pago digital; ADR 0109 para la `C`, `nota_credito_cuenta.go`, `armarCDeNuevo` usa `conReceptor`). Quedan tres comprobantes.
  - Rodeo: cargarlo como fiado a un cliente y cobrar la cuenta (`Alt+W`); ahí el receptor o la ficha sí valen (ADR 0104). Cambia la operación.
  - «Reenviar» con receptor corregido sirve solo para una factura rechazada.
  - Tope en 0: el receptor se guardaría, pero la llave `arca_tope_consumidor_final_centavos` no es editable desde la pantalla (`shared/flags/catalogo.go`), y apagaría la exigencia de RN-09. No es una salida.

### 2. Omitidos: descartado
`internal/fiscal/servicio/contingencia.go:247`. ADR 0045 punto 8: la lista muestra 30 días y el indicador cuenta solo los de **menos** de 24 h. `TestFacturacionOmitidoCierre` (`contingencia_test.go:376-384`) lo comprueba en los dos sentidos. Las otras líneas miden otra cosa (demora de algo pendiente). Falta un comentario en esa línea.

### 3. FLU-02: confirmado, Medio
Prueba propia: un comprobante recién rechazado da `ContarAlertasCAE = 1` y el texto **«Hay 1 factura trabada hace más de 24 h.»** (`contabilidad/dominio/salud.go`, `AvisoPendienteCAE`). Además sale el aviso propio de rechazadas, así que el Dueño ve dos renglones por lo mismo. Por el mismo camino (`armarPendiente`) también cuentan en el acto `DETENIDA`, `SERIE_TRABADA` y `VENCIDO`.

### 4a. REN-001: confirmado, Medio (el informe decía Alto)
- Uno por uno: `planDelCierre` llama a `dudaDe` dentro del bucle (`pagos/servicio/facturas_cierre.go`, después de `configFacturacion`), y `completarMotivos` llama a `dudasDe` por cada `ARevisar` (`cobros_recibidos.go:880-896`). `VentaConOtroMonto` busca por cuenta y filtra la fecha después.
- Lo que acota y conviene saber: en el Z solo se calcula para cobros `Recibido`, sin `pago_id`, de cuentas con facturación prendida y posteriores a la activación. Los dudosos pasan a `ARevisar` y el Z siguiente no los recalcula. Los 8,3 s piden 90 cobros sueltos nuevos en un turno.
- La vista previa recalcula además hasta 200 `ARevisar` viejos; la lista, la primera página (200 o 500) más 200 viejos. Esas dos son lecturas, no frenan escrituras.
- No volví a medir tiempos.

### 4b. REN-002: confirmado, Medio (el informe decía Alto)
- `cobros_recibidos.go:225`: con la página llena se agregan **todos** los pendientes anteriores (`ListarPendientesAntesDe`, `limite` 0).
- `planDelCierre` pide `Recibido` con límite 0, incluidos los que ya tienen `pago_id`. No hay ventana de días.
- Quedan `Recibido` para siempre: cuentas con facturación apagada o anteriores a la activación, y los cobros integrados (QR, Point) que `AnotarCobroRecibidoIntegrado` une sin cambiar el estado (`adaptadores/sqlite/cobros_recibidos.go:740`). Los unidos a mano pasan a `ARevisar` (`:514`).
- Solo pasa en cuentas con «Ver los cobros». Crece con los meses; no afecta los primeros tiempos.

### 5. MP-1: confirmado, Medio
Prueba propia: `FacturarCobroAMano` sobre un `ARevisar` devuelve `nil` y publica `CobroRecibidoFacturacionPedida{manual:true}` sin consultar a Mercado Pago. El worker tampoco: `fiscal/servicio/facturacion_cobro.go:111`, `revisar := !p.Manual && …`. Solo frena si `monto_devuelto_centavos` ya estaba guardado.
Por qué podría ser falso: ADR 0114 punto 6 pide el control solo para la automática. CLAUDE.md dice «con toda la plata devuelta no se factura», sin distinguir.

### 6. Baja de cuenta con cobro abierto: confirmado, Bajo
- `pagos/servicio/servicio.go:648` (`cambiarEstadoCuenta`) no llama a `sinCobroAbierto`; `QuitarMP` sí.
- Prueba propia con QR esperando: la baja da `err=nil`. Después MP aprueba y la venta queda `Confirmada/Aprobado`, con su pago en la cuenta dada de baja.
- Segunda prueba, orden sin respuesta al crearla: baja, vuelve MP, se manda la orden (mismo intento), se paga y se confirma igual.
- El poller sigue porque `tokenDe` (`intentos.go:211`) no mira `activo`.
- Lo que sí cambia: el poller de cobros recibidos deja de leer la cuenta (`cobros_recibidos.go:614`), así que un pago tardío suelto no se vería ahí; y se apaga la facturación automática.
- No probé Point ni transferencia; leen el token del mismo modo.

### 7. Z-1: confirmado, Medio
Prueba propia: venta de $5.000 y después el reloj atrasa **30 segundos**: el esperado baja de 2.470.000 a 1.970.000 y el Z cierra sin error con 500.000 de «sobrante». El turno queda cerrado así.
- Alcanza con que el atraso sea mayor que el tiempo entre el cobro y el corte. Con 30 s de atraso quedan afuera solo los cobros cuya hora guardada es posterior al «ahora» corregido.
- En la práctica: poco frecuente. Hace falta que la PC ande adelantada y se corrija (vuelve internet, `set-ntp true` en `scripts/instalar.sh:157`) o que arranque con hora vieja (pila de la placa). `systemd-timesyncd` suele evitar volver muy atrás al reiniciar (no lo comprobé en la PC del local).
- Controles: el aviso `RELOJ_SIN_CONFIRMAR` (`contabilidad/dominio/salud.go:257`) y el renglón del diagnóstico (`ChequearReloj`). Ninguno frena el arranque, la venta ni el Z.

### 8. BAK-01: confirmado, Medio
Prueba propia: `crear-backup` carga la frase F; `actualizar-guardia` recibe F+«x» y responde `AUTORIZADO` y `LISTO`. `backups.Restaurar` de esa copia: con F da «la frase no abre el backup»; con F+«x» abre. `cmd/server/actualizacion.go` lee la frase una vez y no llama a `ClaveFrase.Coincide`.
Atenúa: la vuelta atrás automática usa lo tipeado, y las copias de los Cierres Z no se afectan.

### 9. Compra por pack: la cuenta es así, pero está decidido
- Prueba propia: unitario 8333, cantidad 36000, total **299988**.
- El Dueño ve «Total de la boleta $2.999,88» antes de guardar (`frontend/src/components/compras/FormCompra.svelte:829`, mismo cálculo en `lib/compra.ts:161`), y eso se guarda, también en la deuda de la agenda.
- ADR 0022 lo acepta textualmente («el total puede diferir unos centavos… se acepta y queda anotado en la pantalla»).
- Lo que queda: no encontré en la pantalla ningún texto que explique la diferencia, y el rótulo dice «de la boleta» aunque la boleta diga $3.000. Bajo.

### 10. SEG-01: confirmado, Bajo
`contabilidad/servicio/cobro_detalle.go:99-113` publica la impresión sin `Registrar`. La fila de RN-21 dice: «Reimpresión de ticket o de cierre | No (PIN) | Sí (auditoría)» (`docs/analisis-funcional.md`, tabla de RN-21).
Por qué podría ser falso: la fila nombra ticket y cierre, no «comprobante de cobro». Es defendible que sea un ticket. No mueve plata y sale marcado REIMPRESIÓN, por eso Bajo.

### 11. IA-1: confirmado, Medio
Prueba propia con una compra marcada `Anulada`: `compras_resumen` la cuenta (`cantidad: 2`, `total_centavos: 80000`) y `comparar_costos` la muestra primera como la más barata. `compras_ia/adaptadores/herramientas/compras.go` no mira `Anulada` y `ListarCompras` las trae. RF-65: «La compra anulada se sigue viendo, pero no suma».

### 12. Alta sin PIN: es el ADR 0133
`TestHTTPUsuarios_AltaErrores` y `_BajaYPIN` fallan porque un pedido anterior de la misma prueba ya usó el PIN bueno operando el Dueño, y queda verificado (`shared/usuarios/servicio.go`, final de `RequierePIN`; ADR 0133 punto 1). Prueba propia con un Cajero operando: con PIN 201; el pedido siguiente sin PIN da **409 `pin_requerido`**. El control sigue. Hay que actualizar las pruebas (hoy `make test` queda en rojo).

### 13. GO-01: confirmado, Bajo (el informe decía Medio)
Son 88 llamadas y no hay `slog.SetDefault` en producción (solo `fiscaltest`). Revisé las 88:
- Mercado Pago (`cliente.go`, `ordenes.go`, `pagos.go`, `point.go`): solo estado HTTP, código de error y cantidades. No registran el error crudo, la URL ni el cuerpo.
- WSAA: servicio y `faultcode`. Condiciones IVA: CUIT y código o tipo del error, a propósito sin el texto.
- `emision.go:250`: `rech.Error()` son solo códigos numéricos de ARCA, sin documento.
- CUIT del emisor (certificado, TA, condiciones): no es secreto, y el filtro tampoco lo taparía.
- EAN y fotos: código de barras, fuente, ruta y error; sin credenciales.
- El resto: ids y errores de base, disco o impresora.
- Ninguna registra token, frase, PIN, nombre del pagador ni documento de un cliente.
Lo que sí pasa: esas líneas ignoran formato y nivel configurados, y una llamada nueva con un error con secreto no tendría la red. Arreglo: `slog.SetDefault(logger)`.

## Sin borrar
La copia temporal `/tmp/verif-36PC` quedó: el modo automático tiene negado `rm -rf` y no lo rodeé. Solo tiene copia de `backend/` y `config/` con mis pruebas.

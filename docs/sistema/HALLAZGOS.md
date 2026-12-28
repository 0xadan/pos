# Hallazgos al documentar

Errores, código sin uso, duplicados y documentos que contradicen al código, vistos mientras se
documentaba. Nada de esto está corregido: lo decide el Dueño. Leelo antes de corregir algo, para
ver si ya está anotado. No es una auditoría: nadie salió a buscar errores.

Formato: gravedad, qué pasa, evidencia (archivo y función), tanda. Primero lo de plata y facturación.

## Plata y facturación

Nada todavía.

## Otros

- **Baja.** Columna sin uso: ningún código lee ni escribe `oferta.imagen_path`. Está en el documento maestro (7.2). Tanda 3.
- **Baja.** `.claude/rules/dinero.md` y `CLAUDE.md` dicen que el precio y el costo cambian solo por
  `cambiarPreciosTx`. No es exacto: `ModificarProducto`, `modificarAgrupadoTx` y `sumarAGrupoTx`
  (`backend/internal/catalogo/servicio/`) llaman directo a `guardar` o a `cambiarPreciosGrupoTx`. El resultado es
  correcto (historial, auditoría y grupo); la que no coincide es la regla escrita. Tanda 3.
- **Baja.** `PRODUCT.md` cita el documento maestro v3.19; el vigente es v3.42. Tanda 1.
- **Baja.** `docs/tareas/FIX-20261228-visual/ESTADO.md` dice «F3 (pruebas en rojo)», pero los cinco arreglos
  figuran hechos ahí mismo y están en el commit `9eade3a6`; faltan la revisión y la verificación. Tanda 1.
- **Baja.** En `frontend/src/stores/ruta.svelte.ts`, el comentario que describe `partes` quedó pegado sobre
  `hashVigente`, que hace otra cosa. Tanda 1.
- **Baja.** Doce reglas de `.claude/rules/` están repetidas, con casi el mismo detalle, en skills de `.agents/skills/`
  (`dinero-centavos`, `mercadopago-orders`, `arca-wsfev1`, `sqlite-migraciones`, `outbox-idempotente`,
  `maquinas-estados`, `seguridad-secretos`, `escpos-tm-t20`, `teclado-lector`, `hexagonal-puertos`, `backend-go`). No se borró
  ninguna: hay que decidir cuál manda y dejar un enlace en la otra. Mientras tanto, vale la de `.claude/rules/`. Tanda 1.
- **Baja.** En `backend/cmd/server/actualizacion.go`, el comentario que describe `runActualizarGuardia` quedó pegado sobre
  la variable `errFraseDistinta`, y la función quedó sin comentario. Tanda 2.
- **Baja.** El comentario de paquete de `backend/internal/shared/tiemporeal/difusor.go` dice que por el WebSocket solo
  va el saludo; hoy van 12 tipos de aviso más (`docs/sistema/generado/eventos.md`). Tanda 2.
- **Baja.** Al pasar por el lector un pesable que tiene código de barras propio, la caja muestra un texto viejo: «Los pesables por
  código llegan en una próxima versión.» (`ErrNoDisponible`, que devuelve `validarProductoEscaneable` en
  `backend/internal/pos/servicio/ticket.go`). Hoy se carga por PLU, panel o etiqueta de balanza. Tanda 4.
- **Baja.** El aviso de una venta con una parte cobrada manda a cerrarla y hacer la devolución desde Consultar ventas
  (`ErrCobroParcial`, `backend/internal/pos/dominio/errores.go`). Desde el ADR 0094 se puede «Devolver y salir». Tanda 4.
- **Baja.** Al devolver las partes de un cobro mixto, si falta el PIN la API responde con el texto del fiado por encima del límite
  (`ErrPINRequerido`, usado en `backend/internal/pos/servicio/devolver_partes.go`). Tanda 4.
- **Baja.** Dos comentarios viejos: el de `Repartidor` (`backend/internal/pos/servicio/repartidor.go`) anuncia el evento fiscal
  como futuro, y el de `volverATicket` (`backend/internal/pos/servicio/seguidor_qr.go`) dice que es el único camino a `EnCurso`;
  `anotarDevoluciones` es otro. Tanda 4.

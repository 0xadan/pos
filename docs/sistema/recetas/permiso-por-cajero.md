# Receta: agregar un permiso por cajero

Para que el Dueño pueda habilitarle a un cajero una acción que hoy pide su PIN. No sirve para abrirle una pantalla o una
ruta a todos los cajeros: eso es `Permitidas` ([Ruta de la API](ruta.md)).

## Antes de empezar

- **Es una decisión del Dueño**, y cambia la regla RN-21 del documento maestro y el ADR 0087.
- [Quién necesita el PIN](../flujos/permisos-y-pin.md#quién-necesita-el-pin) y `.claude/rules/seguridad.md`.
- **Preguntá hasta dónde llega.** El de devoluciones vale hasta la mitad de la venta.
- **Mirá si la acción guarda quién autorizó:** `grep 'autorizado_por' docs/sistema/generado/columnas.md`. Con permiso no
  autorizó nadie. Donde dice «obligatoria» (notas de crédito, anular un cobro, corregir la deuda inicial, devolver una
  parte cobrada) hay que [rehacer la tabla](migracion.md#rehacer-una-tabla) para que admita vacío. En `devolucion` y en
  la auditoría ya lo admite.

## Pasos

**Guardar el permiso**, en `backend/`:

1. **La columna `puede_…` en `usuario`**, apagada por defecto. El modelo es `migrations/0073_permisos_cajero.sql`, con
   `permisos_cajero_test.go`.
2. **`internal/shared/usuarios/permisos.go`**: la constante, `columnaPermiso`, el campo en `Permisos`, `leerPermisos` y
   `FijarPermisos`.
3. **`internal/shared/usuarios/http.go`**: `fijarPermisos` exige que vengan todos. Servidor y pantalla van en el mismo
   cambio.
4. **`internal/shared/usuarios/cajeros.go`**: `ReactivarCajero` los apaga uno por uno. Si falta, el permiso sobrevive a
   una baja, y ninguna prueba avisa.

**Usarlo en la acción.** Son tres momentos: sin PIN escrito, mirar el permiso; si no lo tiene, pedir el PIN como
siempre; y **volver a mirar el permiso adentro de la transacción**, porque sacarlo rige en el momento.

5. **Si la acción es de `pos`**, el mecanismo ya existe. Sumá la constante en `internal/pos/servicio/pin.go` y su
   renglón en el mapa `permisos` de `internal/pos/adaptadores/usuarios/adaptador.go`. En la acción, cambiá
   `autorizarDueno` por `autorizarConPermiso` y llamá a `revalidarPermiso` adentro de la transacción. El ejemplo más
   corto es `cajon.go`.
6. **Si es de otro módulo**, no hay mecanismo: se copia ese. El adaptador de usuarios del módulo suma `CajeroPuede`, que
   llama a la de `shared`; contabilidad y compras_ia no tienen adaptador, y ahí se suma a la interfaz del servicio. El
   servicio lleva una variante con permiso. **No cambies la función que ya pide el PIN**: en `fiscal`,
   `verificarPINPara` (`internal/fiscal/servicio/cuits.go`) la usan también destrabar una serie, descartar y reenviar
   facturas, y las otras notas de crédito.
7. **La auditoría**: quien lo hizo es el Cajero, `autorizado_por` queda vacío y el detalle dice que fue por permiso
   (`por_permiso`, en `cajon.go`).

**La pantalla**, en `frontend/src/`:

8. **Configuración**: `PermisosCajero` en `lib/configuracionPanelesApi.ts` y la casilla en
   `components/configuracion/Usuarios.svelte`.
9. **No pedir el PIN a quien tiene permiso.** Hoy ninguna ventana lo hace: `pinDirecto` (`lib/ventanaPin.ts`) mira solo
   si es el Dueño verificado, y la usan muchas ventanas, así que no se cambia para todas. El dato ya se puede pedir:
   `GET /api/usuarios/{id}/permisos` está permitido al Cajero. Falta guardarlo junto al operador
   (`stores/operador.svelte.ts`) y usarlo en la ventana de esa acción. **Sin este paso el permiso no sirve de nada**:
   es lo que pasa con descuentos y cajón ([HALLAZGOS.md](../HALLAZGOS.md)).

**El caso de los descuentos.** En `components/ModalAjuste.svelte` lo decide `pidePin`: es un descuento y no opera el Dueño
verificado. Ahí se suma el permiso; si no hay que pedir el PIN, la ventana ya lo manda vacío. La vista previa del importe
no pide PIN ni deja rastro. Para leer el permiso ya está `permisosCajero(id)`, en `lib/configuracionPanelesApi.ts`, que
devuelve `descuentos`, `abrirCajon` y `devoluciones`; con el id del Dueño da error.

**Si el Dueño saca el permiso con la caja abierta**, ningún WebSocket avisa: el servidor contesta `pin_requerido`. Hoy
`alPinRequerido` (`stores/operador.svelte.ts`) relee solo con el Dueño verificado. Con un Cajero hay que releer el
permiso ahí, o la ventana seguiría sin mostrar el PIN.

## Qué se olvida siempre

- **Un PIN escrito se comprueba siempre**, también con permiso, y uno malo suma para el bloqueo.
- **El permiso es del Cajero que opera**, no de la pantalla: al cambiar de usuario hay que releerlo.
- **La ruta** tiene que estar en `Permitidas` (`internal/shared/permisos/rutas.go`): el permiso no la abre.
- **Los otros caminos a la misma acción.** Con el ejemplo de las notas de crédito, una venta, un cobro de cuenta y un
  cobro recibido son tres funciones distintas.

## Cómo comprobarlo

Desde `backend/`: `go test ./migrations -run 'Permisos|Esquema'`, `go test ./internal/shared/usuarios` y las del módulo.
Las pruebas que valen: con permiso y sin PIN, sin permiso, con permiso y un PIN malo, con el permiso sacado en el medio, y
un cajero dado de baja y reactivado. En la pantalla, `usuarios.spec.ts` y la spec de la acción, entrando como Cajero.

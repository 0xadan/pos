# Revisión — T-PC4-07 (1 ronda)

Revisores: alcance, dinero, datos, pruebas (9 mutaciones, 8 muertas, 1 equivalente).

Bloqueantes: ninguno. Importantes: 1, corregido.
- IMPORTANTE (alcance): faltaba la entrada en `FRONTEND-PENDIENTE.md` → agregada. El aviso de `W` usa `GET /api/clientes?q=` (trae `antiguedad`), no `ResumenClienteEn`; queda aclarado.
- MENOR (datos): `ObtenerCliente`/`ListarClientes` leen saldo y movimientos en dos consultas del pool; un cobro intermedio puede desfasar un instante la suma de tramos. Aceptado: se corrige solo en la próxima lectura; sin efecto en dinero.
- MENOR (dinero): `dias_deuda` (último movimiento) y `min_dias` (deuda más vieja) difieren; documentado en FRONTEND-PENDIENTE y en el contrato.
- MENOR (pruebas): `DeudaMasViejaDesde` solo la cubre la prueba HTTP. Aceptado.
- CHANGELOG: se completa en F6.

## Pantalla (modo frontend) — 1 ronda

Revisores: alcance, caja, pruebas (6 mutaciones, 3 muertas, 3 vivas → cubiertas), disenador (comparación contra almacen/).

Bloqueantes: ninguno. Importantes: 3, corregidos en `7139f4b3`.
- IMPORTANTE (caja): al cambiar de cliente o de venta, la banda podía mostrar un instante el vencido del cliente anterior → `vencidoCaja` limpia al arrancar el pedido si cambia `clienteId` o `ventaId`; pruebas de cliente cambiado, venta cambiada (Q) y respuesta vieja que rechaza.
- IMPORTANTE (pruebas): sobrevivían `vencido > saldo` → `>=` en `vencidoVisible` y `textoAvisoVencido` → casos de borde vencido = saldo agregados.
- MENOR (pruebas): `whatsapp` con vencido -1 → agregado.
- Diseño (disenador): banda del cliente de `CajaTicket` en una fila con `flex-wrap`, padding, gaps y rótulo «Cliente:» como `CajaClienteVencido` → corregido. `Deudores`, `ClienteVencido`, `ClienteEditarPlazo` y `ConfigOpcionesPlazo` coinciden (diferencias de datos y marco de gestión, deliberadas).
- MENOR (caja): «Sin teléfono» deshabilitado podía abrir la cuenta → la celda corta la propagación; blur del enlace wa.me también en `auxclick` → corregido.
- MENOR aceptados: el cartel rojo «Límite de fiado superado» pasó a la insignia «Debe $X · pasó el límite» (previsto en el plan); `ModalCliente` reconoce el error de plazo por texto (no hay código de error en el contrato); falta prueba de componente del texto «Guardar · PIN» (cubierto por e2e); columna «CANT.» de 3em vs 4em es anterior (T-DIS-07).

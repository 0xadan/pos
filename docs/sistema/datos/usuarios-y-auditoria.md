# Datos: usuarios, dispositivos y auditoría

Quién usa el POS, desde qué dispositivo, y el registro de las acciones delicadas. Leelo si vas a agregar un
permiso, una acción auditada o un secreto. Las reglas de seguridad están en `.claude/rules/seguridad.md` y el
recorrido de un pedido con su sesión en [Un pedido HTTP](../arquitectura/pedido-http.md).

```mermaid
erDiagram
  usuario ||--o{ log_auditoria : hizo
  usuario |o--o{ log_auditoria : autorizó
  dispositivo ||--o{ log_auditoria : desde
  usuario |o--o{ dispositivo : "está operando"
```

## Qué es cada tabla

- **`usuario`**: el Dueño y los cajeros. El Dueño se crea solo en el primer arranque. El PIN se guarda como
  huella (Argon2id): no se puede leer, solo comprobar. Acá están también los intentos fallidos, el bloqueo y los
  tres permisos que puede tener un cajero.
- **`dispositivo`**: desde dónde se usa el POS. «Caja PC» viene con la base; emparejar de nuevo le cambia el
  token. Cada celular vinculado es una fila de tipo `PWA`. Dar de baja deja la fila con `activo=0`, `deleted_at` y
  sin token ni operador, para la auditoría; el nombre de un celular dado de baja se puede volver a usar (ADR 0143).
  Del token se guarda la huella.
- **`log_auditoria`**: las acciones delicadas. `usuario_id` es quien la hizo y `autorizado_por`, el Dueño que la
  autorizó, con el PIN en ese momento o porque ya estaba verificado. Lo que hace el programa solo queda a nombre
  del Dueño.
- **`secreto`**: claves de servicios externos y la clave derivada de la contraseña de las copias, cada una con
  su nombre (`proposito`) y cifrada.

## Lo que no está en la base

- **Si el Dueño está verificado** (puso el PIN y todavía vale) vive en memoria, en
  `backend/internal/shared/usuarios/servicio.go`. Reiniciar el programa lo olvida, a propósito.
- **La clave que abre los secretos** está en un archivo aparte (`clave-datos`). Copiar solo `pos.db` a otra PC
  deja todos los secretos ilegibles, incluidos los certificados de ARCA y los tokens de Mercado Pago.

No todos los secretos están en `secreto`: los de Mercado Pago están en `cuenta_cobro` y los de ARCA en
`cuit_monotributo`, porque hay uno por cuenta y uno por CUIT.

## Cómo se corrige

- La auditoría no se corrige ni se borra. Si una acción se deshizo, queda otra fila.
- Un cajero que se va se da de baja; no se borra, porque sus ventas lo nombran. Queda con `activo = 0` y
  `deleted_at` **vacío**: filtrar por `deleted_at` lo incluye.

## Trampas

- **`dispositivo.operador_usuario_id` vacío quiere decir el Dueño**, no «nadie».
- **Un valor cifrado no se puede mover de lugar.** El cifrado incluye para qué es (por ejemplo, el número de
  cuenta). Copiarlo a otra fila o cambiar el `proposito` en una migración lo vuelve ilegible.
- **Una acción nueva hay que declararla.** `Registrar` (`backend/internal/shared/auditoria/auditoria.go`)
  rechaza las que no están en la lista que recibe al arrancar.
- **La auditoría va en la misma transacción que la acción** (`Registrar` recibe la transacción). `RegistrarSolo`
  abre la suya: llamarlo adentro de otra se traba, porque hay una sola conexión para escribir.
- Al guardar `detalle_json` se tapan los campos que por su nombre parecen secretos. Un secreto con otro nombre,
  o un dato personal, queda escrito para siempre.
- Un permiso nuevo es una columna nueva en `usuario`, apagada por defecto.
- El servicio no deja poner un PIN que ya usa otro usuario activo, pero no es una garantía: reactivar un cajero
  no lo vuelve a mirar (ADR 0107).

## Dónde se escribe

`backend/internal/shared/usuarios/`, `shared/sesion/` y `shared/auditoria/`. `secreto` lo escriben
`backend/internal/backups/adaptadores/sqlite/` y `backend/internal/compras_ia/adaptadores/sqlite/clave.go`.

## Encargado y vista simple (T-AND1-04, migración 0137, ADR 0147)

- `usuario.rol` admite `ENCARGADO`. Un encargado no puede tener `puede_descuentos`, `puede_abrir_cajon` ni `puede_devoluciones` (CHECK).
- `usuario.puede_comprar` es «Hace las compras» (RF-94, migración 0142): solo un Cajero, apagado por defecto; al reactivar a alguien vuelve a apagado. No reemplaza ningún PIN. Mandar una compra audita `PEDIDO_ENCARGADO`.
- `usuario.vista_simple` (0/1, por defecto 0; 1 para el encargado al darlo de alta).
- La migración rehace `usuario` con el mismo nombre y `defer_foreign_keys` (ver [la receta de migraciones](../recetas/migracion.md#rehacer-una-tabla)).
- Auditoría nueva: `USUARIO_VISTA_SIMPLE` (`{antes, despues}`; sin cambio no audita), `OFERTA_BORRADOR` y `PEDIDO_BORRADOR` (solo cuando opera un encargado; detalle `{accion, ...}`). `USUARIO_CREADO` suma `rol`. `OFERTA_PRODUCTO_ACEPTADO` (T-NUE-159) es «Sumarlo» en una oferta por categoría: oferta, producto, precio, costo, margen y comisión; solo el Dueño, sin PIN.

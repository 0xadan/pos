# Propuesta 0074 — Permisos del cajero, copias desde la pantalla y primer PIN

- Estado: propuesta (2026-12-23). El backend está hecho (ADR 0087); falta aprobar el texto y aplicarlo al documento maestro.
- Secciones: RF-25, RF-26, RF-71, RF-74, RN-21, 7.2 y RNF-04

Las rutas nuevas están en el ADR 0087 y en `docs/tareas/BACKEND-PENDIENTE.md`; el maestro no lista rutas y no hace falta que las liste.

## 1. RF-25
Actual:
> Backup al cierre: `VACUUM INTO` + config + plantillas + clave de datos envuelta, cifrado con la frase del Dueño, copia local (PC-1) y Google Drive (PC-4); aviso mensual para hacer la restauración de prueba.

Propuesto, se agrega al final:
> También se puede hacer una copia en el momento desde la pantalla (con PIN), que sigue el mismo camino.

## 2. RF-26
Actual:
> **PC-4:** usuarios Cajero con permisos restringidos y bloqueo tras 5 PIN fallidos.

Propuesto:
> **PC-4:** usuarios Cajero con permisos restringidos y bloqueo tras 5 PIN fallidos; el Dueño puede levantar el bloqueo y habilitar a cada cajero, por separado, descuentos, apertura del cajón y devoluciones de hasta la mitad de una venta sin su PIN (apagados por defecto). El primer PIN del Dueño se crea por terminal o desde la pantalla, solo mientras no haya ninguno.

## 3. RF-71
Actual:
> Límite de fiado por cliente, aviso al asignar con `W` un cliente con deuda y lista semanal de deudores con enlace `wa.me` por cliente.

Propuesto:
> Límite de fiado por cliente, con un valor por defecto para los clientes nuevos (no cambia a los que ya existen), aviso al asignar con `W` un cliente con deuda y lista semanal de deudores con enlace `wa.me` por cliente.

## 4. RF-74
Actual:
> Actualización del sistema con un comando que conserva la versión anterior y permite volver atrás: backup antes de migrar la base y, si hay vuelta atrás, se restaura ese backup junto con el binario anterior (ver 13).

Propuesto, se agrega al final:
> Una copia local se puede recuperar desde la pantalla, con PIN, frase y confirmación de lo que se pierde; se instala al reiniciar el servicio y, si algo falla, queda lo que estaba.

## 5. RN-21
Filas actuales que cambian:

| Acción | PIN del Dueño | Auditoría |
| :--- | :--- | :--- |
| Anular una venta confirmada o hacer una devolución (total o parcial) | Sí | Sí |
| Descuento manual (`D`) | Sí | Sí |
| Abrir cajón sin venta (`G`) | Sí | Sí |

Propuesto:

| Acción | PIN del Dueño | Auditoría |
| :--- | :--- | :--- |
| Anular una venta confirmada, o una devolución que la deja anulada | Sí | Sí |
| Devolución parcial mientras lo devuelto de la venta, sumando lo anterior, no pase la mitad de su total | Sí, salvo cajero con el permiso | Sí |
| Devolución parcial que pasa la mitad del total de la venta | Sí | Sí |
| Devolución de seña o envase sin ticket | Sí | Sí |
| Descuento manual (`D`) | Sí, salvo cajero con el permiso | Sí |
| Abrir cajón sin venta (`G`) | Sí, salvo cajero con el permiso | Sí |

Filas nuevas:

| Acción | PIN del Dueño | Auditoría |
| :--- | :--- | :--- |
| Cambiar los permisos de un cajero o desbloquearlo | Sí | Sí |
| Hacer una copia en el momento | Sí | Sí |
| Crear el primer PIN del Dueño desde la pantalla | No (todavía no hay) | Sí |

## 6. RNF-04
Actual:
> se pide solo para restaurar.

Propuesto:
> se pide solo para cargarla y para restaurar (por terminal o desde la pantalla), y nunca se guarda.

## 7. 7.2 (entidades)
- `USUARIO`, se agregan:
  > `boolean puede_descuentos`, `boolean puede_abrir_cajon`, `boolean puede_devoluciones` ("solo Cajero; sin PIN del Dueño; apagados por defecto")
- `BACKUP`, actual:
  > `int turno_id FK "UNIQUE; un backup por Cierre Z"`

  Propuesto:
  > `int turno_id FK "NULL en una copia a mano; UNIQUE: un backup por Cierre Z"` y `string origen "CIERRE_Z | MANUAL"`
- Entidad nueva:
  > `AJUSTE_SISTEMA { string clave PK "fiado_limite_defecto_centavos | primer_uso_terminado"  int valor  datetime updated_at }` (configuración: se puede cambiar y borrar).

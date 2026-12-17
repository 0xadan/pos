# Estado — T-DIS-08 Estilo «Almacén»: marco de gestión

| Campo | Valor |
| :--- | :--- |
| Fase actual | F4 — revisión pendiente (código y e2e completos corriendo) |
| Próximo paso | Verificar e2e completo (`make test-e2e`), `make test`, `make lint`; comparar capturas en `../pos-rediseno/t-dis-08/despues/` contra `almacen/render/Productos.png`; guardarraíles; revisores de F4; veredicto del Dueño delegado; `carril.sh integrar` |
| Plan aprobado | sí (decisión del Dueño al sumarla al plan, 2026-12-17) |
| Etapa | DIS |
| Modo | frontend, zona `pantalla-gestion` |
| Motor | claude |

## Hecho
- `BarraGestion`: fondo `marca`, íconos del dibujo, activo blanco/`marca`, contadores y sesión en `marca-claro`.
- `CabeceraGestion`: título 28/800.
- `.boton-gestion-primario` → `marca` (hover `marca-oscuro`).
- `ChipRubro` (nuevo) en Productos; nombre e importe en negrita y resto `tinta-2` en Productos, Compras y Clientes.
- Vitest de la barra actualizado.

## Diferencias deliberadas
- Los ítems «Conciliación» y «Control» del dibujo no existen todavía (otras tareas).
- Productos conserva la columna Código separada (contenido propio de la pantalla); el dibujo lo pone bajo el nombre.
- Radios de tabla/tarjeta quedan en 12 (los dibujos de Clientes, Configuración y Cobros usan 12; solo Productos 16).

## Bitácora
| Fecha | Herramienta | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-17 | Claude Code (c1) | F3 | Marco, íconos, chips de rubro; test-frontend verde |

## Revisión F4 (2026-12-17)
- revisor-alcance y revisor-caja: sin bloqueantes ni importantes. Disenador: marco coincide; abiertas menores en Productos (columna «Cambiado» a la derecha y posición vertical del buscador: contenido propio, quedan para la tarea de pantalla); sin datos sembrados no se compararon contadores, insignias y botones de fila (pendiente para las tareas de pantalla de PC-5/PC-6, que los muestran con datos).
- Deliberadas extra: título de Productos 28 (el dibujo 30); paso de la barra 52.
- e2e completo: fallos de lector/tiempos (ajustes-devoluciones, caja-balanza, caja-busqueda, salud, modales-diseno-d, facturacion-pendiente) pasaron al repetirlos solos; los de gestion-marco se corrigieron.

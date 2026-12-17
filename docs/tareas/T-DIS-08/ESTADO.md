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

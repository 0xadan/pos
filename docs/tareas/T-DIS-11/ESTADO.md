# Estado — T-DIS-11 Detalles de caja y cobro

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 hecha, falta verificación final |
| Próximo paso | Suites completas (`make test`, `make lint`) y e2e de las specs afectadas, las corre el orquestador |
| Plan aprobado | sí (propuesta 0059 aprobada, documento maestro v3.15) |
| Etapa | DIS |
| Modo | frontend, estilo Almacén |
| Motor | claude |

## Hecho
- Aviso al elegir un medio sin cuenta: acciones `sin_cuenta_*` y `fiado_apagado` en `teclado/caja.ts`; `textoSinCuenta` y `textoFiadoSinCliente` en `lib/cobro.ts`; tocar el medio (aria-disabled, no disabled) avisa lo mismo. «Todavía no está disponible.» queda para teclas no implementadas.
- `reimprimir_ultimo` pasa a `Alt+P` (`config/atajos.json`, catálogo Go, vector `testdata/teclado/catalogo.json`, valores por defecto, ayuda H, lista de teclas a verificar) y el aviso de RN-13 dice «apretá Alt+P para reimprimir». `P` sigue siendo «Cobrar e imprimir» en el cobro.
- Sin turno: notas pendientes, facturas sin CAE y (Dueño) pagos por vencer, con los stores ya cargados.
- «Dueño · sin verificar» / «Dueño ✓».
- Resumen «N artículos · kg» al pie del ticket, junto a Total; encabezado «Cant. / Producto / Importe».

## Diferencias deliberadas
- La lista «Sin uso» de la ayuda agrega la `P` en el frontend (no en `eliminadas` de Go: `P` se usa en el cobro). No la agrega si el `atajos.json` instalado sigue con `P` para reimprimir.
- En Consultar ventas, reimprimir sigue al mapa: ahora `Alt+P`.
- Los pagos por vencer solo se ven si el store ya se cargó (hoy lo carga la barra de gestión del Dueño).

## Bitácora
| Fecha | Herramienta | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-18 | Claude Code | F3 | make test-frontend verde; e2e editadas sin correr (specs: caja-impresora, consultar-ventas, caracterizacion-rafaga, caja-modos, cobro-diseno, caja-diseno-ticket, caja-diseno-estados, operador, operador-cajero) |

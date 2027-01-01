# FIX-20270101-sumar-arriba — Los que se pueden sumar, arriba en la oferta por monto

| Campo | Valor |
| :--- | :--- |
| Fase actual | HECHA |
| Próximo paso | `make test`, `make lint` y e2e al final de la tanda; el push lo hace el Dueño |
| Commit base | edf269e0 |

Pedido del Dueño (2027-01-01), al aprobar las 44 láminas pendientes de T-NUE-159, 160 y 161 (RF-14, RN-31).

- **Orden:** `dominio.SumarPrimero`, llamado desde `ordenarPorVentas`, solo para `MONTO`. Por categoría no cambia. La lista no se corta ni se pagina.
- **Láminas:** `P-Oferta-monto-sumarlo-1920` y `P-Oferta-monto-lista-larga-1920`. En la primera se corrigió la cuenta: mostraba tres para sumar y decía dos.
- **Maestro:** RF-14 y RN-31 no fijan el orden de la lista; no se tocó.
- **Sin preguntar al Dueño:** el aviso «Le faltan…» en el celular y la banda negra de «REIMPRESIÓN».

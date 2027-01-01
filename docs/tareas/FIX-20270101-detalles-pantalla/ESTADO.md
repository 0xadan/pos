# FIX-20270101-detalles-pantalla — «Cambió hoy» en la ficha y tope con devolución parcial

| Campo | Valor |
| :--- | :--- |
| Fase actual | HECHA |
| Próximo paso | Ninguno; el push lo hace el Dueño |
| Commit base | efb67479 |

- **Ficha:** `GET` y `PUT /api/productos/{id}` suman `precio_origen`, con la misma consulta que la lista (d917fd85). El `PUT` también, porque la ficha muestra lo que devuelve «Guardar».
- **Cobros recibidos:** `accionesCobro` compara con el tope lo que se va a facturar (`monto_a_facturar_centavos`). El servidor ya lo hacía así (`FacturarCobroAMano` y el worker fiscal): no se tocó y no queda pendiente de backend.

Las suites completas se corren al final de la tanda, fuera de esta sesión.

# FIX-20270101-avisos-y-tope — El aviso tapado y el tope del Cierre Z

| Campo | Valor |
| :--- | :--- |
| Fase actual | HECHA |
| Próximo paso | Ninguno; el push lo hace el Dueño |
| Commit base | 3abbb57b |

Pedido del Dueño (2027-01-01): «dale, arrancá con el aviso y los dos pendientes».

1. **Aviso tapado (RF-70, RF-75).** El recordatorio de recategorización ocupaba la banda de la caja y dejaba detrás los avisos del sistema, también el de copia fallida. Ahora cede el lugar, como ya hacía «Conviene hacer un retiro» (`lib/avisosCaja.ts`). Sin aviso del sistema se ve igual que antes.
2. **Tope en la vista previa del Cierre Z (RN-02, ADR 0114).** Un cobro devuelto en parte con la factura ya pedida sumaba entero. Ahora suma `MontoAFacturar()`, lo mismo que factura el worker.
3. **Clave de solicitud en el alta de producto y la baja de mercadería (F-043, F-044).** El Dueño delegó la decisión. La baja guarda la clave en `merma_consumo` (migración 0152); el alta reutiliza `solicitud_celular`. La pantalla repite con la misma clave y ya no busca por parecido. Cambio del maestro en la propuesta 0198, aprobada por delegación y aplicada (v3.66). El alta de oferta (F-045) sigue en `docs/tareas/BACKEND-PENDIENTE.md`.

Las pruebas de 1 y 2 se escribieron antes del arreglo y fallaban.

Verificación (2027-01-01), con todo incluido: `make test` (139 paquetes de Go, 8.923 pruebas de Vitest), `make lint` y la e2e entera, en verde.

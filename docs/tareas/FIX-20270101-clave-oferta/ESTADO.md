# FIX-20270101-clave-oferta — Clave de solicitud en el alta de oferta

| Campo | Valor |
| :--- | :--- |
| Fase actual | HECHA |
| Próximo paso | Propuesta 0199, pendiente del Dueño; el push lo hace el Dueño |
| Commit base | 4a7eb803 |

Pendiente F-045 de la auditoría 2026-12-26, delegado por el Dueño.

- **Backend:** `POST /api/ofertas` acepta `clave_solicitud`, para todos los tipos de oferta. Usa las columnas de la migración 0137 y comparte `crearConClave` con el borrador del celular (`ofertas/servicio/alta_clave.go`). Sin migración nueva. El PIN no entra en la huella.
- **Pantalla:** `lib/altaOferta.ts` repite con la misma clave; si el formulario cambió, recupera la oferta creada y la corrige. Se sacó `altaYaGuardada`.
- **Documento maestro:** sin tocar; la línea de 7.2 queda propuesta en la 0199.

Las pruebas se escribieron antes del arreglo y fallaban.

Verificación (2027-01-01): `make test` y `make lint` en verde. E2E entera en 6 partes: 1.217 pasaron y 1 falló, `cuentas-mp.spec.ts:105`, por tiempo agotado a los 60 s mientras corría también el lint; repetida sola, la spec entera pasó (9 de 9).

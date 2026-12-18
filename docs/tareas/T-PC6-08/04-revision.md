# Revisión — T-PC6-08

Revisores: alcance, pruebas

- alcance: sin hallazgos; pidió la línea del criterio de PC-6 en 05-verificacion.md (agregada).
- pruebas: la baja del producto en `afterAll` iba detrás de un `expect` y podía no correr → corregido (va primero y comprueba su estado). `compras-listas.spec.ts` deja su yerba activa pero corre después de `caja-busqueda` en el reparto alfabético: riesgo menor anotado.

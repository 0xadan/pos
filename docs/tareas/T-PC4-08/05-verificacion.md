# Verificación — T-PC4-08

- `make lint`: verde (go vet, staticcheck, eslint, svelte-check, 0 errores).
- `make test`: verde (Go completo, Vitest, medir-ram, instalación, kit de agentes).
- `make test-e2e`: no corresponde (modo backend, sin pantalla).
- Pruebas nuevas: 7 de servicio/dominio y 3 de API citan RF-91 y CP-72; se ajustó la prueba de la apertura (`notas_pendientes`) y la lista de tablas STRICT.
- Autorevisión (sin subagentes): rutas permitidas al Cajero declaradas (la prueba de clasificación de rutas pasa); la tabla no permite borrar ni editar; nada de dinero ni de externos.
- Pendiente de integración: la migración es la 0037 y falta la 0036 (T-PC4-07); el runner no admite huecos.

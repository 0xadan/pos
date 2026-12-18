# Verificación — T-PC5-07 (pantalla)

- `make test`: verde. Vitest 220 archivos / 5127 pruebas; Go 104 paquetes `ok`, sin `FAIL`; scripts e instalación ok.
- `make lint`: verde (go vet, staticcheck, eslint, svelte-check 0 errores).
- `make test-e2e` (suite entera, 3 partes, 752 s): 697 pasaron; fallaron `caja-apertura` y `publicar` por carga (en verde al repetirlas solas) y `caja-diseno-estados` (el menú «Caja y cierres» ahora trae «Mermas y consumo»; además faltaba «Asistente» de T-PC5-10): corregida, 10/10.
- `mermas.spec.ts` 5/5 y `mermas-diseno.spec.ts` 9/9 (11 capturas); `operador-cajero.spec.ts` verde (el Cajero no ve la entrada).
- Trazabilidad: RF-51 y CP-15 citados en pruebas.
- Documento maestro sin cambios. CHANGELOG y FRONTEND-PENDIENTE al día.

# Verificación — T-PC1-25

- `make test`: verde (Go, Vitest y medición de RAM).
- `make lint`: verde (vet, staticcheck, build, ESLint y svelte-check).
- Guardarraíles: 20 archivos, 0 errores, 1 aviso previo/externo.
- Trazabilidad: RF-25, RN-07, RNF-11 y CP-44 cubiertos 4/4.
- Revisión: reemplazo restauración con rollback global y subcomando con PIN/frase.
- Criterio manual: ejecutable solo en la validación física final.

# T-DIS-01 — Verificación (F5)
- `make test`, `make lint`: verdes (árbol principal, 2026-12-13).
- `make test-e2e` completo: 107 verdes en la parte 3 y fallas en 2 specs de ráfaga (`caja-busqueda:750`, `caracterizacion-rafaga:151`) bajo carga de 3 partes en paralelo; repetidas solas pasan 29/29 ×3 (mismo patrón de flake que en 4b). En 4c la suite completa dio 325 en verde.
- Capturas antes/después: 112, 0 px fuera de máscara (4a, 4b, 4c y 4d, con base repetida el 13/12).
- Vitest: 82+ archivos verdes; eslint y svelte-check en 0.
- Líneas de script: CajaPC 556 (≤ 560), ModalCobro 574 (≤ 580), ModalConsultarVentas 476 (≤ 480).
- Latencia y JS: ver 04-revision.md.

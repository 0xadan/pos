# Verificación — T-PC3-11 Facturación automática de cobros recibidos

Fecha: 2026-12-12. Rama `tarea/T-PC3-11`, commit base `3665602`.

| Comando | Resultado |
| :--- | :--- |
| `make test` | rc=0 · 80 paquetes Go `ok` · Vitest 1978/1978 (después de las pruebas de mutación) |
| `make lint` | rc=0 · go vet, staticcheck, eslint, svelte-check (706 archivos, 0 errores, 0 avisos) |
| `make test-e2e` (entero, 3 partes) | 1.ª corrida: parte 1 88/88, parte 3 67/67, parte 2 57/59: `cobro-qr-serie` intermitente y `cobros-recibidos-facturacion` NC con texto viejo del aviso (C2). Spec corregida (`/nota de crédito/i`); `make test-e2e SPEC="cobros-recibidos-facturacion + cobro-qr-serie"` verde 3 veces seguidas (4/4, 4/4, 3/3 la propia sola). Producción sin cambios después de la corrida entera: no se repitió la suite. |
| Mutación (revisor-pruebas) | 37 mutantes; 7 vivos → 5 muertos con pruebas nuevas (T1–T5, T7, T8), 2 menores/equivalentes (M9, M27) |

## Definición de terminado
- Escenarios @PC-3 de RF-80/RN-23 con prueba (trazabilidad 6/6, revisor-alcance).
- Centavos `int64` y tope `>=` (revisor-dinero); un evento por outbox con manejador idempotente y una factura vigente por cobro (índice único, 0031).
- Auditoría y PIN: activar/pausar/reanudar y NC con PIN; `COBRO_FACTURADO_MANUAL` con `pedido: true`.
- Offline: la facturación es asíncrona por outbox; sin red no se toca la caja.
- Sin atajos nuevos (ayuda H sin cambios). CHANGELOG, ADR 0047/0048 y CLAUDE.md actualizados. Maestro sin tocar (`git diff 3665602 -- docs/analisis-funcional.md` vacío).
- Revisión: 0 bloqueantes; importantes de ronda 1 corregidos; C3 a menor por el Dueño delegado; importantes de pruebas (T1–T4) corregidos.

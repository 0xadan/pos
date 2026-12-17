# Revisión — T-PC5-01 Ofertas en caja

## Backend (modo backend, carril c2, 2026-12-15)
Ronda 1 con alcance, datos, dinero, pruebas y seguridad; 0 bloqueantes; hallazgos corregidos (detalle en `ESTADO.md` → «Hallazgos F4 (ronda 1)» y `05-verificacion.md`).

## Pantalla (modo frontend, carril c3, 2026-12-17) — ronda 1
Diff `6eedd0a1..HEAD` (solo `frontend/` y docs). Sin bloqueantes.

### revisor-alcance
- IMPORTANTE: O1/O2/O4 sin anotar (FRONTEND-PENDIENTE, «Para el Dueño»). → corregido.
- IMPORTANTE: AD-10, «Precio mínimo seguro» restado en el frontend (`ofertasVista.ts:271`). → ver corrección.
- MENOR: ráfaga en la lista suena error; AD-6 probado solo en precio y modal; O3 sin evidencia en 05; CHANGELOG (F6).

### revisor-caja
- IMPORTANTE: `ordenarTicket` descarta cualquier ítem con cantidad 0, no solo AJUSTE (AD-8).
- MENOR: búsqueda de H3 sin el nombre del complemento; ✕ de la tarjeta 48 px (caja pide 56); `bg-white` sin token; aviso pedido en cada cambio de ítems; foco tras «Agregar» pesable.

### revisor-dinero
- IMPORTANTE: `cuerpoOferta` omite en silencio un porcentaje/importe/cantidad inválido (el backend usaría el margen por defecto). Validar antes de guardar y de simular.
- MENOR: `textoMargenPb` trunca a un decimal; guard `seguro > precioNormal`; signo del AJUSTE en `CajaTicket`.

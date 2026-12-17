# Cierre — T-PC5-01 Ofertas en caja

Modo backend (`.agents/ORQUESTADOR.md` §12.2): la tarea cierra su parte de Go y API; queda `cerrada salvo [Frontend]`. Riesgo alto (dinero en la línea de venta y migración).

## Qué se hizo
- Módulo `ofertas` (dominio, servicio, adaptadores SQLite, catálogo, usuarios y HTTP): alta, edición, activación, finalización, simulador y alertas de piso (CP-60). Piso de RN-25 con costo real o estimado y PIN del Dueño para guardar bajo el piso, con `OFERTA_BAJO_PISO` en la auditoría. Sin solapes entre ofertas activas (AD-4).
- Migración `0039_ofertas.sql` (`oferta`, `oferta_item`, `oferta_aviso`, índice y trigger de `item_venta.oferta_id`). Solo hacia adelante.
- Módulo `pos`: `AplicarOfertas` en el ticket (escanear, pesable, por ID, sumar y Supr), en la misma transacción. Descuento de PRECIO, CANTIDAD, COMBO y CRUZADA como `AJUSTE` propio. Quitar un disparador quita el ajuste (CP-59). RF-60 agrupa por misma oferta.
- Aviso de venta cruzada (RF-84) con registro en `OFERTA_AVISO`: rutas `/api/caja/ofertas/aviso` y `…/mostrado`, `…/aceptado`.
- Devolución con oferta (AD-2): 409 `oferta_incompleta` antes del PIN.
- Flag `oferta_margen_minimo_pb` = 1500 en `config/features.json` (si falta, vale 1500).
- Decisión registrada en `docs/decisiones/0054-ofertas-en-la-linea.md`.
- Pendiente de pantalla en `docs/tareas/FRONTEND-PENDIENTE.md` (ABM, tarjeta de cruzada, alertas, contrato y mensajes).

## Qué quedó fuera
- Pantallas y atajos (ABM, tarjeta de cruzada, línea de oferta en el ticket, tecla de acceso y ayuda `H`): modo backend.
- Diseñador, texto IA y WhatsApp (T-PC5-02); carteles (T-PC5-03); rentabilidad y ranking (T-PC5-06); alerta de costo por boleta IA (T-PC5-09); combos sugeridos y resultado real de la oferta (T-PC5-12); borradores del asistente (T-PC6-09).
- Pesables fuera de la venta cruzada, devolución parcial de una oferta y varias cruzadas con el mismo disparador: quedan en `docs/ideas.md`.
- Ajustes del Dueño sobre AD-2 y AD-4 (restricciones conservadoras del Dueño delegado): ver «Aprobación».

## Bloqueo de integración
- La migración `0039` necesita la `0038` de T-PC5-04 (el runner no admite huecos). En el worktree hay una `0038_temporal.sql` **sin versionar** solo para probar: no se commitea. Al integrar, si la `0038` real no está en `main`, bloquear con «espera la migración 0038 de T-PC5-04».

## Entrada de CHANGELOG
```markdown
- T-PC5-01: **ofertas en caja** (solo por dentro; la pantalla llega después). Ofertas por API: precio fijo, por cantidad, combo y venta cruzada, con vigencia, activar, finalizar y simular. La caja las aplica sola al escanear, sin internet ni IA. Aviso de venta cruzada una vez por venta, registrado. Piso de margen del 15 % (con PIN del Dueño se guarda igual, auditado) y alerta si un costo sube. Sin solapes entre ofertas activas; las ofertas con ventas solo dejan cambiar título y fin; devolver una oferta exige devolverla completa.
```

(El CHANGELOG ya tiene la entrada completa en «Sin publicar».)

## Mensaje de commit propuesto
```text
T-PC5-01: ofertas en caja (backend)
```

## Pasos [Persona]
- (ninguno)

## Aprobación
- Dueño aprobó: pendiente · Commit: pendiente
- Para el Dueño: confirmar AD-2 (devolución de la oferta completa; en CRUZADA hay que devolver todas las líneas de los productos) y AD-4 (sin solapes, una oferta por línea). Son restricciones conservadoras del Dueño delegado; ideas para relajarlas en `docs/ideas.md`.

## Pantalla (modo frontend, carril c3, 2026-12-17)
- Gestión → «Ofertas» (solo el Dueño): lista con filtros, margen, marcas «! Bajo el piso» y «Costo estimado», aviso ámbar de piso; ficha de alta y edición para los 4 tipos con productos (el lector llena el buscador), fechas, margen mínimo, simulador, «Guardar igual · PIN», modo «con ventas» (título y fin) y «¿Terminar la oferta?».
- Caja: renglón de descuento pegado debajo de su producto y sin ✕ (CP-59); tarjeta de venta cruzada con «Agregar» y ✕ (RF-84; registra mostrado/aceptado); rechazo de neto ≤ 0 con el aviso de la caja; devolución con `oferta_incompleta` (AD-2).
- Sin tecla nueva. Quedan para el Dueño: «Precio de oferta» en la línea (falta `oferta_tipo` en el ítem, H1/O1), doble `OFERTA_BAJO_PISO` al activar un borrador forzado (H4/O4), textos sin dibujo (AD-11), y el marco compartido de gestión en estilo Almacén (menú verde, botón primario `marca`).
- La tarea queda tildada en el plan.

### Mensaje de commit
`T-PC5-01: pantalla de Ofertas y ofertas en la caja`

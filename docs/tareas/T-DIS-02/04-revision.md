# T-DIS-02 — Revisión (F4)
Revisores: alcance y caja (ronda 1), caja (ronda 2, solo el diff de la corrección).
## Ronda 1
- **Alcance:** sin bloqueantes; las 6 decisiones del Dueño se cumplen. IMPORTANTE: `esperarConectada` quedó más débil → corregido con `data-estado` en `IndicadorConexion` y espera positiva. Aviso: `caracterizacion-dedupe-qr` ahora simula `GET /api/caja/ticket` con venta nula (la tarjeta de vuelto solo se ve con el ticket vacío); el valor esperado no cambió.
- **Caja:** sin bloqueantes; 3 IMPORTANTES corregidos: (1) un aviso de QR podía quedar oculto por código/impresora → QR primero y insignia «+N avisos»; (2) la X por fila podía no quitar sin avisar → `lib/quitarFila.ts` con espera y aviso; (3) un menú abierto no contaba como modal → se cierra con atajos/lector y la lectura se ignora con error. Menores corregidos: pesables sin pisarse (columnas 9,5 em y 11 em), controles ≥ 44 px, panel de teclas sin tapar Cobrar.
## Ronda 2 (solo el diff de la corrección)
- Los 5 hallazgos quedaron resueltos. IMPORTANTE nuevo: `quitarFilaCompleta` podía borrar OTRA fila si se escaneaba durante el bucle → corte si la fila deja de estar seleccionada, si se abre un modal o si una vuelta no cambia nada (3 pruebas nuevas). Menores: cierre del menú con `vigente`, insignia con aria-label.
- No hubo ronda 3 de revisión: esta última corrección la verificó el orquestador con Vitest, eslint, svelte-check, e2e completo y capturas.
## Abierto (menores, sin corregir)
- Quitar por fila repite «Supr» (una llamada por unidad): para una sola llamada haría falta un endpoint nuevo en el backend.
- Fondo fijo y pantalla del resumen del turno solo para lector de pantalla (decisión 1).
- «Sin internet» queda para otra tarea (decisión 4).

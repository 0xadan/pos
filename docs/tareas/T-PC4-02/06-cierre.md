# Cierre — T-PC4-02 (pantalla) — cerrada

La pantalla queda hecha y la tarea se tilda en el plan.

## Qué se hizo
- Tanda 1 (153b820e): operador en la cabecera (indicador táctil), «Cambiar operador» con `U` en dos pasos (lista y PIN), bloqueo con la hora, «Salir» del Dueño verificado.
- Tandas 2 y 3 (0f29da10): PIN del Dueño en una línea con un Cajero (D, G, anulación, seña, cobro a mano en caja y en cuenta corriente), aviso `sin_permiso`, alta rápida sin costo, Gestión sin Compras ni Aumento, ficha de solo lectura sin costo ni historial.
- Tanda 4 (0b7a56a2, e5158ac0): sección «Usuarios» (alta, cambio de PIN, baja) solo con el Dueño verificado; Configuración del Cajero sin Usuarios, Facturación ni Tope anual; `ModalPIN` directo con el Dueño verificado; Genéricos de solo lectura para el Cajero.
- Revisión (311eecce) y comparación con los dibujos en 2 rondas (9b4f0965); e2e viejas al día (e8c40daf).
- Pruebas: Vitest 3918, e2e completa 502/502, Go y lint verdes (`05-verificacion.md`).

## Para el Dueño
- Textos del dibujo en vez de los del backend: «Solo el Dueño puede hacer esto.» y «Ya hay un cajero con ese nombre.» (el backend dice otra cosa; la pantalla elige por código).
- La ficha de producto queda de solo lectura para el Cajero (el backend exige costo para guardar) y Genéricos también (si no, se pisaba el margen).
- Diferencias chicas con el dibujo (1–12 px) y lo compartido (ícono de borrar del teclado, `ConfigCajero` de T-DIS-06): `04-revision.md` p13–p15.

## Mensaje de commit
T-PC4-02: cierre de la pantalla de usuarios y cambio de operador

# T-PC4-02 — Cierre

Cerrada salvo [Frontend]: backend y API completos (ADR 0052, migración 0035); falta la pantalla (modal `U`, indicador de operador y sección Usuarios), anotada en `FRONTEND-PENDIENTE.md`.

Mensaje de commit: `T-PC4-02: usuarios Cajero, roles y cambio de operador (backend)`

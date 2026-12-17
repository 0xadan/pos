# Revisión — T-PC4-04 pantalla (modo frontend, 2026-12-17, carril c4)

Revisores: alcance, caja, pruebas, dinero, comparación de diseño (disenador, fable; detalle en `04b-comparacion.md`). Ronda 1. Sin BLOQUEANTES.

| # | Sev. | Revisor | Hallazgo | Estado |
| :-- | :-- | :-- | :-- | :-- |
| p1 | IMPORTANTE | caja | «Copiar» que falla (permiso, Tauri) no avisa nada | corregido: sonido de error (el diseño no dibuja texto, decisión 5 del plan) |
| p2 | IMPORTANTE | caja | La banda pide los avisos solo al cambiar de turno; uno nuevo a mitad del turno no se ve hasta recargar | aceptado: el contrato y la entrada de `FRONTEND-PENDIENTE.md` dicen «al abrir el turno»; el Z los muestra siempre. Listado para el Dueño |
| p3 | MENOR | caja | «Abrir WhatsApp» habilitado con `href` vacío | corregido: apagado sin URL |
| p4 | MENOR | caja | Fila de «Cierres» con dos botones puede cortar la fecha | aceptado: la captura `CierresEnviarResumen` a 1366 la muestra entera |
| p5 | MENOR | dinero | `-MinInt64` desborda en «Faltan …» | aceptado: inalcanzable (una diferencia de caja de 9,2·10^16 $) |
| p6 | MENOR | pruebas | Sin caso ±1 centavo en la diferencia; mapa con `time.Time` de clave; `setTimeout` en `saludCaja.svelte.test.ts` | aceptado: 3/3 mutaciones murieron (signo, `>=`, filtro `PENDIENTE_CAE`) |
| p7 | MENOR | alcance | Falta la baja en `FRONTEND-PENDIENTE.md`; spec del resumen en un solo `test` | baja hecha en F6; el `test` largo se acepta |
| p8 | CORREGIR | diseño | «Ver los N» y ✕ de la banda, tilde «✓», `tabular-nums`, marco de la fila de «Cierres» | corregidos 1, 2 y 5; 4 ya estaba (la diferencia es el ancho de los dígitos de la letra del dibujo); 3 queda deliberada (el «✓» de la letra del dibujo, Adwaita Sans, no está en la PC del local; ADR 0076 = Inter) |
| p9 | PARA EL DUEÑO | diseño | Renglón «Abrió … · Hasta … · Dueño» en la previa del Z, que el dibujo `CierreZAvisos` no tiene (ya estaba antes de esta tarea) | deliberada, listada |

Abiertos: ninguno bloqueante ni importante.

---

# Revisión — T-PC4-04

Ronda 1 (alcance, pruebas con mutación, seguridad/datos). Sin bloqueantes.

| Hallazgo | Nivel | Resolución |
| :--- | :--- | :--- |
| Falta entrada en `FRONTEND-PENDIENTE.md` y `03-implementacion.md` sin la tanda 2 | importante | Corregido |
| Reglas de `cmd/server/salud.go` sin prueba (2 mutaciones sobrevivieron: `Activo`, `Reautorizar`) | importante | Corregido: `TestSaludAdaptadores_Reglas` (filtro de CUIT, conteo de alertas, copia de intentos y cola) |
| `ParsearConfigSalud` aceptaba `+5` y faltaban casos | importante | Corregido (se mantiene el parser a mano: `encoding/json` en el dominio rompe `TestContabilidad_DominioSinInfraestructura`) |
| `slog` registraba `err.Error()` de la fuente | menor | Corregido: solo el nombre de la fuente |
| Texto del resumen con `strings.Contains` y sin golden | menor | Aceptado |
| `TestAvisoCertificado` sin borde horario ART | menor | Aceptado |
| El resumen de WhatsApp lleva razón social y CUIT del propio local | menor | Aceptado (sin clientes ni secretos) |

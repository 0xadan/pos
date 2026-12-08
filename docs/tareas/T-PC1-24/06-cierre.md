# Cierre — T-PC1-24 Pantalla de Configuración

## Qué se hizo
- Pantalla `#/configuracion` (enlace en la caja, sin tecla): flags, impresión, comercio, impresora, genéricos 01–09, CUITs, cuentas de cobro, atajos y cambio de PIN.
- Escritura atómica con huella (409 si cambió), PIN en cada Guardar con cambios (`PIN_RECHAZADO`), auditoría `CONFIGURACION_CAMBIADA` por campo con valor anterior y nuevo (sin PIN).
- Aplicación: `impresion_*`, comercio e impresora al instante; el resto al reiniciar, con aviso.
- Atajos con validación de las reglas de arranque (CP-46) y botón Restaurar. Umbral del lector de 20 a 100 ms al guardar (decisión del Dueño).
- Documentación: ADR `docs/decisiones/0025-pantalla-configuracion.md`, nota en `0013` (reemplazo de la edición de atajos) y fila en el índice; CHANGELOG (entrada de T-PC1-24 y corrección de la línea de T-PC1-23).
- CLAUDE.md sin cambios: ninguna regla cambió.

## Qué quedó fuera
- Backups y frase (T-PC1-25); actualización y primer arranque (T-PC1-26); PIN olvidado; reiniciar desde la pantalla.
- Cajeros y PIN de Cajero (PC-4); certificados y topes (PC-3); MP (PC-2); `ia.json` y clave de Gemini.

## Pendiente antes del cierre (según 05-verificacion.md)
- Trazabilidad automática 0/0: agregar los IDs a la entrada de `PLAN_IMPLEMENTACION.md` o aceptar el 0/0 con motivo (lo decide el orquestador).
- Menor abierto de la ronda 2: el error de atajos muestra el id interno `[retiro]`.
- Puntos sin evidencia del checklist: escenarios Gherkin PC-1, backend solo en 127.0.0.1, pruebas sin ARCA, MP o impresora real, y documento maestro sin cambios.
- Restauración ante falla del commit: sin prueba (aceptado en ADR 0025).

## Entrada de CHANGELOG
```markdown
- T-PC1-24: ya tenés la pantalla **Configuración** (enlace en la caja, sin tecla), para cambiar la configuración del programa sin tocar archivos.
  - **Qué se aplica al instante:** el modo de impresión (`preguntar`, `siempre`, `nunca`) y la impresión por defecto, los datos del comercio, las columnas de la impresora y el pin del cajón. Lo demás (flags, atajos y velocidad del lector) se guarda y rige al reiniciar el programa, y la pantalla te lo avisa.
  - **PIN en cada cambio:** cada **Guardar** con cambios pide el PIN del Dueño y deja registrado qué cambió, con el valor anterior y el nuevo. Si no tocaste nada, no pide PIN. Sin el PIN correcto, no cambia nada.
  - (Lista completa en `CHANGELOG.md`, sección «Sin publicar».)
```

## Mensaje de commit propuesto
```text
T-PC1-24: pantalla de Configuración
```

## Pasos [Persona]
Ninguno obligatorio: el criterio Acepta está cubierto por `frontend/e2e/configuracion.spec.ts`. Si querés verlo en la PC, los cuatro pasos de `docs/tareas/T-PC1-24/05-verificacion.md` (preparación con `make dev-pin` y `make dev`).

## Aprobación
- Dueño aprobó: pendiente

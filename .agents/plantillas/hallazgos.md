# Formato de hallazgos

Cada revisor devuelve exactamente esto:

```markdown
## <rol> — <ID>
Veredicto: APROBADO | CAMBIOS REQUERIDOS

- [BLOQUEANTE] ruta/archivo.go:42 — Qué está mal. Regla: CLAUDE.md "Dinero en centavos" / RN-06. Propuesta: cómo corregirlo.
- [IMPORTANTE] …
- [MENOR] …

Verificado sin hallazgos: lista corta de lo que sí se revisó.
```

- **BLOQUEANTE**: rompe una regla de `CLAUDE.md`, un RN/RF, pierde dinero o datos, deja un secreto expuesto, o una prueba del criterio *Acepta* no pasa.
- **IMPORTANTE**: bug probable, falta una prueba de un caso del documento, deuda que la próxima tarea va a pisar.
- **MENOR**: estilo, nombres, legibilidad.
Sin "me parece": cada hallazgo cita la regla o el requisito.
